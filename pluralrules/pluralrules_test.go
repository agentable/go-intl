package pluralrules

import (
	"errors"
	"math"
	"strings"
	"sync"
	"testing"

	intl "github.com/agentable/go-intl"
	pubdecimal "github.com/agentable/go-intl/decimal"
	ecma402nf "github.com/agentable/go-intl/internal/ecma402/numberformat"
	pluralop "github.com/agentable/go-intl/internal/plural"

	"github.com/agentable/go-intl/internal/decimal"
	"github.com/agentable/go-intl/internal/testcontract"
)

func TestCategoryMatchesInternalOrder(t *testing.T) {
	t.Parallel()

	tests := []struct {
		public   Category
		internal pluralop.Category
	}{
		{Zero, pluralop.Zero},
		{One, pluralop.One},
		{Two, pluralop.Two},
		{Few, pluralop.Few},
		{Many, pluralop.Many},
		{Other, pluralop.Other},
	}
	for _, tc := range tests {
		t.Run(tc.public.String(), func(t *testing.T) {
			t.Parallel()

			if Category(tc.internal) != tc.public {
				t.Fatalf("Category(%s) = %s, want %s", tc.internal, Category(tc.internal), tc.public)
			}
			if pluralop.Category(tc.public) != tc.internal {
				t.Fatalf("internal Category(%s) = %s, want %s", tc.public, pluralop.Category(tc.public), tc.internal)
			}
		})
	}
}

func TestPluralRulesSelectCardinal(t *testing.T) {
	t.Parallel()

	rules, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		in   int
		want Category
	}{
		{0, Other},
		{1, One},
		{2, Other},
		{-1, One},
		{-2, Other},
	}
	for _, tc := range tests {
		if got := rules.SelectInt(int64(tc.in)); got != tc.want {
			t.Fatalf("SelectInt(%v) = %s, want %s", tc.in, got, tc.want)
		}
	}
}

func TestPluralRulesIntegerRanges(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		tag  string
		opts Options
		in   float64
		want Category
	}{
		{"ar", Options{}, 3.5, Other},
		{"ar", Options{}, 103.5, Other},
		{"ar", Options{MinimumFractionDigits: new(1)}, 3, Few},
		{"ar", Options{Type: Ordinal}, 3, Other},
		{"zh", Options{}, math.MaxFloat64, Other},
		{"ar", Options{MaximumFractionDigits: new(0)}, 3.5, Few},
		{"ar", Options{MinimumFractionDigits: new(18)}, 123, Many},
		{"ar", Options{MinimumFractionDigits: new(18)}, 123.5, Other},
		{"en", Options{Type: Ordinal, MinimumFractionDigits: new(100)}, 123, Few},
		{"en", Options{Type: Ordinal, MinimumFractionDigits: new(100)}, 123.5, Other},
		{"ne", Options{Type: Ordinal}, 1.5, Other},
	} {
		rules, err := New(tc.tag, tc.opts)
		if err != nil {
			t.Fatal(err)
		}
		if got := rules.SelectFloat(tc.in); got != tc.want {
			t.Errorf("%s Select(%g) = %s, want %s", tc.tag, tc.in, got, tc.want)
		}
	}
}

func TestPluralRulesSelectOrdinal(t *testing.T) {
	t.Parallel()

	rules, err := New("en", Options{Type: Ordinal})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		in   int
		want Category
	}{
		{1, One},
		{2, Two},
		{3, Few},
		{4, Other},
		{11, Other},
		{21, One},
	}
	for _, tc := range tests {
		if got := rules.SelectInt(int64(tc.in)); got != tc.want {
			t.Fatalf("SelectInt(%v) = %s, want %s", tc.in, got, tc.want)
		}
	}
}

