# go-intl

Format numbers, dates, lists, durations, and names with zero-dependency Go APIs that follow ECMA-402 Intl and use bundled CLDR data.

## Install

Use the Go toolchain specified in the [module manifest](go.mod).

```sh
go get github.com/agentable/go-intl
```

## Show a receipt in the customer's locale

Parse the customer's locale once, then reuse the price and date formatters across receipts. Specify the currency and time zone explicitly.

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/agentable/go-intl/datetimeformat"
	"github.com/agentable/go-intl/locale"
	"github.com/agentable/go-intl/numberformat"
	"github.com/agentable/go-intl/option"
)

func main() {
	locales, err := locale.ParseList("en-US")
	if err != nil {
		log.Fatal(err)
	}

	prices, err := numberformat.New(locales, numberformat.Options{
		Style:    option.String(numberformat.CurrencyStyle),
		Currency: new("USD"),
	})
	if err != nil {
		log.Fatal(err)
	}

	dates, err := datetimeformat.New(locales, datetimeformat.Options{
		DateStyle: option.String(datetimeformat.LongStyle),
		TimeZone:  new("America/New_York"),
	})
	if err != nil {
		log.Fatal(err)
	}

	date, err := dates.Format(time.Date(2026, time.May, 8, 14, 30, 0, 0, time.UTC))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(prices.Format(numberformat.Float(1234.5)))
	fmt.Println(date)
}
```

The receipt displays:

```text
$1,234.50
May 8, 2026
```

Use `numberformat.ParseValue` for exact base-10 text and `FormatToParts` when the UI needs separate currency, integer, and fraction spans. For the locale actually used, inspect the formatter's `ResolvedOptions()`. A formatter's `SupportedLocalesOf` reports what its bundled data can serve.

## Match a TypeScript number format

To print a whole quantity without thousands separators, use the same options as the storefront.

```ts
const quantity = new Intl.NumberFormat('en-US', {
  maximumFractionDigits: 0, useGrouping: false,
})
quantity.format(1234.5) // "1235"
```

Reuse `locales` from the receipt example. Use `new` for literals and `option.String` for typed string constants.

```go
quantity, err := numberformat.New(locales, numberformat.Options{
	MaximumFractionDigits: new(0),
	UseGrouping:           option.String(numberformat.UseGroupingFalse),
})
if err != nil {
	log.Fatal(err)
}
fmt.Println(quantity.Format(numberformat.Float(1234.5))) // 1235
```

Omitting `MaximumFractionDigits` keeps the fraction and prints `1234.5`. If the storefront sends the string `"false"` or `"true"`, omit `UseGrouping` to keep the notation's default. Boolean `true` maps to `numberformat.UseGroupingAlways`.

## Add localized receipt details

| Task | Package | Operations |
| --- | --- | --- |
| Normalize requested locale identifiers | `locale` | `Parse`, `ParseList`, and locale information getters |
| Show totals or ranges | `numberformat` | `New`, `Format`, `FormatToParts`, `FormatRange` |
| Show delivery dates or intervals | `datetimeformat` | `New`, `Format`, `FormatToParts`, `FormatRange` |
| Pick a message's plural category | `pluralrules` | `New`, `Select`, `SelectRange` |
| Join item labels | `listformat` | `New`, `Format`, `FormatToParts` |
| Describe delivery relative to today | `relativetimeformat` | `New`, `Format` and `FormatToParts` with a signed amount and unit |
| Display elapsed time | `durationformat` | `New`, `Format` and `FormatToParts` with a `Duration` record |
| Localize a shipping destination code | `displaynames` | `New` and `Of` with a code and an explicit name type |

Import a constructor package directly when your application uses one formatter. The root package exposes the Intl namespace helpers, constructor aliases, and common error categories. [Go API documentation](https://pkg.go.dev/github.com/agentable/go-intl)

Use `errors.Is` to handle root categories such as `ErrInvalidOption`. Constructors return option and locale errors. Methods that validate runtime inputs, such as a duration or range endpoints, may also return an error. [Options and errors](SPECS/12-abstract-operations.md)

To select a translated resource from the locales your application actually ships, construct the experimental matcher from those available locales. A false match result lets the application apply its own fallback. [Resource matching API](x/README.md)

## Development

Run `task verify` from the repository root. Node and npm are required for data-backed checks. [Contributor guide](AGENTS.md)

## License

StarHelm Ltd. licenses first-party code under the agentable Commercial License. [License terms](LICENSE)

Bundled CLDR data retains the Unicode license. Reference-derived fixtures retain the FormatJS and Test262 notices. [Unicode license](LICENSE-UNICODE) · [FormatJS license](LICENSE-FORMATJS) · [Test262 notice](numberformat/testdata/conformance/manual/TEST262_NOTICE)
