#!/usr/bin/env node
// Check fixture files for the active Node major without running Intl.
import fs from "node:fs";
import path from "node:path";

const packages = [
  "locale",
  "numberformat",
  "datetimeformat",
  "pluralrules",
  "listformat",
  "relativetimeformat",
  "durationformat",
  "displaynames",
];

const major = process.version.split(".")[0];
console.log(
  `node=${process.version} v8=${process.versions.v8} icu=${process.versions.icu} cldr=${process.versions.cldr ?? "unknown"}`
);

let files = 0;
let fixtures = 0;
for (const pkg of packages) {
  const dir = path.join(pkg, "testdata", "conformance", `node-${major}`);
  if (!fs.existsSync(dir)) {
    console.error(`missing witness directory: ${dir}`);
    process.exit(1);
  }
  const names = fs.readdirSync(dir).filter((name) => name.endsWith(".json"));
  if (names.length === 0) {
    console.error(`no JSON witness files in ${dir}`);
    process.exit(1);
  }
  for (const name of names.sort()) {
    const full = path.join(dir, name);
    const items = JSON.parse(fs.readFileSync(full, "utf8"));
    if (!Array.isArray(items) || items.length === 0) {
      console.error(`empty witness file: ${full}`);
      process.exit(1);
    }
    files++;
    fixtures += items.length;
  }
}

console.log(`parsed ${files} witness files (${fixtures} fixtures) for node-${major} without running Intl`);
