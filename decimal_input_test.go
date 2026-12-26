package intl_test

import (
	"errors"
	"math/big"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/decimal"
	"github.com/agentable/go-intl/numberformat"
	"github.com/agentable/go-intl/pluralrules"
)

func TestDecimalParseRejectsBackendSpecialSpellings(t *testing.T) {
	t.Parallel()

	for _, input := range []string{"inf", "-inf", "+inf", "nan", "sNaN", "NAN", "infinity", "NaN42", "-NaN"} {
		t.Run(input, func(t *testing.T) {
			t.Parallel()
			_, err := decimal.Parse(input)
			if !errors.Is(err, intl.ErrInvalidValue) {
				t.Fatalf("decimal.Parse(%q) error = %v, want intl.ErrInvalidValue", input, err)
			}
			detail, ok := errors.AsType[*intl.Error](err)
			if !ok || detail.Owner != "decimal" || detail.Name != "value" || detail.Value != input {
				t.Fatalf("decimal.Parse(%q) error details = %#v", input, detail)
			}
		})
	}
}

func TestDecimalStringNumericGrammar(t *testing.T) {
	t.Parallel()
	nf, err := numberformat.New("en", numberformat.Options{UseGrouping: numberformat.UseGroupingFalse, MaximumFractionDigits: new(2)})
	if err != nil {
		t.Fatal(err)
	}
	pr, err := pluralrules.New("en", pluralrules.Options{})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ input, text, category string }{
		{"", "0", "other"}, {" \t\n\r\v\f\u00a0\u1680\u2000\u2028\u2029\u202f\u205f\u3000\ufeff", "0", "other"},
		{" 1 ", "1", "one"}, {"0b1", "1", "one"}, {"0B10", "2", "other"},
		{"0o10", "8", "other"}, {"0O1", "1", "one"}, {"0x10", "16", "other"}, {"0Xf", "15", "other"},
		{"+.5", "0.5", "other"}, {"1.e0", "1", "one"}, {"-0.0", "-0", "other"},
		{"9007199254740993.1", "9007199254740993.1", "other"}, {"0x20000000000001", "9007199254740993", "other"},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			t.Parallel()
			v, err := decimal.Parse(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if got := nf.Format(v); got != tc.text {
				t.Errorf("Format = %q, want %q", got, tc.text)
			}
			if got := pr.Select(v).String(); got != tc.category {
				t.Errorf("Select = %q, want %q", got, tc.category)
			}
		})
	}
	for _, input := range []string{"\u00851", "\u180e1", "\u200b1", "1_000", "0x", "0b2", "0o8", "+0x1", "-0b1", "0x+1", "1e", ".", "1 2", "1e1.2"} {
		if _, err := decimal.Parse(input); !errors.Is(err, intl.ErrInvalidValue) {
			t.Errorf("decimal.Parse(%q): %v", input, err)
		}
	}
}

func TestDecimalNormalizeStringExtremes(t *testing.T) {
	t.Parallel()
	nf, err := numberformat.New("en", numberformat.Options{UseGrouping: numberformat.UseGroupingFalse})
	if err != nil {
		t.Fatal(err)
	}
	pr, err := pluralrules.New("en", pluralrules.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ input, text string }{{"1e309", "∞"}, {"-1e309", "-∞"}, {"1e-400", "0"}, {"-1e-400", "-0"}} {
		v, err := decimal.Parse(tc.input)
		if err != nil {
			t.Fatal(err)
		}
		if got := nf.Format(v); got != tc.text {
			t.Errorf("Format(%s) = %q", tc.input, got)
		}
		var text string
		for _, part := range nf.FormatToParts(v) {
			text += part.Value
		}
		if text != tc.text {
			t.Errorf("parts(%s) = %q", tc.input, text)
		}
		ranged, err := nf.FormatRange(v, v)
		if err != nil || ranged != "~"+tc.text {
			t.Errorf("range(%s) = %q, %v", tc.input, ranged, err)
		}
		parts, err := nf.FormatRangeToParts(v, v)
		if err != nil {
			t.Fatal(err)
		}
		text = ""
		for _, part := range parts {
			text += part.Value
			if part.Source != intl.Shared {
				t.Errorf("range source = %s", part.Source)
			}
		}
		if text != ranged {
			t.Errorf("range parts = %q, want %q", text, ranged)
		}
		if got := pr.Select(v); got != pluralrules.Other {
			t.Errorf("Select(%s) = %s", tc.input, got)
		}
		if got, err := pr.SelectRange(v, v); err != nil || got != pluralrules.Other {
			t.Errorf("SelectRange(%s) = %s, %v", tc.input, got, err)
		}
	}
	integer := new(big.Int).Exp(big.NewInt(10), big.NewInt(309), nil)
	if got := nf.Format(decimal.BigInt(integer)); got != integer.String() {
		t.Errorf("BigInt was range-normalized: %s", got)
	}
}

func TestDecimalBigIntRoundTrip(t *testing.T) {
	t.Parallel()

	standard, err := numberformat.New("en", numberformat.Options{UseGrouping: numberformat.UseGroupingFalse})
	if err != nil {
		t.Fatal(err)
	}
	scientific, err := numberformat.New("en", numberformat.Options{Notation: numberformat.ScientificNotation})
	if err != nil {
		t.Fatal(err)
	}
	rules, err := pluralrules.New("ru", pluralrules.Options{})
	if err != nil {
		t.Fatal(err)
	}
	power := new(big.Int).Exp(big.NewInt(10), big.NewInt(400), nil)
	for _, tc := range []struct {
		n    *big.Int
		want pluralrules.Category
	}{
		{power, pluralrules.Many},
		{new(big.Int).Add(power, big.NewInt(1)), pluralrules.One},
	} {
		v := decimal.BigInt(tc.n)
		text, err := v.MarshalText()
		if err != nil {
			t.Fatal(err)
		}
		var restored decimal.Value
		if err := restored.UnmarshalText(text); err != nil {
			t.Fatal(err)
		}
		for _, value := range []decimal.Value{v, restored} {
			if got := standard.Format(value); got != tc.n.String() {
				t.Errorf("Format() = %q, want %s", got, tc.n)
			}
			if got := scientific.Format(value); got != "1E400" {
				t.Errorf("scientific Format() = %q, want 1E400", got)
			}
			if got := rules.Select(value); got != tc.want {
				t.Errorf("Select(%s) = %s, want %s", value, got, tc.want)
			}
		}
	}
}
