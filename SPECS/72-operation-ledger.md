# 72 - Operation Ledger

Owns: mapping public `go-intl` surfaces to ECMA-402 owners, local implementation files, and verification gates.

This ledger is the maintenance index for public API truthfulness. Package SPECS own detailed semantics; this file answers one narrower question: "why does this exported surface exist, and where is its observable contract tested?"

The ledger is a live truth table, not a compatibility defense. It records the current or same-change public surface and its ECMA-402 owner; it must not preserve historical names merely because callers may exist, and it must not list planned symbols that are not implemented in the same branch.

---

## 1. Rules

1. Every exported constructor, namespace function, method, option helper, and record family must map to an ECMA-402 owner or an explicit Go typed bridge.
2. Bridge overload families may be grouped when they share one ECMA-402 operation and differ only by Go input type.
3. A public surface with no ECMA-402 owner, no typed bridge rationale, and no verification entry must be deleted or moved to `internal`.
4. A row cannot justify a local API by historical convenience; if ECMA-402 ownership is weak, the owning SPEC must either name the Go typed bridge or remove the surface.
5. Rows for implementation gaps must point to the owning SPEC's support-tier section; the ledger itself does not accept divergences.
6. `SupportedLocalesOf` methods must use `internal/ecma402.SupportedLocalesOf`, which parses `localeMatcher`, returns shared `gointl.Error` details carrying the formatter owner for invalid matcher input, and canonicalizes requests and filters through the formatter-owned compiled matcher.
7. Constructor and `SupportedLocalesOf` entrypoints must receive a single typed `Options` value; option count is enforced by the public Go signature.
8. `localeMatcher` parsing must use `internal/ecma402.LocaleMatcherAlgorithm` through `internal/ecma402.ResolveConstructorLocale`, `internal/ecma402.SupportedLocalesOf`, or a formatter-owned pre-resolution check; constructor validation should use `internal/ecma402.LocaleMatcherOptionInput` when the public options bag preserves omitted versus explicit empty input.
8a. Production code may enter `internal/localematcher.ResolveLocale` only through `internal/ecma402.ResolveConstructorLocale`; formatter constructors must not grow private negotiation copies.
9. String-backed enum validation must use `internal/ecma402.InvalidStringOption` unless the option needs package-specific unsupported-state handling.
10. Integer range validation must use `internal/ecma402.InvalidIntegerOption`; cross-field constraints stay in the owning formatter package.
11. Public record structs that cross host/API boundaries must marshal with ECMA-402 field names and omission semantics; do not introduce parallel `map[string]any` record APIs.
12. Every partial capability must have a capability-slice row before the public API can advertise it. The row must name the native owner, supported slice, refused slice, sentinel, truthful supported-set rule, verification, review date, and exit path.
13. Every supported-value or supported-locale expansion must land with executable owner proof: one accepted advertised case, one refused unsupported case when the domain has a known unsupported slice, resolved-options proof where the option is observable, and CLDR/backend/native-witness evidence for the advertised behavior.

> **Why**: The stable API is small enough to review by ledger. Keeping this as prose plus file references is clearer than generating a brittle public-symbol manifest.
>
> **Rejected**: Keeping this only in a temporary implementation plan. The ledger is a durable contract artifact.

---

## 2. Namespace and Locale

