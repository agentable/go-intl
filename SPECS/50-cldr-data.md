# Locale data and its owners

Formatting runs offline from a reproducible data profile. Each service advertises the set of locales and values its complete data can serve. A locale in the profile may be absent from a particular domain. Intersect dependent domains for composite formatters. Keep identity and likely-subtag coverage independent of the formatting subset.

<a id="cldr-pin-rationale"></a>
## Source authority

Import locale patterns, number symbols, names, likely subtags, matching rules, aliases and calendar preferences from mutually compatible, pinned CLDR inputs. Record identifiers and input digests in the generator's manifest. IANA supplies the zone/link graph and country assignments. Use CLDR aliases and IANA country rules to derive primary identifiers. Key-specific BCP 47 aliases have one owner. Do not infer them from formatter payloads or apply aliases belonging to another key.

The manifest hashes each npm package's `package.json` metadata. Individual locale files and separate plural input overrides are outside this digest scope. The standard build verifies npm archives against the lockfile with `npm ci`, and `task data:verify` compares regenerated artifacts byte for byte. The manifest also hashes the version file, locale profile, root number inputs, time zone lock and IANA archive.

Normalize and validate before publishing generated artifacts. Reject malformed templates, invalid references, cycles, duplicate canonical identities and ambiguous primary targets. Preserve meaningful absence and distinguish CLDR inheritance, an explicit value, a fallback policy and synthesized data. Compile plural functions and sparse range rules from the matching data profile. Preserve Unicode, FormatJS and Test262 licensing at their respective distribution boundaries.

Require direct alias targets. A script alias has one canonical script
target. Validate every region in a territory replacement and preserve
the order of alternatives. For subdivisions, validate the first
replacement after expanding a two-letter region to its `zzzz` form.
Week data uses `sun` through `sat`. Reject unrecognized day names.

Match the version of each plural source against the pinned CLDR version.
Preserve the casing of language, script and region keys. The `other` rule
may supply examples after `@` and must have no condition.

The manifest lists canonical language IDs from the configured profile. The tools module checks the list and source digest against the profile during `task data:contract`. Root module tests use only the bundled manifest. Identical entries are deduplicated. Reject malformed IDs and distinct spellings of the same canonical ID. Generate plural rules for every configured ID and every locale in the number table, including loaded parents. Keep more specific regional rules when present.

For list patterns and relative-time fields, use a locale's own record when available. Load an explicit parent outside the profile on demand without adding it to the supported list. Otherwise follow ordinary CLDR parent overrides before shortening the tag. Reject a missing record when its explicit parent is unavailable or is `und`. In particular, `zh-Hant` cannot inherit simplified Chinese date fields from `zh`.

Display names may inherit a language table while retaining local territory
and script translations. A present empty translation stops fallback.
Inherit missing name composition patterns from the nearest ancestor.
For the default locale, require a calendar name reachable through a
valid Unicode type, including `gregory` for the CLDR key `gregorian`.

Normalize region separators within each preference field before merging
week data. Reject two keys for the same region within one field. Preserve
the first occurrence of each hour cycle in CLDR preference order.

Compact patterns use powers of ten from 10³ through 10¹⁹. The `other`
pattern must contain a number, including for currency alternatives.
Keep the plain `0` fallback and allow forms such as French `mille` for 1.

Each currency fraction record, including `DEFAULT`, must supply `_digits` in the supported range of 0 to 100. An explicit zero is valid. A currency absent from the table uses `DEFAULT`.

Require unit data for each number data locale because NumberFormat looks up units by that exact tag. For each supplied simple unit and width, require an `other` form. Each `other` pattern for a simple or direct compound unit must contain exactly one `{0}` and visible unit text or a symbol. Other plural forms may omit `{0}` when words express the quantity. An optional `perUnitPattern` requires exactly one `{0}`. Generic compound units, currency name patterns and [list patterns](41-listformat.md) require exactly one `{0}` and one `{1}` in either order. Reject extra placeholders or unmatched braces.

Within each locale and width, reject distinct CLDR keys that normalize to
the same unit identifier. Otherwise the plural forms from one key can be
combined with the per-unit pattern from another.

Each standard percent, standard currency and accounting subpattern needs one number body and exactly one matching marker (`%` or `¤`). Check both the positive and any explicit negative subpattern, including currency-specific overrides. These affixes do not support LDML quoting. Compact and currency name templates use their own rules.

