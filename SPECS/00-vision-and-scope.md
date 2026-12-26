# Formatting with Intl

A caller parses an ordered list such as `fr-CA, fr`, constructs a formatter for that preference and a currency, then reuses it for every price on the page. The observable result is the localized string. A UI that styles the currency separately obtains the same bytes by joining the returned parts. Use the resolved options to tell which formatting context was selected.

## Public contracts

| Decision | Contract |
| --- | --- |
| Which locale does the caller mean, and which data can serve it? | [Locale identity](10-locale.md) · [Negotiation](11-locale-matching.md) |
| Which options, errors and records cross the Go boundary? | [Shared operations](12-abstract-operations.md) · [JSON records](73-json-records.md) |
| How are amounts rounded, displayed, and compared across a range? | [Number formatting](20-numberformat.md) · [Decimal arithmetic](21-number-math.md) |
| How does an instant become localized fields, an interval, or a zone name? | [Dates and intervals](30-datetimeformat.md) · [Pattern selection](31-datetimeformat-skeleton.md) · [Zone identity and transitions](32-datetimeformat-tz.md) |
| What does a downstream message or UI display? | [Plural categories](40-pluralrules.md) · [Lists](41-listformat.md) · [Relative time](42-relativetimeformat.md) · [Durations](43-durationformat.md) · [Display names](44-displaynames.md) |
| Where do public names and supported values come from? | [Root namespace](60-facade.md) · [Bundled data](50-cldr-data.md) |
| How does an application choose among its own translations? | [Resource matching](80-x-modules.md) |

## Architecture

ECMA-402 owns the observable Intl operations. Public Go packages own their constructor (`New` / `NewForLocales`), value options, argument bridge, parts, and `AppendFormat`/`Format` operations. They depend on private shared operations for locale resolution and decimal arithmetic and on domain-specific CLDR accessors for data. The root `intl` package imports only `errors`, `fmt`, and `strings`, supplying shared error categories (`Error`, `ErrorKind`, sentinels), `LocaleMatcher`, and `RangeSource` with zero upward or downward coupling.

Run locale negotiation, option resolution, and pattern compilation when constructing a formatter. Freeze everything needed to render subsequent values. Keep request-specific data bounded, return caller-owned mutable results, and permit concurrent reads. String, `AppendFormat`, and parts paths must agree even when currency symbols contain directional marks, intervals share fields, or a template reverses its slots.

CLDR supplies locale-specific patterns and rules. IANA supplies zone identity, and Go supplies transition data (linked only by `datetimeformat`). Compile source data before distribution so formatting works offline in a Go binary. Keep generator-only code in the private `./tools` module outside the root module's import graph. Catalog lookup, message composition, and translation services belong to callers.
