// Package pluralrules implements the ECMA-402 Intl.PluralRules constructor.
//
//	rules, _ := pluralrules.New("en-US", pluralrules.Options{})
//	category := rules.Select(decimal.Int(1))
//	_ = category
//
// See README.md for usage examples and SPECS/40-pluralrules.md for the contract.
package pluralrules
