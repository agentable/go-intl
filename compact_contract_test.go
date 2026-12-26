package intl_test

import (
	"testing"

	"github.com/agentable/go-intl/numberformat"
	"github.com/agentable/go-intl/pluralrules"
)

func TestCompactNumberFormatAndPluralRulesUseDistinctPluralInputs(t *testing.T) {
	t.Parallel()

	format, err := numberformat.New("ru", numberformat.Options{
		Notation:       numberformat.CompactNotation,
		CompactDisplay: numberformat.LongCompactDisplay,
	})
	if err != nil {
		t.Fatal(err)
	}
	rules, err := pluralrules.New("ru", pluralrules.Options{
		Notation:       pluralrules.CompactNotation,
		CompactDisplay: pluralrules.LongCompactDisplay,
	})
	if err != nil {
		t.Fatal(err)
	}

	if got := format.FormatInt(2000); got != "2 тысячи" {
		t.Fatalf("NumberFormat compact FormatInt(2000) = %q, want %q", got, "2 тысячи")
	}
	if got := rules.SelectInt(2000); got != pluralrules.Many {
		t.Fatalf("PluralRules compact SelectInt(2000) = %s, want %s", got, pluralrules.Many)
	}
}
