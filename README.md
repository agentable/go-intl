# go-intl

Format numbers, dates, durations and names offline with ECMA-402 Intl APIs and bundled CLDR data

## Features

- **Format prices** from decimal text with locale-specific currency signs and grouping.
- **Show dates and ranges** in the customer's time zone.
- **Localize labels** with plural rules, list formatting and region names.
- **Style individual parts** of a formatted value or append it to a byte buffer.

## Install

Use [Go 1.27.5](go.mod) or later.

```sh
go get github.com/agentable/go-intl
```

When upgrading from v0.5.24, use `*locale.Locale` for a nullable JSON
field. With `encoding/json/v2`, a `locale.Locale` value rejects `null`.
Encoding also rejects unknown grouping strategies and plural categories.
See [JSON records](SPECS/73-json-records.md) for the accepted values.

## Show a receipt in the customer's locale

Choose the customer's locale, the transaction currency, and the time zone
for the purchase date. Reuse the formatters across requests that share those settings.

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/agentable/go-intl/datetimeformat"
	"github.com/agentable/go-intl/decimal"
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

	total, err := decimal.Parse("1234.50")
	if err != nil {
		log.Fatal(err)
	}
	instant := time.Date(2026, time.May, 8, 2, 30, 0, 0, time.UTC)
	fmt.Println(prices.Format(total))
	fmt.Println(dates.Format(instant))
}
```

The purchase took place on May 8 in UTC. In New York it was still May 7.

```text
$1,234.50
May 7, 2026
```

`decimal.Parse` preserves the amount from its decimal text. Use
`prices.FormatToParts(total)` to style the currency and digits separately,
or `buf = prices.AppendFormat(buf, total)` to reuse a byte buffer.

For an arbitrary-size integer, pass `decimal.BigInt(n)` directly to the
formatter. To save and restore a value, pair `MarshalText` with `UnmarshalText`
or use JSON strings. `decimal.Parse` applies Intl overflow rules to numeric
strings. See [storing large integers](SPECS/73-json-records.md#decimal-values).

Keep the original item count as an `int64` for calculations. Pass
`decimal.Int(count)` to the formatter when rendering the receipt.

## Match a TypeScript number format

To print a whole quantity without thousands separators, use the same options as the storefront.

```ts
const quantity = new Intl.NumberFormat('en-US', {
  maximumFractionDigits: 0, useGrouping: false,
})
quantity.format(1234.5) // "1235"
```

In Go, `new(0)` sets an explicit limit of zero fraction digits. Add this
code inside `main` above.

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
If these settings come from JSON, [map the input fields explicitly](SPECS/73-json-records.md#constructor-inputs)
to preserve both `0` and `false`.

## Add localized receipt details

Import the packages you need from `github.com/agentable/go-intl`.

| Task | Package | Start with |
| --- | --- | --- |
| Parse language preferences | [`locale`](locale/) | `ParseList`, `Canonicalize` |
| Read an exact amount | [`decimal`](decimal/) | `Parse` |
| Show a total or price range | [`numberformat`](numberformat/) | `Format`, `FormatRange` |
| Show a delivery date or interval | [`datetimeformat`](datetimeformat/) | `Format`, `FormatRange` |
| Select a plural category for an item count | [`pluralrules`](pluralrules/) | `SelectInt` |
| Join item labels | [`listformat`](listformat/) | `Format` |
| Express delivery as “in 3 days” | [`relativetimeformat`](relativetimeformat/) | `Format` |
| Display elapsed time | [`durationformat`](durationformat/) | `FromStd`, `Format` |
| Show a destination name from a region code | [`displaynames`](displaynames/) | `New`, `Of` |

When a range crosses a time change, distinct local times keep their
individual offsets. A zone name such as ET can still appear once.
When clocks go back, `FormatRange` can show a single local time for two
different instants. To show both offsets, [format departure and arrival
separately](datetimeformat/example_test.go).

## Choose a locale

Pass a tag to `New` or an ordered `locale.List` to `NewForLocales`.
Check which preferences a formatter supports with `SupportedLocalesOf`.
The default best-fit matcher can select a different language. Set
`LocaleMatcher: intl.Lookup` to limit matching to the requested tags and
their lookup fallbacks. Read `ResolvedOptions().Locale` to see which locale
the formatter selected, including the default `en` when no tag matches.

For example, add `"github.com/agentable/go-intl/locale"` to the imports
to normalize a customer's preferences and remove duplicate tags before matching.

```go
preferences, err := locale.ParseList("en-us", "en-US", "fr-CA")
if err != nil {
	log.Fatal(err)
}
for _, tag := range locale.Canonicalize(preferences) {
	fmt.Println(tag.String())
}
// en-US
// fr-CA
```

To select one of your own translations, use the experimental
[resource matcher](x/README.md). Your application chooses the fallback when
no resource matches.

## Handle errors

Use `errors.Is` with `intl.ErrInvalidOption`, `intl.ErrUnsupportedOption`,
or `intl.ErrInvalidValue` to classify failures. For the field name, rejected
value, and expected input, use `detail, ok := errors.AsType[*intl.Error](err)`.
For a price range with a NaN endpoint, `detail.Name` identifies `start` or
`end`. If `errors.Is(err, intl.ErrRoundingTypeConflict)` is true, remove
the rounding increment or switch to fixed fraction digits.
See [options and errors](SPECS/12-abstract-operations.md) and the
[Go API documentation](https://pkg.go.dev/github.com/agentable/go-intl).

## Development

Run [`go test -run '^Example' .`](example_test.go) to try the formatters.
The [Taskfile](Taskfile.yml) and [contributor guide](Agents.md) cover offline
tests, conformance fixtures and data generation.

## License

StarHelm Ltd. licenses first-party code under the agentable Commercial License. [License terms](LICENSE)

Bundled CLDR data retains the Unicode license. Reference-derived fixtures retain the FormatJS and Test262 notices. [Unicode license](LICENSE-UNICODE) · [FormatJS license](LICENSE-FORMATJS) · [Test262 notice](numberformat/testdata/conformance/manual/TEST262_NOTICE)