func TestPluralRulesSelectUsesExactLargeOperands(t *testing.T) {
	t.Parallel()

	ordinal, err := New("en", Options{Type: Ordinal})
	if err != nil {
		t.Fatal(err)
	}
	ordinalTests := []struct {
		in   string
		want Category
	}{
		{in: "10000000000001", want: One},
		{in: "10000000000002", want: Two},
		{in: "10000000000003", want: Few},
		{in: "10000000000011", want: Other},
	}
	for _, tc := range ordinalTests {
		got := ordinal.Select(decimalValue(tc.in))
		if got != tc.want {
			t.Fatalf("ordinal SelectDecimal(%s) = %s, want %s", tc.in, got, tc.want)
		}
	}

	cardinal, err := New("fr", Options{})
	if err != nil {
		t.Fatal(err)
	}
	got := cardinal.Select(decimalValue("1000000000000"))
	if got != Many {
		t.Fatalf("fr SelectDecimal(1000000000000) = %s, want %s", got, Many)
	}
	got = cardinal.Select(decimalValue("1000000000001"))
	if got != Other {
		t.Fatalf("fr SelectDecimal(1000000000001) = %s, want %s", got, Other)
	}
}

func TestPluralRulesLargeVisibleFraction(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		tag  string
		typ  Type
		in   string
		want Category
	}{
		{"en", Ordinal, "100000000000000000023", Few},
		{"en", Ordinal, "100000000000000000013", Other},
		{"en", Ordinal, "100000000000000000023.5", Other},
		{"ar", Cardinal, "100000000000000000023", Many},
		{"ar", Cardinal, "100000000000000000023.5", Other},
		{"ru", Cardinal, "100000000000000000023", Other},
	} {
		rules, err := New(tc.tag, Options{Type: tc.typ, MinimumFractionDigits: new(1)})
		if err != nil {
			t.Fatal(err)
		}
		if got := rules.Select(decimalValue(tc.in)); got != tc.want {
			t.Errorf("%s Select(%s) = %s, want %s", tc.tag, tc.in, got, tc.want)
		}
	}
}

// Icelandic counts fractional digits without trailing zeros, Macedonian includes them.
func TestPluralRulesFractionTrailingZeros(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		digits int
		input  string
		is, mk Category
	}{
		{1, "2.1", One, One},
		{2, "2.1", One, Other},
		{2, "-2.11", Other, Other},
		{22, "-2.1234567890123456789210", One, Other},
		{22, "-2.1234567890123456789110", Other, Other},
	} {
		for tag, want := range map[string]Category{"is": tc.is, "mk": tc.mk} {
			rules, err := New(tag, Options{MinimumFractionDigits: &tc.digits, MaximumFractionDigits: &tc.digits})
			if err != nil {
				t.Fatal(err)
			}
			if got := rules.Select(decimalValue(tc.input)); got != want {
				t.Errorf("%s Select(%s) at %d digits = %s, want %s", tag, tc.input, tc.digits, got, want)
			}
		}
	}
}

func TestPluralRulesDecimalInputUsesMathematicalValue(t *testing.T) {
	t.Parallel()

	rules, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		input string
		want  Category
	}{
		{input: "1", want: One},
		{input: "1.0", want: One},
		{input: "1.00", want: One},
		{input: "1.50", want: Other},
		{input: "-0.00", want: Other},
	}
	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			t.Parallel()
			got := rules.Select(decimalValue(tc.input))
			if got != tc.want {
				t.Errorf("Select(Parse(%q)) = %s, want %s", tc.input, got, tc.want)
			}
		})
	}
}

func TestPluralRulesRoundingPreservesArbitraryPrecisionDecimal(t *testing.T) {
	t.Parallel()

	rules, err := New("ru", Options{
		MaximumFractionDigits: new(0),
		RoundingMode:          TruncRoundingMode,
	})
	if err != nil {
		t.Fatal(err)
	}
	inputText := "1" + strings.Repeat("0", 98) + "1.5"
	input, err := pubdecimal.Parse(inputText)
	if err != nil {
		t.Fatal(err)
	}
	if got := rules.Select(input); got != One {
		t.Fatalf("Select(Parse(%q)) = %s, want %s", inputText, got, One)
	}
}

