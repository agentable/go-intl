# go-intl

Format numbers, dates, lists, durations, and names with zero-dependency Go APIs that follow ECMA-402 Intl and ship bundled CLDR data.

## Install

Use the Go toolchain specified in the [module manifest](go.mod).

```sh
go get github.com/agentable/go-intl
```

## Show a receipt in the customer's locale

Construct formatters once per locale and reuse them concurrently across requests. Specify the currency and time zone explicitly.

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/agentable/go-intl/datetimeformat"
	"github.com/agentable/go-intl/numberformat"
)

func main() {
	prices, err := numberformat.New("en-US", numberformat.Options{
		Style:    numberformat.CurrencyStyle,
		Currency: "USD",
	})
	if err != nil {
		log.Fatal(err)
	}

	dates, err := datetimeformat.New("en-US", datetimeformat.Options{
		DateStyle: datetimeformat.LongStyle,
		TimeZone:  "America/New_York",
	})
	if err != nil {
		log.Fatal(err)
	}

	instant := time.Date(2026, time.May, 8, 14, 30, 0, 0, time.UTC)
	fmt.Println(prices.FormatFloat(1234.5))
	fmt.Println(dates.Format(instant))
}
```

The receipt displays:

```text
$1,234.50
May 8, 2026
```

Use `decimal.Parse` for exact base-10 text, `FormatToParts` when the UI needs separate currency, integer, and fraction spans, and `AppendFormat` for zero-allocation formatting into a caller buffer. Pass a `locale.List` to `NewForLocales` when negotiating from a prioritized preference list. Inspect `ResolvedOptions()` to see the active formatting context, and call each package's `SupportedLocalesOf` to check bundled locale coverage.

## Match a TypeScript number format

To print a whole quantity without thousands separators, use the same options as the storefront.

```ts
const quantity = new Intl.NumberFormat('en-US', {
  maximumFractionDigits: 0, useGrouping: false,
})
quantity.format(1234.5) // "1235"
```

Use plain values for options, and Go's built-in `new(0)` only where explicit zero differs from omission:

```go
quantity, err := numberformat.New("en-US", numberformat.Options{
	MaximumFractionDigits: new(0),
	UseGrouping:           numberformat.UseGroupingFalse,
})
if err != nil {
	log.Fatal(err)
}
fmt.Println(quantity.FormatFloat(1234.5)) // 1235
```

Omitting `MaximumFractionDigits` keeps the fraction and prints `1234.5`.

## Add localized receipt details

| Task | Package | Operations |
| --- | --- | --- |
| Normalize and inspect locale identifiers | `locale` | `Parse`, `ParseList`, `Canonicalize`, `New`, and locale info methods |
| Exact mathematical numeric inputs | `decimal` | `Int`, `Uint`, `BigInt`, `Float`, `Parse` |
| Show totals or ranges | `numberformat` | `New`, `Format`, `FormatInt`, `FormatFloat`, `AppendFormat`, `FormatToParts`, `FormatRange` |
| Show delivery dates or intervals | `datetimeformat` | `New`, `Format`, `AppendFormat`, `FormatToParts`, `FormatRange`, `AppendFormatRange` |
| Pick a message's plural category | `pluralrules` | `New`, `Select`, `SelectRange` |
| Join item labels | `listformat` | `New`, `Format`, `AppendFormat`, `FormatToParts` |
| Describe delivery relative to today | `relativetimeformat` | `New`, `Format`, `AppendFormat`, `FormatToParts` |
| Display elapsed time | `durationformat` | `New`, `FromStd`, `Format`, `AppendFormat`, `FormatToParts` |
| Localize a shipping destination code | `displaynames` | `New` and `Of` with a code and an explicit name type |

Import only the formatter packages your application needs so unrelated CLDR tables are never linked into your binary. The root `intl` package (`github.com/agentable/go-intl`) imports only `errors`, `fmt`, and `strings` and provides shared `Error` types, error sentinels (`ErrInvalidOption`, `ErrUnsupportedOption`, `ErrInvalidValue`), `LocaleMatcher`, and `RangeSource`. [Go API documentation](https://pkg.go.dev/github.com/agentable/go-intl)

Use `errors.Is` and `errors.AsType[*intl.Error]` to inspect structured errors. Constructors return option and locale errors. Methods that validate runtime inputs, such as durations or range endpoints, return errors where applicable. [Options and errors](SPECS/12-abstract-operations.md)

To select a translated resource from the locales your application actually ships, construct the experimental matcher from those available locales. A false match result lets the application apply its own fallback. [Resource matching API](x/README.md)

## Development

Run `task test` for offline parallel race tests, or `task verify` for full formatting, linting, dual-module verification, conformance, and vulnerability checks. Node and npm are required only for data regeneration (`task data` / `task data:verify`). [Contributor guide](AGENTS.md)

## License

StarHelm Ltd. licenses first-party code under the agentable Commercial License. [License terms](LICENSE)

Bundled CLDR data retains the Unicode license. Reference-derived fixtures retain the FormatJS and Test262 notices. [Unicode license](LICENSE-UNICODE) · [FormatJS license](LICENSE-FORMATJS) · [Test262 notice](numberformat/testdata/conformance/manual/TEST262_NOTICE)
