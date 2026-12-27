package pluralrules_test

import (
	"errors"
	"fmt"
	"math"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/decimal"
	"github.com/agentable/go-intl/numberformat"
	"github.com/agentable/go-intl/pluralrules"
)

// Example demonstrates Intl.PluralRules.prototype.select from ECMA-402.
func Example() {
	rules, err := pluralrules.New("en", pluralrules.Options{})
	if err != nil {
		panic(err)
	}

	fmt.Println(rules.SelectInt(1))
	fmt.Println(rules.SelectInt(2))

	// Output:
	// one
	// other
}

// Example_options demonstrates Intl.PluralRules constructor options from ECMA-402.
func Example_options() {
	rules, err := pluralrules.New("en", pluralrules.Options{
		Type: pluralrules.Ordinal,
	})
	if err != nil {
		panic(err)
	}

	for _, n := range []int64{1, 2, 3, 4} {
		fmt.Printf("%d: %s\n", n, rules.SelectInt(n))
	}

	// Output:
	// 1: one
	// 2: two
	// 3: few
	// 4: other
}

// Use the same precision for the displayed number and its plural category.
func ExamplePluralRules_Select_precision() {
	count := decimal.Float(1.04)
	for digits := range 2 {
		numbers, err := numberformat.New("en", numberformat.Options{
			MinimumFractionDigits: &digits,
			MaximumFractionDigits: &digits,
		})
		if err != nil {
			panic(err)
		}
		rules, err := pluralrules.New("en", pluralrules.Options{
			MinimumFractionDigits: &digits,
			MaximumFractionDigits: &digits,
		})
		if err != nil {
			panic(err)
		}
		fmt.Println(numbers.Format(count), rules.Select(count))
	}

	// Output:
	// 1 one
	// 1.0 other
}

// French compact notation rounds 999,500 up to one million here.
func ExamplePluralRules_SelectRange() {
	rules, err := pluralrules.New("fr", pluralrules.Options{
		Notation:              pluralrules.CompactNotation,
		MaximumFractionDigits: new(0),
	})
	if err != nil {
		panic(err)
	}

	for _, start := range []int64{1, 999_500} {
		category, err := rules.SelectRange(decimal.Int(start), decimal.Int(1_000_000))
		if err != nil {
			panic(err)
		}
		fmt.Println(category)
	}

	// Output:
	// other
	// many
}

// Check the error before using Other to choose a translation.
func ExamplePluralRules_SelectRange_invalidEndpoint() {
	rules, err := pluralrules.New("fr", pluralrules.Options{
		Notation:              pluralrules.CompactNotation,
		MaximumFractionDigits: new(0),
	})
	if err != nil {
		panic(err)
	}

	for _, end := range []decimal.Value{decimal.Int(1_000_000), decimal.Float(math.NaN())} {
		category, err := rules.SelectRange(decimal.Int(1), end)
		if err != nil {
			detail, ok := errors.AsType[*intl.Error](err)
			if !ok || !errors.Is(err, intl.ErrInvalidValue) {
				panic(err)
			}
			fmt.Println(detail.Name, detail.Value)
			continue
		}
		fmt.Println(category)
	}

	// Output:
	// other
	// end NaN
}
