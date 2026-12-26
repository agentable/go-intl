# The root Intl package

Import a formatter package directly (`numberformat`, `datetimeformat`, `pluralrules`, `listformat`, `relativetimeformat`, `durationformat`, `displaynames`, `locale`, `decimal`) so binaries link only the CLDR payloads they use.

The root `intl` package (`github.com/agentable/go-intl`) imports only `errors`, `fmt`, and `strings`. It owns the shared vocabulary used across formatter packages: `Error`, `ErrorKind`, error categories (`ErrInvalidOption`, `ErrUnsupportedOption`, `ErrInvalidValue`), the [specific cause](12-abstract-operations.md) `ErrRoundingTypeConflict`, `LocaleMatcher` (`BestFit`, `Lookup`), and `RangeSource` (`Shared`, `StartRange`, `EndRange`). It intentionally exports no formatter aliases, no pointer-helper wrappers, and no one-shot formatting functions.

## Supported locales and values

`locale.Canonicalize` preserves the first occurrence of each canonical identity.
Each formatter's `SupportedLocalesOf` filters that list in request order and
preserves extensions on supported tags. See [locale negotiation](11-locale-matching.md).

The [bundled data](50-cldr-data.md) also supplies sorted, canonical values
through `datetimeformat.SupportedCalendars`, `datetimeformat.SupportedTimeZones`,
`numberformat.SupportedCurrencies`, `numberformat.SupportedNumberingSystems`,
and `numberformat.SupportedUnits`. Callers own the returned slices.
