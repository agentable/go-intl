package pluralrules

import (
	"errors"
	"math"
	"math/big"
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
	if got := mustRangeCategory(rules.SelectRange(pubdecimal.Uint(2), pubdecimal.Int(1))); got != One {
		t.Errorf("SelectRange(Uint 2, Int 1) = %s, want one", got)
	}
	if got := mustRangeCategory(rules.SelectRange(pubdecimal.Int(1), pubdecimal.Uint(2))); got != Other {
		t.Errorf("SelectRange(Int 1, Uint 2) = %s, want other", got)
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

func TestOrdinalSelectRangeBigInt(t *testing.T) {
	t.Parallel()

	rules, err := New("az", Options{Type: Ordinal})
	if err != nil {
		t.Fatal(err)
	}
	base := new(big.Int).Exp(big.NewInt(10), big.NewInt(1000), nil)
	one := pubdecimal.BigInt(new(big.Int).Add(base, big.NewInt(1)))
	other := pubdecimal.BigInt(new(big.Int).Add(base, big.NewInt(999)))
	for _, tc := range []struct {
		start, end pubdecimal.Value
		want       Category
	}{
		{other, one, One},
		{one, other, Other},
		{one, one, One},
	} {
		if got, err := rules.SelectRange(tc.start, tc.end); err != nil || got != tc.want {
			t.Errorf("SelectRange() = %s, %v, want %s, nil", got, err, tc.want)
		}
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
	sl, err := New("sl", Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, inf := range []pubdecimal.Value{pubdecimal.Float(math.Inf(1)), negativeInfinity} {
		if got, err := sl.SelectRange(inf, pubdecimal.Int(1)); err != nil || got != Few {
			t.Errorf("sl SelectRange(%v, 1) = %s, %v, want few", inf, got, err)
		}
		if got, err := sl.SelectRange(pubdecimal.Int(1), inf); err != nil || got != Other {
			t.Errorf("sl SelectRange(1, %v) = %s, %v, want other", inf, got, err)
		}
	}
}

func TestSingleCategoryRangeValidatesEndpoints(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		tag  string
		opts Options
	}{{"ja", Options{}}, {"ar", Options{Type: Ordinal}}} {
		f, err := New(tc.tag, tc.opts)
		if err != nil {
			t.Fatal(err)
		}
		nan := pubdecimal.Float(math.NaN())
		_, err = f.SelectRange(pubdecimal.Int(1), nan)
		testcontract.AssertIntlError(t, err, intl.InvalidValue, "pluralrules", "end", "NaN", tc.tag)
		_, err = f.SelectRange(nan, nan)
		testcontract.AssertIntlError(t, err, intl.InvalidValue, "pluralrules", "start", "NaN", tc.tag)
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

func TestCompactFractionDigits(t *testing.T) {
	t.Parallel()

	// stripIfInteger applies to the mantissa before restoring the magnitude.
	for _, tc := range []struct {
		tag                  string
		typ                  Type
		digits               int
		start, end           string
		wantStart, wantRange Category
	}{
		{"lv", Cardinal, 5, "1000.11", "1000.01", Zero, One},
		{"lv", Cardinal, 5, "1000.01", "1000.11", One, Other},
		{"lv", Cardinal, 6, "1000.11", "1000.01", Other, Other},
		{"ru", Cardinal, 3, "1001", "1002", One, Few},
		{"ru", Cardinal, 4, "1001", "1002", Other, Other},
		{"en", Ordinal, 3, "1001", "1001.4", One, One},
		{"en", Ordinal, 3, "1001", "1001.5", One, Other},
	} {
		rules, err := New(tc.tag, Options{
			Type: tc.typ, Notation: CompactNotation,
			MinimumFractionDigits: new(tc.digits), MaximumFractionDigits: new(tc.digits),
			TrailingZeroDisplay: StripIfIntegerTrailingZeroDisplay,
		})
		if err != nil {
			t.Fatal(err)
		}
		start, end := decimalValue(tc.start), decimalValue(tc.end)
		if got := rules.Select(start); got != tc.wantStart {
			t.Errorf("%s %d digits Select(%s) = %s, want %s", tc.tag, tc.digits, start, got, tc.wantStart)
		}
		if got, err := rules.SelectRange(start, end); err != nil || got != tc.wantRange {
			t.Errorf("%s %d digits SelectRange(%s, %s) = %s, %v, want %s", tc.tag, tc.digits, start, end, got, err, tc.wantRange)
		}
	}
}

func TestCompactRoundingCarry(t *testing.T) {
	t.Parallel()

	for _, tag := range []string{"fr", "pt", "pt-PT"} {
		t.Run(tag, func(t *testing.T) {
			t.Parallel()
			testCompactRoundingCarry(t, tag)
		})
	}
}

func testCompactRoundingCarry(t *testing.T, tag string) {
	t.Helper()
	for _, display := range []CompactDisplay{ShortCompactDisplay, LongCompactDisplay} {
		rules, err := New(tag, Options{Notation: CompactNotation, CompactDisplay: display, MaximumFractionDigits: new(0)})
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
			{decimalValue("999499.6"), decimalValue("999500.4"), Other},
			{decimalValue("999500.4"), decimalValue("999499.6"), Other},
			{decimalValue("999500.4"), decimalValue("1000000"), Many},
			{decimalValue("1000000"), decimalValue("999500.4"), Many},
			{decimalValue("999500"), decimalValue("1000000"), Many},
			{pubdecimal.Int(-999_500), pubdecimal.Int(1_000_000), Many},
		} {
			if got, err := rules.SelectRange(tc.start, tc.end); err != nil || got != tc.want {
				t.Errorf("%s SelectRange(%v, %v) = %s, %v, want %s", display, tc.start, tc.end, got, err, tc.want)
			}
		}
	}
}

func TestCompactRoundingIncrement(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		tag               string
		zero, zeroMillion Category
	}{
		{"fr", One, One},
		{"pt", One, One},
		{"pt-PT", Other, Many},
	} {
		for _, display := range []CompactDisplay{ShortCompactDisplay, LongCompactDisplay} {
			rules, err := New(tc.tag, Options{
				Notation: CompactNotation, CompactDisplay: display,
				MaximumFractionDigits: new(0), RoundingIncrement: 5,
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, test := range []struct {
				value int64
				want  Category
			}{
				{0, tc.zero},
				{1_000_000, tc.zeroMillion},
				{-1_000_000, tc.zeroMillion},
				{2_499_999, tc.zeroMillion},
				{2_500_000, Many},
			} {
				if got := rules.SelectInt(test.value); got != test.want {
					t.Errorf("%s %s SelectInt(%d) = %s, want %s", tc.tag, display, test.value, got, test.want)
				}
			}
			for _, pair := range [][2]int64{{-1_000_000, 2_499_999}, {2_499_999, -1_000_000}} {
				start, end := pair[0], pair[1]
				if got, err := rules.SelectRange(pubdecimal.Int(start), pubdecimal.Int(end)); err != nil || got != tc.zeroMillion {
					t.Errorf("%s %s SelectRange(%d, %d) = %s, %v, want %s, nil", tc.tag, display, start, end, got, err, tc.zeroMillion)
				}
			}
		}
	}
}