| Surface | ECMA-402 owner / operation | Go entrypoints | Verification |
|---------|----------------------------|----------------|--------------|
| Root canonicalization | `Intl.getCanonicalLocales` | `intl.go`, `GetCanonicalLocales` | `intl_test.go`, locale conformance fixtures |
| Root supported values | `Intl.supportedValuesOf` | `supported.go`, typed supported-value accessors; time zones project `internal/tz` primary records | `supported_test.go`, generated CLDR/IANA/tz data contract |
| Root constructor aliases | `Intl.<Constructor>` namespace properties | `intl.go` type aliases | `intl_test.go`, SPEC 60 |
| Structured error details | Go error bridge for ECMA-402 `RangeError` / `TypeError`-equivalent failures | `errors.go`, `internal/intlerr/errors.go`, `internal/ecma402/errors.go`, `ErrorKind`, `Error`, four reachable root category sentinels | `internal/intlerr/errors_test.go`, `internal/ecma402/errors_test.go`, constructor option tests, public error-text tests |
| ECMA-402 record JSON | Host-boundary bridge for `resolvedOptions()`, parts, range parts, locale info, and duration records | package `ResolvedOptions` structs, package `Part` / `RangePart` structs, `locale.WeekInfo`, `locale.TextInfo`, `durationformat.Duration` | `record_json_test.go` |
| Locale construction | `Intl.Locale` constructor plus Go `language.Tag` bridge | `locale/locale.go`, `locale.New` (including `Variants`), `locale.FromTag`, `locale.Parse`, `Locale.Tag() (language.Tag, error)` | `locale/construct_test.go`, `locale/locale_test.go`, `locale/conformance_unified_test.go`, `locale/list_test.go` |
| Locale identifier subtag grammar | Unicode language identifier grammar used by `Intl.Locale`, locale info subdivision prefixes, locale matching aliases, CLDR accessors, and code canonicalization | `internal/localeid` subtag validators for language, script, region, and variant subtags | `internal/localeid/localeid_test.go`, `locale/locale_test.go`, `locale/info_test.go`, `internal/ecma402/displaynames_test.go`, `internal/localematcher/compiled_test.go`, `internal/cldr/date/date_test.go`, `internal/cldr/displaynames/displaynames_test.go` |
| Locale option presence fields | `Intl.Locale(tag, options)` option bag typed bridge | `locale.Options` string pointers, `Numeric *bool`, root `gointl.String` / `gointl.Bool` | `locale/construct_test.go`, `locale/options_ptr_test.go`, `locale/locale_test.go` |
| Locale string identity | `Intl.Locale.prototype.toString`, `baseName` | `Locale.String`, suffix-free `BaseName`, `MarshalText`, `UnmarshalText` | `locale/locale_test.go`, `locale/extension_test.go` |
| Locale accessors | `Intl.Locale.prototype` getters | `Calendar`, `Collation`, `HourCycle`, `CaseFirst`, `Numeric`, `NumberingSystem`, `FirstDayOfWeek`, `Language`, `Script`, `Region`, `Variants` | `locale/construct_test.go`, `locale/extension_test.go` |
| Locale maximize/minimize | `maximize`, `minimize` | `locale/canonical.go`, language/script/region replacement preserving variants and every extension | `locale/canonical_test.go`, CLDR likely-subtag tests |
| Locale info methods | `getCalendars`, `getCollations`, `getHourCycles`, `getNumberingSystems`, `getTimeZones`, `getWeekInfo`, `getTextInfo` | `locale/info.go` | `locale/info_test.go`, `locale/info_ownership_test.go` |
| Locale list bridge | `CanonicalizeLocaleList` typed bridge | `locale/list.go`, `locale.ParseList`, `internal/ecma402.CanonicalLocaleList` | `locale/list_test.go`, `internal/ecma402/locale_list_test.go`, formatter constructor tests |

---

## 3. Formatter Constructors

| Surface | ECMA-402 owner / operation | Go entrypoints | Verification |
|---------|----------------------------|----------------|--------------|
| Constructor options object | `new Intl.<Constructor>(locales, options?)` | package `New(locales locale.List, opts Options)` | package constructor and resolved-options tests |
| Locale negotiation | `ResolveLocale`, relevant extension keys | package constructors through `internal/ecma402.ResolveConstructorLocale`; `internal/localematcher` owns the algorithm only | package resolved-options tests, `internal/ecma402/locale_matcher_test.go`, `internal/ecma402/locale_list_test.go`, `internal/localematcher/*_test.go` |
| Supported locales | `Intl.<Constructor>.supportedLocalesOf` | package `SupportedLocalesOf`, `internal/ecma402.SupportedLocalesOf` | package `TestSupportedLocalesOf`, `internal/localematcher/filter_test.go`, derived available-locale alias tests |
| Resolved options | `resolvedOptions()` | package `ResolvedOptions` methods | package resolved-options tests |

