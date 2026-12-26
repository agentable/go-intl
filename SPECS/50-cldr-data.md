# Locale data and its owners

Formatting runs offline from a reproducible data profile. Each service advertises the set of locales and values its complete data can serve. A locale in the profile may be absent from a particular domain. Intersect dependent domains for composite formatters. Keep identity and likely-subtag coverage independent of the formatting subset.

<a id="cldr-pin-rationale"></a>
## Source authority

Import locale patterns, number symbols, names, likely subtags, matching rules, aliases and calendar preferences from mutually compatible, pinned CLDR inputs. Record identifiers and input digests in the generator's manifest. IANA supplies the zone/link graph and country assignments. Use CLDR aliases and IANA country rules to derive primary identifiers. Key-specific BCP 47 aliases have one owner. Do not infer them from formatter payloads or apply aliases belonging to another key.

Normalize and validate before publishing generated artifacts. Reject malformed templates, invalid references, cycles, duplicate canonical identities and ambiguous primary targets. Preserve meaningful absence and distinguish CLDR inheritance, an explicit value, a fallback policy and synthesized data. Compile plural functions and sparse range rules from the matching data profile. Preserve Unicode, FormatJS and Test262 licensing at their respective distribution boundaries.

The generator and the [list formatter](41-listformat.md) share the same placeholder checks. The generator rejects language matching profiles with more than 64 match variables because each region uses a 64-bit mask.

<a id="cldr-data-package-convention"></a>
## Generated data layout

Keep an immutable package per domain under `internal/cldr`. Each owns its schema, locale index, embedded `data.bin` payload, zero-`init()` static `codec.Span`/`flateblob` descriptors, and typed lookup operations. The unified generator (`tools/gen-cldr` in the private `./tools` module) emits deterministically ordered data, deduplicated plural rules, zero-`map` sorted alias arrays, packed zero-`flate` `likelySubtags` tables, and stable provenance without a timestamp. Keep generation and verification tooling strictly inside `./tools` outside the root module's import graph. Data inputs and npm packages are build-time dependencies of the generators.

Partition embedded payloads by access pattern and locale chunk so enumerating a support index or formatting one locale does not inflate unrelated locales. Decode a requested domain or locale once, publish it safely to concurrent readers, and keep returned mutable views independent. Use domain-private key or string tables when sharing them would retain unrelated packages in the binary. Locale matchers consume their compiled supported set without reading full message or date patterns.

## Publishing a generated profile

Resolve numeric symbol aliases against the requested locale and numbering system, including root inheritance. Preserve independently supplied decimal, currency, percent and compact families and separators. A missing family remains distinguishable from a malformed supplied one. The source-of-truth root-symbol input carries its upstream identity, license and digest.

Generate CLDR payloads and plural rules into one candidate before installing either family. Input or generation failure leaves the official set intact. Identify owned generated paths from their provenance. Detect collisions with handwritten files before writing, install in deterministic order and remove only obsolete generated files. An I/O failure during installation can leave a partially written set. Surface the path and retain the candidate for recovery.
