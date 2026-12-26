package pluralrules

import (
	pubdecimal "github.com/agentable/go-intl/decimal"
)

var _ func(*PluralRules, pubdecimal.Value) Category = (*PluralRules).Select

func mustRangeCategory(category Category, err error) Category {
	if err != nil {
		panic(err)
	}
	return category
}

func decimalValue(s string) pubdecimal.Value {
	value, err := pubdecimal.Parse(s)
	if err != nil {
		panic(err)
	}
	return value
}