---

## 4. Number and Plural

| Surface | ECMA-402 owner / operation | Go entrypoints | Verification |
|---------|----------------------------|----------------|--------------|
| Number formatting | `Intl.NumberFormat.prototype.format` | `numberformat/format.go`, `Value` constructors, `Format` | `numberformat/format_test.go`, conformance fixtures |
| Numeric string input | Go typed bridge for `ToIntlMathematicalValue` / `StringIntlMV` | `numberformat.ParseValue`, `pluralrules.ParseValue`; malformed input retains the `decimal` diagnostic name | `decimal_input_test.go`, package value and range tests |
| Explicit number unit | Go typed bridge for the constructor's `unit` syntax | `numberformat.IsWellFormedUnitIdentifier` | `numberformat/options_test.go` |
| Number parts | `formatToParts` | `FormatToParts` | `numberformat/format_test.go`, conformance fixtures |
| Number ranges | `formatRange`, `formatRangeToParts` | `numberformat/range.go`, `FormatRange`, `FormatRangeToParts` | `numberformat/range_test.go`, invalid-value tests, conformance fixtures |
| Number option presence fields | ECMA-402 option bag typed bridge | `LocaleMatcher *string`, `NumberingSystem *string`, `Style *string`, `Currency *string`, `CurrencyDisplay *string`, `CurrencySign *string`, `Unit *string`, `UnitDisplay *string`, `Notation *string`, `CompactDisplay *string`, `UseGrouping *string`, `SignDisplay *string`, `RoundingMode *string`, `RoundingPriority *string`, `TrailingZeroDisplay *string`, `*int` digit fields, root `gointl.String` / `gointl.Int` | `numberformat/resolved_options_test.go`, option error tests, conformance fixtures, pointer copy tests |
| Number resolved-option presence fields | `Intl.NumberFormat.prototype.resolvedOptions()` branch properties | `ResolvedOptions` pointer fields for `Currency`, `CurrencyDisplay`, `CurrencySign`, `Unit`, `UnitDisplay`, `CompactDisplay` | `numberformat/resolved_options_test.go`, `record_json_test.go`, conformance fixtures |
| Number grouping JSON | `Intl.NumberFormat.prototype.resolvedOptions().useGrouping` Boolean-or-String slot | `UseGrouping.MarshalJSON` is the typed Go bridge: disabled emits Boolean false, enabled strategies emit strings | `numberformat/grouping_json_test.go`, `numberformat/conformance_snapshots_test.go`, `record_json_test.go` |
| Plural selection | `Intl.PluralRules.prototype.select` | `pluralrules/pluralrules.go`, constructor-resolved generated rule, `Value` constructors, total `Select(Value) Category` | `pluralrules/pluralrules_test.go`, `internal/cldr/plural/rules_test.go`, conformance fixtures |
| Plural range selection | `selectRange` | `pluralrules/range.go`, `SelectRange` | `pluralrules/range_test.go`, conformance fixtures |
| Plural option presence fields | ECMA-402 option bag typed bridge plus shared digit options typed bridge | `LocaleMatcher *string`, `Type *string`, `Notation *string`, `CompactDisplay *string`, `RoundingMode *string`, `RoundingPriority *string`, `TrailingZeroDisplay *string`, `*int` digit fields, root `gointl.String` / `gointl.Int` | `pluralrules/options_test.go`, pointer copy tests, conformance fixtures |
| Plural resolved-option presence fields | `Intl.PluralRules.prototype.resolvedOptions()` non-undefined digit slots and branch properties | shared digit-slot projection into `ResolvedOptions` pointer fields plus `CompactDisplay`; more/less precision exposes both fraction and significant families | `pluralrules/options_test.go`, `record_json_test.go`, conformance fixtures |

---

## 5. Date, List, Relative Time, Duration

