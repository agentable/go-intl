#!/usr/bin/env node
// By default this only checks fixture files. Replay never rewrites a witness.
import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";

const format = ["format", "formatToParts"];
const features = {
  Locale: ["canonicalize", "maximize", "minimize", "weekInfo"],
  NumberFormat: format,
  // Date fixtures also name the field under test.
  DateTimeFormat: [
    ...format, "timeZoneName", "metazone", "offsetTimeZone", "offsetTimeZoneBoundary",
    "sparseComponents", "dayPeriodTimeZoneNameSpacing", "hourCyclePrecedence",
  ],
  PluralRules: ["select", "selectRange"],
  ListFormat: format,
  RelativeTimeFormat: format,
  DurationFormat: format,
  DisplayNames: ["of", "resolvedOptions"],
};

const replay = process.argv[2] === "--replay";
if (process.argv.length !== (replay ? 3 : 2)) {
  console.error("usage: node tools/check-conformance/witness.mjs [--replay]");
  process.exit(1);
}

const major = process.version.split(".")[0];
console.log(
  `node=${process.version} v8=${process.versions.v8} icu=${process.versions.icu} cldr=${process.versions.cldr ?? "unknown"}`
);

let files = 0;
let fixtures = 0;
let failures = 0;
for (const name of Object.keys(features)) {
  const dir = path.join(name.toLowerCase(), "testdata", "conformance", `node-${major}`);
  if (!fs.existsSync(dir)) {
    console.error(`missing witness directory: ${dir}`);
    process.exit(1);
  }
  // Match the recursive walk in conformance.LoadFixtures.
  const names = fs.readdirSync(dir, { recursive: true, withFileTypes: true })
    .filter((entry) => entry.isFile() && entry.name.endsWith(".json"))
    .map((entry) => path.join(entry.parentPath, entry.name));
  if (names.length === 0) {
    console.error(`no JSON witness files in ${dir}`);
    process.exit(1);
  }
  for (const full of names.sort()) {
    const items = JSON.parse(fs.readFileSync(full, "utf8"));
    if (!Array.isArray(items) || items.length === 0) {
      console.error(`empty witness file: ${full}`);
      process.exit(1);
    }
    files++;
    fixtures += items.length;
    if (!replay) continue;
    for (const item of items) {
      try {
        check(name, item);
      } catch (err) {
        console.error(`${full} ${item.id} (${item.source}): ${err.message}`);
        failures++;
      }
    }
  }
}

if (replay) {
  console.log(`matched ${fixtures - failures}/${fixtures} node-${major} fixtures in ${files} files`);
  if (failures) process.exitCode = 1;
} else {
  console.log(`parsed ${files} witness files (${fixtures} fixtures) for node-${major} without running Intl`);
}

function check(name, fixture) {
  const Constructor = Intl[name];
  const { locale, options, input, feature, errorCode } = fixture;
  if (!("errorCode" in fixture)) {
    if (["format", "select", "selectRange", "formatRange"].includes(feature)) {
      const field = feature === "formatRange" ? "expectedRange" : "expected";
      assert.ok(Object.hasOwn(fixture, field) && typeof fixture[field] === "string", feature + " requires " + field);
    } else if (feature === "formatToParts" || feature === "formatRangeToParts") {
      const field = feature === "formatToParts" ? "expectedParts" : "expectedRangeParts";
      assert.ok(Array.isArray(fixture[field]), feature + " requires " + field);
    }
  }
  const range = "expectedRange" in fixture || "expectedRangeParts" in fixture;
  if (range) {
    assert.ok(name === "DateTimeFormat" || name === "NumberFormat", "unsupported range");
  }
  const supported = range ? ["formatRange", "formatRangeToParts"] : features[name];
  if (feature !== undefined || name === "Locale") {
    assert.ok(supported.includes(feature), `unsupported ${name} feature ${feature}`);
  }
  const fields = Object.keys(fixture).filter((field) => field.startsWith("expected"));
  const create = () => new Constructor(name === "Locale" ? input : locale, options);
  if ("errorCode" in fixture) {
    assert.equal(fields.length, 0, "unexpected observations alongside errorCode");
    assert.equal(errorCode, name === "Locale" ? "invalid_value" : "invalid_option");
    assert.throws(create, RangeError);
    return;
  }

  assert.ok(fields.length, "missing observation");
  const formatter = create();
  const value = (v) => name === "DateTimeFormat" ? new Date(v) : v;
  const observe = {};
  if (name === "Locale") {
    switch (feature) {
      case "canonicalize": observe.expected = () => formatter.toString(); break;
      case "maximize": observe.expected = () => formatter.maximize().toString(); break;
      case "minimize": observe.expected = () => formatter.minimize().toString(); break;
      case "weekInfo": observe.expectedResolvedOptions = () => formatter.getWeekInfo(); break;
    }
  } else if (name === "DisplayNames") {
    observe.expected = () => formatter.of(input) ?? "";
    observe.expectedOk = () => formatter.of(input) !== undefined;
  } else if (name === "PluralRules") {
    observe.expected = () => feature === "selectRange"
      ? formatter.selectRange(input.start, input.end)
      : formatter.select(input);
  } else if (range) {
    observe.expectedRange = () => formatter.formatRange(value(input.start), value(input.end));
    observe.expectedRangeParts = () => formatter.formatRangeToParts(value(input.start), value(input.end));
  } else {
    const args = () => name === "RelativeTimeFormat" ? [input.value, input.unit] : [value(input)];
    observe.expected = () => formatter.format(...args());
    observe.expectedParts = () => formatter.formatToParts(...args());
  }
  if (name !== "Locale") {
    observe.expectedResolvedOptions = () => formatter.resolvedOptions();
  }
  for (const field of fields) {
    assert.ok(Object.hasOwn(observe, field), `unsupported observation ${field}`);
    assert.deepEqual(observe[field](), fixture[field]);
  }
}