func TestPluralRulesNotationAffectsOperands(t *testing.T) {
	t.Parallel()

	standard, err := New("ca", Options{})
	if err != nil {
		t.Fatal(err)
	}
	got := standard.Select(decimalValue("12345678"))
	if got != Other {
		t.Fatalf("standard SelectDecimal(12345678) = %s, want %s", got, Other)
	}
	if got := standard.SelectInt(12345678); got != Other {
		t.Fatalf("standard SelectInt(12345678) = %s, want %s", got, Other)
	}

	for _, notation := range []Notation{ScientificNotation, EngineeringNotation} {
		for _, tc := range []struct {
			name, loc, text string
			value           float64
			min, max        int
			want            Category
		}{
			{"full magnitude", "en", "1000", 1000, 0, 3, Other},
			{"negative full magnitude", "en", "-1000", -1000, 0, 3, Other},
			{"french exponent", "fr", "12345678", 12345678, 0, 3, Many},
			{"catalan exponent", "ca", "12345678", 12345678, 0, 3, Many},
			{"carry", "ca", "999999.6", 999999.6, 0, 0, Many},
			{"visible zeros", "en", "1", 1, 2, 3, Other},
			{"source rounding", "ru", "1001", 1001, 0, 0, One},
			{"negative exponent", "en", "0.001", 0.001, 2, 3, Other},
			{"rounded exponent zero", "ca", "0.00049", 0.00049, 3, 3, Other},
			{"rounded negative exponent", "ca", "0.00050", 0.00050, 3, 3, Many},
			{"source rounded zero", "ar", "0.001", 0.001, 0, 0, Zero},
		} {
			t.Run(string(notation)+"/"+tc.name, func(t *testing.T) {
				t.Parallel()
				rules, err := New(tc.loc, Options{
					Notation:              notation,
					MinimumFractionDigits: new(tc.min),
					MaximumFractionDigits: new(tc.max),
				})
				if err != nil {
					t.Fatal(err)
				}
				values := []pubdecimal.Value{pubdecimal.Float(tc.value), decimalValue(tc.text)}
				if math.Trunc(tc.value) == tc.value {
					values = append(values, pubdecimal.Int(int64(tc.value)))
				}
				for i, value := range values {
					if got := rules.Select(value); got != tc.want {
						t.Errorf("Select(%s, bridge %d) = %s, want %s", tc.text, i, got, tc.want)
					}
				}
			})
		}
	}
}

func TestResolveDecimalUsesExplicitConstructorState(t *testing.T) {
	t.Parallel()

	d, err := decimal.ParseString("12345678")
	if err != nil {
		t.Fatal(err)
	}
	digitOptions := ecma402nf.DigitOptions{
		MinimumIntegerDigits:  1,
		MaximumFractionDigits: 3,
		RoundingIncrement:     1,
		RoundingMode:          "halfExpand",
		RoundingPriority:      "auto",
		TrailingZeroDisplay:   "auto",
	}
	tests := []struct {
		name          string
		notation      Notation
		wantFormatted string
		wantExponent  int
	}{
		{name: "standard", notation: StandardNotation, wantFormatted: "12345678"},
		{name: "scientific", notation: ScientificNotation, wantFormatted: "12345678", wantExponent: 7},
		{name: "engineering", notation: EngineeringNotation, wantFormatted: "12345678", wantExponent: 6},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var gotOps pluralop.OperandsRecord
			rules := PluralRules{
				resolved: ResolvedOptions{Notation: tc.notation},
				digitOptions: ecma402nf.ResolvedDigitOptions{
					DigitOptions: digitOptions,
					RoundingType: ecma402nf.RoundingTypeFractionDigits,
				},
				rule: func(ops pluralop.OperandsRecord) pluralop.Category {
					gotOps = ops
					return pluralop.Many
				},
			}
			var scratch [64]byte
			formattedBytes, _, category := rules.resolveDecimalAppend(scratch[:0], d)
			if string(formattedBytes) != tc.wantFormatted {
				t.Fatalf("resolveDecimalAppend formatted = %q, want %q", string(formattedBytes), tc.wantFormatted)
			}
			if category != Many {
				t.Fatalf("resolveDecimal category = %s, want %s", category, Many)
			}
			if gotOps.N.String() != "12345678" || gotOps.I.String() != "12345678" || gotOps.V != 0 {
				t.Fatalf("resolveDecimal operands = N:%s I:%s V:%d; want source 12345678 with no fractional digits", gotOps.N, gotOps.I, gotOps.V)
			}
			if gotOps.C != tc.wantExponent || gotOps.E != tc.wantExponent {
				t.Fatalf("resolveDecimal operands exponent = c:%d e:%d, want %d", gotOps.C, gotOps.E, tc.wantExponent)
			}
		})
	}
}