| Surface | ECMA-402 owner / operation | Go entrypoints | Verification |
|---------|----------------------------|----------------|--------------|
| Date formatting | `Intl.DateTimeFormat.prototype.format` | `datetimeformat/datetimeformat.go`, `Format` | `datetimeformat/datetimeformat_test.go`, conformance fixtures |
| Explicit time zone | Go typed bridge for the constructor's `timeZone` resolution | `datetimeformat.CanonicalTimeZone` | `datetimeformat/datetimeformat_test.go` |
| Date/time style vocabulary | `Intl.DateTimeFormat` `dateStyle` / `timeStyle` options | `datetimeformat.Style`, `FullStyle`, `LongStyle`, `MediumStyle`, `ShortStyle` | `datetimeformat/datetimeformat_test.go`, `datetimeformat/example_test.go`, snapshot and option-pointer tests |
| Date parts | `formatToParts`, including `fractionalSecond` records | `datetimeformat/parts.go`, `Part`, `PartFractionalSecond` | `datetimeformat/datetimeformat_test.go`, `record_json_test.go`, conformance fixtures |
| Date ranges | `formatRange`, `formatRangeToParts`, including `fractionalSecond` range records | constructor-compiled `datetimeformat/range_record.go`, semantic localized-field relation, distinguishing cross-date fallback, shared endpoint/source steps in `range.go`, `RangePart`, `PartFractionalSecond` | `datetimeformat/range_relation_test.go`, `datetimeformat/range_execution_test.go`, `datetimeformat/datetimeformat_test.go`, `record_json_test.go`, manual/generated conformance fixtures |
| Date option presence fields | ECMA-402 option bag typed bridge | `LocaleMatcher *string`, `Calendar *string`, `NumberingSystem *string`, `FormatMatcher *string`, `TimeZone *string`, `TimeZoneName *string`, component/style/hour-cycle `*string` fields, `Hour12 *bool`, `FractionalSecondDigits *int`, root `gointl.Bool` / `gointl.Int` / `gointl.String` | `datetimeformat/datetimeformat_test.go`, conformance fixtures, pointer copy tests |
| Date resolved-option presence fields | `Intl.DateTimeFormat.prototype.resolvedOptions()` branch properties | `ResolvedOptions` pointer fields for `HourCycle`, `Hour12`, component fields, `FractionalSecondDigits`, `TimeZoneName`, `DateStyle`, `TimeStyle` | `datetimeformat/datetimeformat_test.go`, `datetimeformat/resolved_options_snapshot_test.go`, `record_json_test.go`, conformance fixtures |
| List formatting | `Intl.ListFormat.prototype.format` | `listformat/format.go`, `Format` | `listformat/listformat_test.go`, conformance fixtures |
| List parts | `formatToParts` | `FormatToParts` | `listformat/listformat_test.go` |
| Relative time formatting | `Intl.RelativeTimeFormat.prototype.format` | `relativetimeformat/format.go`, single ECMAScript Number `Value` bridge + `Format`; `Int`/`Uint` convert through `float64`; `LocaleMatcher *string`, `NumberingSystem *string`, `Style *string`, and `Numeric *string` option presence bridges | `relativetimeformat/number_semantics_test.go`, `relativetimeformat/relativetimeformat_test.go`, conformance fixtures |
| Relative time parts | `formatToParts` | same normalized Number `Value` bridge + `FormatToParts` | `relativetimeformat/number_semantics_test.go`, `relativetimeformat/parts_test.go`, conformance fixtures |
| Duration formatting | `Intl.DurationFormat.prototype.format`, `ToDurationRecord`, `ToIntegerIfIntegral` | `durationformat.Duration` `float64` Number fields, one private exact-integer projection, `Format` | `durationformat/number_boundary_test.go`, `durationformat/durationformat_test.go`, conformance fixtures |
| Duration parts | `formatToParts` | the same projected duration record + `FormatToParts` | `durationformat/number_boundary_test.go`, `durationformat/parts_test.go`, conformance fixtures |
| Duration option presence fields | ECMA-402 option bag typed bridge | `LocaleMatcher *string`, `NumberingSystem *string`, `Style *string`, per-unit style/display `*string` fields, `FractionalDigits *int`, root `gointl.String` / `gointl.Int` | `durationformat/durationformat_test.go`, conformance fixtures, pointer copy tests |
| Duration resolved fractional-digits presence | `Intl.DurationFormat.prototype.resolvedOptions()` option-present `fractionalDigits` property | `durationformat.ResolvedOptions.FractionalDigits` as a pointer field independent of `style` | `record_json_test.go`, `durationformat/durationformat_test.go` |

