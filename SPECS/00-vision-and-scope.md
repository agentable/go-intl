# Intl scope and architecture

Consumers construct a formatter from an ordered locale request and typed options. The formatter resolves one data-backed locale and can be reused to produce localized strings, structured parts, or a plural category.

## Scope and contract ownership

ECMA-402 owns observable Intl behavior. The Go implementation exposes eight constructors and the corresponding root namespace helpers. Constructor options, inputs, and errors use typed Go bridges. FormatJS fixtures and native Node witnesses provide additional evidence for observable output. Locale coverage depends on the pinned CLDR profile. Application resource matching has its own experimental package.

| Contract | Evidence | Authority |
| --- | --- | --- |
| Consumer surface, options, failures, and records | Public package names, constructors, and examples | [Operation ledger](72-operation-ledger.md) and [JSON records](73-json-records.md) |
| Locale identity and concept model | BCP 47 parsing, extension accessors, canonicalization, and negotiation tests | [Locale](10-locale.md) and [locale matching](11-locale-matching.md) |
| Shared option and formatting operations | `internal/ecma402/` validation and formatting tests | [Abstract operations](12-abstract-operations.md) |
| Numeric values and formatted ranges | Decimal boundary, formatter fixtures, and rounding assertions | [Number formatting](20-numberformat.md) and [decimal math](21-number-math.md) |
| Dates, skeletons, and time zones | Date, time-zone, range, and pattern tests | [Date formatting](30-datetimeformat.md), [skeleton matching](31-datetimeformat-skeleton.md), and [time zones](32-datetimeformat-tz.md) |
| Other constructors | Public examples and per-package conformance fixtures | [Plural rules](40-pluralrules.md), [list formatting](41-listformat.md), [relative time](42-relativetimeformat.md), [duration formatting](43-durationformat.md), and [display names](44-displaynames.md) |
| Root facade and resource matching | Root namespace examples and resource matching fixtures | [Root facade](60-facade.md) and [experimental matcher](80-x-modules.md) |
| Architecture and dependency boundaries | Package import graph and four Go module manifests | [Architecture](#architecture), [decimal backend](21-number-math.md#1-backend-selection), and [data generation](50-cldr-data.md) |
| Tooling and acceptance | Taskfile, CI, golden fixtures, witness checks, and Go benchmarks | [Conformance](70-conformance.md) and [benchmarking](71-benchmark.md) |

Consumers that need catalog lookup, message orchestration, or translation-provider calls own those operations at their application boundary.

## 4. Locale model

An ordered `locale.List` holds canonical request identifiers and their extensions. Each formatter negotiates against the data it consumes. The resolved locale identifies the negotiated formatting context and the data locale selects lookup tables. Property options can override supported Unicode extension values according to the corresponding ECMA-402 operation. [Locale matching](11-locale-matching.md)

## Architecture

The root facade depends on the public formatter packages and exposes their types and namespace helpers. Formatter packages depend on private shared operations, locale negotiation, and domain data accessors. `internal/intlerr` owns structured categories so formatter packages can report root-compatible errors without importing the facade.

Construction performs option and input validation applicable to the constructor, resolves locale and formatter-specific data, and compiles reusable formatting state. Formatting methods operate on that state. The Go runtime path uses no ICU CGO binding. They retain the return shapes documented by their package, including errors from invalid values and the three range-part sources.

### 5.3 Data strategy

Generation compiles a pinned CLDR profile into domain packages under `internal/cldr/`. Formatters load the tables through those packages. Data is decoded lazily from embedded Go literals. Generators also pin IANA time-zone identities and their source hash. The Go runtime selects transition data from the host, toolchain, or bundled fallback. [Data sources](50-cldr-data.md) · [Time-zone resolution](32-datetimeformat-tz.md)

## Release topology

Publishable modules are the root and `tools/gen-cldr`, `tools/gen-fixtures-from-formatjs`, and `tools/gen-plural-rules`. The generator manifests pin the coordinated root version. The committed Go workspace joins the four modules for local development. Standalone acceptance runs use `GOWORK=off` to verify source and module checksums against the published graph.

## Verification

From the repository root, run `task verify`. Test consumer-visible changes with the affected formatter and add conformance evidence through the proper package fixtures. Use `task data:check` for generation round trips and `task conformance:verify` for the audited reference matrix. [Conformance gates](70-conformance.md)