func TestPluralRulesUnsignedTypedBridges(t *testing.T) {
	t.Parallel()

	rules, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}

	if got := rules.Select(pubdecimal.Uint(1)); got != One {
		t.Fatalf("Select(Uint(1)) = %s, want %s", got, One)
	}
	if got := rules.Select(pubdecimal.Uint(2)); got != Other {
		t.Fatalf("Select(Uint(2)) = %s, want %s", got, Other)
	}
	ordinal, err := New("en", Options{Type: Ordinal})
	if err != nil {
		t.Fatal(err)
	}
	if got := ordinal.Select(pubdecimal.Uint(10000000000001)); got != One {
		t.Fatalf("ordinal Select(Uint(10000000000001)) = %s, want %s", got, One)
	}
}

func TestPluralRulesSelectNonFiniteReturnsOther(t *testing.T) {
	t.Parallel()

	rules, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		value float64
	}{
		{name: "NaN", value: math.NaN()},
		{name: "positive_infinity", value: math.Inf(1)},
		{name: "negative_infinity", value: math.Inf(-1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := rules.SelectFloat(tc.value)
			if got != Other {
				t.Fatalf("SelectFloat(%v) = %s, want %s", tc.value, got, Other)
			}
		})
	}
}

func TestPluralRulesDecimalAcceptsNonFinite(t *testing.T) {
	t.Parallel()

	rules, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"NaN", "Infinity", "-Infinity"} {
		t.Run(value, func(t *testing.T) {
			t.Parallel()

			input, err := pubdecimal.Parse(value)
			if err != nil {
				t.Fatalf("Parse(%q) error = %v", value, err)
			}
			got := rules.Select(input)
			if got != Other {
				t.Fatalf("Select(Parse(%q)) = %s, want %s", value, got, Other)
			}
		})
	}
}

func TestPluralRulesDecimalRejectsMalformed(t *testing.T) {
	t.Parallel()

	if _, err := pubdecimal.Parse("not-a-number"); !errors.Is(err, intl.ErrInvalidValue) || !errors.Is(err, decimal.ErrInvalidDecimal) {
		t.Fatalf("Parse(invalid) error = %v, want intl.ErrInvalidValue and ErrInvalidDecimal", err)
	} else {
		testcontract.AssertIntlError(t, err, intl.InvalidValue, "decimal", "value", "not-a-number", "")
		testcontract.AssertErrorExpected(t, err, "an Intl numeric string (decimal, binary, octal, hexadecimal, or Infinity), or NaN")
	}
}

func TestPluralRulesInvalidType(t *testing.T) {
	t.Parallel()

	_, err := New("en", Options{Type: Type("bad")})
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("New() error = %v, want intl.ErrInvalidOption", err)
	}
}

func TestPluralRulesConcurrentSelect(t *testing.T) {
	t.Parallel()

	rules, err := New("en", Options{Type: Ordinal})
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]Category{1: One, 2: Two, 3: Few, 4: Other, 21: One}

	var wg sync.WaitGroup
	for in, category := range want {
		wg.Go(func() {
			if got := rules.SelectInt(int64(in)); got != category {
				t.Errorf("SelectInt(%d) = %s, want %s", in, got, category)
			}
		})
	}
	wg.Wait()
}

func TestPluralLocaleWithExplicitScript(t *testing.T) {
	t.Parallel()
	rules, err := New("und-Arab-FR", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := rules.SelectInt(2); got != Two {
		t.Fatalf("SelectInt(2) = %s, want two", got)
	}
}