---

## 6. Display Names

| Surface | ECMA-402 owner / operation | Go entrypoints | Verification |
|---------|----------------------------|----------------|--------------|
| Display names lookup | `Intl.DisplayNames.prototype.of` | `displaynames/displaynames.go`, `Of(code) (string, bool, error)` | `displaynames/displaynames_test.go`, `displaynames/validate_test.go` |
| Display names code canonicalization | `CanonicalCodeForDisplayNames` | `internal/ecma402/displaynames.go` | `displaynames/validate_test.go` |
| Display names option presence fields | ECMA-402 option bag typed bridge | `LocaleMatcher *string`, `Type *string`, `Style *string`, `Fallback *string`, `LanguageDisplay *string`, root `gointl.String` | `displaynames/displaynames_test.go`, conformance fixtures |

---

## 7. Capability Slice Ledger

This table records partial capabilities that are intentionally narrower than the
full ECMA-402 surface. It does not grant permission to ship approximations. Each
row points to the owning SPEC section that holds the detailed support tier,
rationale, `review_after`, and removal path.

| Capability slice | Native owner | Supported slice | Refused slice | Sentinel / supported-set rule | Verification | Exit path |
|------------------|--------------|-----------------|---------------|-------------------------------|--------------|-----------|
| DateTimeFormat calendar data | `Intl.DateTimeFormat` calendar option and `ResolveLocale` `ca` key | Gregorian / ISO-8601 observable formatting backed by generated data | Malformed calendar syntax; well-formed unsupported calendars fall back through `ResolveLocale` | Malformed calendar requests match `gointl.ErrInvalidOption`; `SupportedCalendars()` and date data accessors expose only generated supported calendars plus ECMA-402 required `iso8601` | SPEC 30 §3.1, `intl_test.go` calendar supported-values test, `datetimeformat/*_test.go` | Generate non-Gregorian payloads, implement calendar arithmetic equivalent to ECMA-402 `ToLocalTime`, add Generated reference/native fixtures, then expand `SupportedCalendars()`; review_after 2026-09-30 |

---

## 8. Acceptance Criteria

- New exported surfaces update this ledger in the same change.
- Deleted public surfaces remove their ledger row and any README/SPEC references.
- Rows for narrowed implementation gaps link to the owning SPEC section with current behavior, `review_after`, and removal path.
- New partial capabilities update the capability-slice ledger before they are advertised by public supported-locale or supported-value APIs.
- Supported-locale and supported-value expansions include accepted, refused, resolved-options, and CLDR/backend/native-witness proof at the owner package or conformance layer.
- Public supported-locale and supported-value APIs do not advertise refused capability slices.
- `task lint` and `task test` pass after ledger-affecting code changes.
- `task conformance:verify` passes when fixture or divergence references change.

## 9. Experimental official draft surface

This is the narrow SPEC 00 / SPEC 80 exception to standardized native ownership,
not an additional root Intl constructor or an abstract-operation export.

| Surface | Official owner / bridge | Implementation | Verification |
| --- | --- | --- | --- |
| `Options`, `Options.Algorithm` | Stage 1 LocaleMatcher constructor options bag and algorithm presence | `x/localematcher/localematcher.go` | `TestNewValidation`, `TestMatcherSnapshotsInputs` |
| `New`, `Matcher` | `new Intl.LocaleMatcher(availableLocales, options)` at the revision pinned in SPEC 80 | same file, shared exact-set compiler | constructor validation, snapshot and concurrent matching tests |
| `(*Matcher).Match` | `Intl.LocaleMatcher.prototype.match`; `(locale.Locale, bool)` bridges locale or undefined | same file | lookup continuation, best-fit, per-key translated-text test, executable example |
