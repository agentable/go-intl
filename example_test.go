package intl_test

import (
	"errors"
	"fmt"
	"time"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/datetimeformat"
	"github.com/agentable/go-intl/locale"
	"github.com/agentable/go-intl/numberformat"
)

// Example_errorKind classifies a constructor error by category through the
// exported Error.Kind field and the root ErrorKind constants — the struct-based
// alternative to errors.Is against a sentinel.
func Example_errorKind() {
	_, err := numberformat.New("en-US", numberformat.Options{
		Style:    numberformat.CurrencyStyle,
		Currency: "US", // not a 3-letter ISO 4217 code
	})

	if intlErr, ok := errors.AsType[*intl.Error](err); ok {
		switch intlErr.Kind {
		case intl.InvalidOption:
			fmt.Println("invalid option:", intlErr.Name)
		default:
			fmt.Println("other:", intlErr.Kind)
		}
	}

	// Output:
	// invalid option: currency
}

func Example_canonicalLocales() {
	locales := locale.MustParseList("en-us", "en-US", "zh-Hans-CN-u-nu-latn")

	for _, loc := range locale.Canonicalize(locales) {
		fmt.Println(loc.String())
	}

	// Output:
	// en-US
	// zh-Hans-CN-u-nu-latn
}

func Example_numberFormat() {
	format, err := numberformat.New("en-US", numberformat.Options{
		Style:    numberformat.CurrencyStyle,
		Currency: "USD",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(format.FormatFloat(1234.5))

	// Output:
	// $1,234.50
}

func Example_dateTimeFormat() {
	format, err := datetimeformat.New("en-US", datetimeformat.Options{
		Year:     datetimeformat.NumericFieldStyle,
		Month:    datetimeformat.ShortMonthStyle,
		Day:      datetimeformat.NumericFieldStyle,
		TimeZone: "UTC",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(format.Format(time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)))

	// Output:
	// May 8, 2026
}