The generator rejects language matching profiles with more than 64 match variables because each region uses a 64-bit mask.

<a id="cldr-data-package-convention"></a>
## Generated data layout

Keep an immutable package per domain under `internal/cldr`. Each owns its schema, locale index, embedded `data.bin` payload, zero-`init()` static `codec.Span`/`flateblob` descriptors, and typed lookup operations. The unified generator (`tools/gen-cldr` in the private `./tools` module) emits deterministically ordered data, deduplicated plural rules, zero-`map` sorted alias arrays, packed zero-`flate` `likelySubtags` tables, and stable provenance without a timestamp. Keep generation and verification tooling strictly inside `./tools` outside the root module's import graph. Data inputs and npm packages are build-time dependencies of the generators.

Partition embedded payloads by access pattern and locale chunk so enumerating a support index or formatting one locale does not inflate unrelated locales. Decode a requested domain or locale once, publish it safely to concurrent readers, and keep returned mutable views independent. Use domain-private key or string tables when sharing them would retain unrelated packages in the binary. Locale matchers consume their compiled supported set without reading full message or date patterns.

Decode a locale's compact decimal and currency tables together on the first
compact lookup. Ordinary number formatting leaves those tables encoded.

Load week data, hour cycles and calendar preferences independently. A first
call to `WeekInfo` needs only the week table, even when several callers
request it concurrently.

## Publishing a generated profile

A complete installation must serve the implementation default locale `en` in every formatting domain. A profile containing `en-US` can supply `en` through its loaded parent. Partial generator runs can still target other locales in isolation.

For every locale with number data, a complete installation must include currency data under the same tag and an `other` pattern for every sanctioned simple unit in all three widths. A parent currency table alone cannot supply a child locale's number formatter.

If the candidate changes the alias or locale tables used to canonicalize the profile, `tools/generate-data` rebuilds the generator against those candidate files and regenerates before installation. For example, a profile containing `iw` must select `he` consistently in the manifest, formatting data and plural rules. If the installed aliases prevent the first pass from loading the profile during an upgrade, use the canonical spellings from the new CLDR release.

After inheritance, require nonempty `plusSign`, `minusSign`, `percentSign`,
`nan` and `infinity` in each symbol row. Every populated compact magnitude
needs a base `other` pattern,
even if a currency alternative has its own `other`. Validate both before
writing the candidate. An absent magnitude may still use fallback.

Resolve symbols, standard currency and percent patterns independently.
Use the requested numbering system's explicit locale row first. If absent,
use its concrete root row or follow its root alias to the same locale's
`latn` row. An omitted numbering system selects the locale default.
Accounting falls back to the selected system's standard pattern. Keep
decimal and compact patterns independent. The generator validates the
[root input](../tools/gen-cldr/cldr/number-root/source.json), including
its version and digest.

Load Gregorian patterns from `ca-gregorian.json` and ISO 8601 patterns
from `ca-generic.json` in the same pinned date package. Check that the
two calendars share names before storing one copy. Deduplicate identical
ISO patterns while preserving locale-specific interval formats. Accept
only era keys `0`, `1` and their `-alt-variant` forms. An alternate spelling
such as `01` could overwrite the primary name during decoding.

For each date locale in a complete installation, require nonempty wide,
abbreviated and narrow names for both eras, all 12 months and all seven
weekdays. Check both format and stand-alone months and weekdays. A missing
stand-alone row inherits the format row of the same width. A supplied row
must cover every entry, even when two narrow names coincide.

In each locale's `timeZoneNames.json`, at most one node may supply names
or an exemplar city for a given zone. Reject display data at both a flat
`America/New_York` key and a `New_York` child of `America`. Nodes containing
only metadata or children are allowed.

Generate CLDR payloads and plural rules into one candidate before installing either family. Input or generation failure leaves the official set intact. Both comparison and installation skip `testdata` directories. Identify generated Go files by their generator headers and binary payloads by both the `internal/cldr/<domain>/data.bin` path and the `GICL` prefix.

Detect collisions with handwritten files before writing, install in deterministic order and remove only obsolete generated files. Replace each file with a completed sibling file so hard-linked backups keep their old bytes. An I/O failure during installation can still leave a mix of old and new files. Surface the path and retain the candidate for recovery.
