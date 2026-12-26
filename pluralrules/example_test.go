package pluralrules_test

import (
	"fmt"

	"github.com/agentable/go-intl/decimal"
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
