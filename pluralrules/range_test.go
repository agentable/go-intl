package pluralrules

import (
	"errors"
	"math"
	"testing"

	intl "github.com/agentable/go-intl"
	pubdecimal "github.com/agentable/go-intl/decimal"
	"github.com/agentable/go-intl/internal/decimal"
	"github.com/agentable/go-intl/internal/testcontract"
)

func TestPluralRulesSelectRange(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		locale string
		start  int
		end    int
		want   Category
	}{
		{name: "english one to other", locale: "en", start: 1, end: 2, want: Other},
		{name: "english equal", locale: "en", start: 1, end: 1, want: One},
		{name: "french equal zero", locale: "fr", start: 0, end: 0, want: One},
		{name: "french one to other", locale: "fr", start: 0, end: 2, want: Other},
		{name: "czech missing few to one", locale: "cs", start: 2, end: 1, want: Other},
		{name: "czech explicit one to few", locale: "cs", start: 1, end: 2, want: Few},
		{name: "chinese fallback", locale: "zh", start: 1, end: 5, want: Other},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rules, err := New(tc.locale, Options{})
			if err != nil {
				t.Fatal(err)
			}
			if got := mustRangeCategory(rules.SelectRange(pubdecimal.Int(int64(tc.start)), pubdecimal.Int(int64(tc.end)))); got != tc.want {
				t.Fatalf("SelectRange(%v, %v) = %s, want %s", tc.start, tc.end, got, tc.want)
			}
		})
	}
}

func TestPluralRulesSelectRangeFractionalEndpoint(t *testing.T) {
	t.Parallel()

	rules, err := New("ar", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustRangeCategory(rules.SelectRange(pubdecimal.Int(3), pubdecimal.Float(3.5))); got != Other {
		t.Fatalf("SelectRange(3, 3.5) = %s, want other", got)
	}
}

func TestPluralRulesSelectRangeDecimal(t *testing.T) {
	t.Parallel()

	rules, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	got, err := rules.SelectRange(decimalValue("1"), decimalValue("1.0"))
	if err != nil {
		t.Fatal(err)
	}
	if got != One {
		t.Fatalf("SelectRange(1, 1.0) = %s, want %s", got, One)
	}

	got, err = rules.SelectRange(decimalValue("1.0"), decimalValue("1.00"))
	if err != nil {
		t.Fatal(err)
	}
	if got != One {
		t.Fatalf("SelectRange(1.0, 1.00) = %s, want %s", got, One)
	}

	got, err = rules.SelectRange(decimalValue("1"), decimalValue("1"))
	if err != nil {
		t.Fatal(err)
	}
	if got != One {
		t.Fatalf("SelectRange(1, 1) = %s, want %s", got, One)
	}
}

func TestPluralRulesSelectRangeReversedPreservesInputOrder(t *testing.T) {
	t.Parallel()

	rules, err := New("az", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustRangeCategory(rules.SelectRange(pubdecimal.Int(2), pubdecimal.Int(1))); got != One {
		t.Fatalf("SelectRange(Int 2, 1) = %s, want %s", got, One)
	}
	if got := mustRangeCategory(rules.SelectRange(pubdecimal.Uint(2), pubdecimal.Uint(1))); got != One {
		t.Fatalf("SelectRange(Uint 2, 1) = %s, want %s", got, One)
	}
	gotFloat, err := rules.SelectRange(pubdecimal.Float(2), pubdecimal.Float(1))
	if err != nil {
		t.Fatal(err)
	}
	if gotFloat != One {
		t.Fatalf("SelectRange(Float 2, 1) = %s, want %s", gotFloat, One)
	}
	gotDecimal, err := rules.SelectRange(decimalValue("2"), decimalValue("1"))
	if err != nil {
		t.Fatal(err)
	}
	if gotDecimal != One {
		t.Fatalf("SelectRange(Decimal 2, 1) = %s, want %s", gotDecimal, One)
	}
}

func TestPluralRulesSelectRangeUsesFormattedEqualityAfterRounding(t *testing.T) {
	t.Parallel()

	rules, err := New("en", Options{MaximumFractionDigits: new(0)})
	if err != nil {
		t.Fatal(err)
	}
	got, err := rules.SelectRange(decimalValue("1.2"), decimalValue("1.3"))
	if err != nil {
		t.Fatal(err)
	}
	if got != One {
		t.Fatalf("SelectRange(1.2, 1.3) = %s, want %s", got, One)
	}
}

func TestPluralRulesSelectRangeAcceptsInfinity(t *testing.T) {
	t.Parallel()

	rules, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	positiveInfinity, err := pubdecimal.Parse("Infinity")
	if err != nil {
		t.Fatal(err)
	}
	negativeInfinity, err := pubdecimal.Parse("-Infinity")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name       string
		start, end pubdecimal.Value
	}{
		{name: "positive_start", start: pubdecimal.Float(math.Inf(1)), end: pubdecimal.Int(1)},
		{name: "positive_end", start: pubdecimal.Int(1), end: pubdecimal.Float(math.Inf(1))},
		{name: "negative_start", start: pubdecimal.Float(math.Inf(-1)), end: pubdecimal.Int(1)},
		{name: "negative_end", start: pubdecimal.Int(1), end: pubdecimal.Float(math.Inf(-1))},
		{name: "equal_positive", start: pubdecimal.Float(math.Inf(1)), end: pubdecimal.Float(math.Inf(1))},
		{name: "decimal_tokens", start: positiveInfinity, end: negativeInfinity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := rules.SelectRange(tc.start, tc.end)
			if err != nil || got != Other {
				t.Fatalf("SelectRange() = %s, %v; want %s, nil", got, err, Other)
			}
		})
	}
}

