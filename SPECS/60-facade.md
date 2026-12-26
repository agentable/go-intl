# The root Intl package

Import a formatter package directly (`numberformat`, `datetimeformat`, `pluralrules`, `listformat`, `relativetimeformat`, `durationformat`, `displaynames`, `locale`, `decimal`) so binaries link only the CLDR payloads they use.

The root `intl` package (`github.com/agentable/go-intl`) imports only `errors`, `fmt`, and `strings`. It owns the shared vocabulary used across formatter packages: `Error`, `ErrorKind`, structured error sentinels (`ErrInvalidOption`, `ErrUnsupportedOption`, `ErrInvalidValue`), `LocaleMatcher` (`BestFit`, `Lookup`), and `RangeSource` (`Shared`, `StartRange`, `EndRange`). It intentionally exports no formatter aliases, no pointer-helper wrappers, and no one-shot formatting functions.

`locale.Canonicalize` returns the canonical identities from an ordered locale list, retaining the first occurrence of each. Service-specific `SupportedLocalesOf` and domain `Supported*` accessors live with the owning formatter package (`datetimeformat.SupportedCalendars`, `datetimeformat.SupportedTimeZones`, `numberformat.SupportedCurrencies`, `numberformat.SupportedNumberingSystems`, `numberformat.SupportedUnits`). Their results are sorted, canonical, and caller-owned. [Locale data](50-cldr-data.md)
