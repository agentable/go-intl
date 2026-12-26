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

// ExamplePluralRules_SelectRange demonstrates Intl.PluralRules.prototype.selectRange from ECMA-402.
func ExamplePluralRules_SelectRange() {
	rules, err := pluralrules.New("en", pluralrules.Options{})
	if err != nil {
		panic(err)
	}

	category, err := rules.SelectRange(decimal.Int(1), decimal.Int(2))
	if err != nil {
		panic(err)
	}
	fmt.Println(category)

	// Output:
	// other
}