func TestPluralRulesSelectRangeRejectsNaN(t *testing.T) {
	t.Parallel()

	rules, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	decimalNaN, err := pubdecimal.Parse("NaN")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name       string
		start, end pubdecimal.Value
		field      string
	}{
		{name: "float_start", start: pubdecimal.Float(math.NaN()), end: pubdecimal.Int(1), field: "start"},
		{name: "float_end", start: pubdecimal.Int(1), end: pubdecimal.Float(math.NaN()), field: "end"},
		{name: "decimal_start", start: decimalNaN, end: pubdecimal.Int(1), field: "start"},
		{name: "decimal_end", start: pubdecimal.Int(1), end: decimalNaN, field: "end"},
		{name: "both", start: decimalNaN, end: pubdecimal.Float(math.NaN()), field: "start"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := rules.SelectRange(tc.start, tc.end)
			if got != Other {
				t.Errorf("SelectRange() = %v, want Other", got)
			}
			if !errors.Is(err, intl.ErrInvalidValue) || !errors.Is(err, decimal.ErrInvalidDecimal) {
				t.Fatalf("SelectRange() error = %v, want intl.ErrInvalidValue and ErrInvalidDecimal", err)
			}
			testcontract.AssertIntlError(t, err, intl.InvalidValue, "pluralrules", tc.field, "NaN", "en")
			testcontract.AssertErrorExpected(t, err, "a numeric value other than NaN")
			if got, err := rules.SelectRange(pubdecimal.Float(1), pubdecimal.Int(1)); err != nil || got != One {
				t.Errorf("SelectRange() after invalid range = %s, %v, want One, nil", got, err)
			}
		})
	}
}

func TestPluralRulesUnsignedSelectionWrappers(t *testing.T) {
	t.Parallel()

	rules, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustRangeCategory(rules.SelectRange(pubdecimal.Uint(1), pubdecimal.Uint(2))); got != Other {
		t.Fatalf("SelectRange(Uint 1, 2) = %s, want %s", got, Other)
	}
	if got := mustRangeCategory(rules.SelectRange(pubdecimal.Uint(1), pubdecimal.Uint(1))); got != One {
		t.Fatalf("SelectRange(Uint 1, 1) = %s, want %s", got, One)
	}
	if got := mustRangeCategory(rules.SelectRange(pubdecimal.Uint(2), pubdecimal.Uint(2))); got != Other {
		t.Fatalf("SelectRange(Uint 2, 2) = %s, want %s", got, Other)
	}
}

func TestCompactRoundedSourceDeterminesCategory(t *testing.T) {
	t.Parallel()
	for _, display := range []CompactDisplay{ShortCompactDisplay, LongCompactDisplay} {
		rules, err := New("fr", Options{Notation: CompactNotation, CompactDisplay: display, MaximumFractionDigits: new(0)})
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			value string
			want  Category
		}{
			{"999499", Other},
			{"999499.6", Other},
			{"999500", Many},
			{"999500.4", Many},
			{"-999500.4", Many},
			{"999999", Many},
			{"999999.4", Many},
			{"999999.6", Many},
			{"1000000", Many},
			{"1200000", Many},
			{"1", One},
		} {
			if got := rules.Select(decimalValue(tc.value)); got != tc.want {
				t.Errorf("%s %s = %s, want %s", display, tc.value, got, tc.want)
			}
		}
		for _, tc := range []struct {
			start, end pubdecimal.Value
			want       Category
		}{
			{pubdecimal.Int(1), pubdecimal.Int(1_000_000), Other},
			{pubdecimal.Float(1_000_000), pubdecimal.Float(1), Other},
			{pubdecimal.Int(1_000_000), pubdecimal.Int(1_000_000_000), Other},
			{decimalValue("999500"), decimalValue("1000000"), Many},
			{pubdecimal.Int(-999_500), pubdecimal.Int(1_000_000), Many},
		} {
			if got, err := rules.SelectRange(tc.start, tc.end); err != nil || got != tc.want {
				t.Errorf("%s SelectRange(%v, %v) = %s, %v, want %s", display, tc.start, tc.end, got, err, tc.want)
			}
		}
	}
}
