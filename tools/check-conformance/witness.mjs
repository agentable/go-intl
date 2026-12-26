#!/usr/bin/env node
// Declarative Node Intl witness verifier for go-intl conformance suites.
// Reports active Node/ICU/CLDR versions and verifies node-v26 fixture files.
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
  for (const name of fs.readdirSync(dir).sort()) {
    if (!name.endsWith(".json")) continue;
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

console.log(`verified ${files} witness files (${fixtures} fixtures) for node-${major}`);
