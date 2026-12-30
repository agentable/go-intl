package numberformat

import (
	"fmt"
	"reflect"
	"testing"

	pubdecimal "github.com/agentable/go-intl/decimal"
	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
	cldrpattern "github.com/agentable/go-intl/internal/pattern"
)

func TestCompactPatternQuotedLiterals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		pattern string
		parts   []Part
	}{
		{"00\u00a0тис'.'", []Part{{Type: PartInteger, Value: "10"}, {Type: PartLiteral, Value: "\u00a0"}, {Type: PartCompact, Value: "тис."}}},
		{"00 o''clock", []Part{{Type: PartInteger, Value: "10"}, {Type: PartLiteral, Value: " "}, {Type: PartCompact, Value: "o'clock"}}},
		{"'0;'00K", []Part{{Type: PartCompact, Value: "0;"}, {Type: PartInteger, Value: "10"}, {Type: PartCompact, Value: "K"}}},
		{"00'a;0'", []Part{{Type: PartInteger, Value: "10"}, {Type: PartCompact, Value: "a;0"}}},
		{"00K;'-'00K", []Part{{Type: PartInteger, Value: "10"}, {Type: PartCompact, Value: "K"}}},
	} {
		t.Run(tc.pattern, func(t *testing.T) {
			t.Parallel()
			parsed, err := cldrpattern.ParseCompact(4, tc.pattern)
			if err != nil {
				t.Fatal(err)
			}
			pattern := compileCompactAffixPattern(parsed, Part{}, cldrnumber.NumberSymbols{})
			got := pattern.append([]Part{{Type: PartInteger, Value: "10"}})
			if !reflect.DeepEqual(got, tc.parts) {
				t.Errorf("parts = %#v, want %#v", got, tc.parts)
			}
			minus := Part{PartMinusSign, "−"}
			signed := pattern.append([]Part{minus, {PartInteger, "10"}})
			if want := append([]Part{minus}, tc.parts...); !reflect.DeepEqual(signed, want) {
				t.Errorf("negative parts = %#v, want %#v", signed, want)
			}
			if got := parsed.Exponent; got != 3 {
				t.Errorf("exponent = %d, want 3", got)
			}
		})
	}
}

func TestCompactCurrencySubpatterns(t *testing.T) {
	t.Parallel()
	symbols := cldrnumber.NumberSymbols{Minus: "−", Plus: "+"}
	currency := Part{Type: PartCurrency, Value: "€"}
	minus := Part{Type: PartMinusSign, Value: symbols.Minus}
	plus := Part{Type: PartPlusSign, Value: symbols.Plus}
	one := Part{Type: PartInteger, Value: "1"}
	k := Part{Type: PartCompact, Value: "K"}
	for _, tc := range []struct {
		raw  string
		sign Part
		want []Part
	}{
		{"¤0K", minus, []Part{minus, currency, one, k}},
		{"¤0K;¤'-;0'-0K", plus, []Part{currency, {Type: PartCompact, Value: "-;0"}, plus, one, k}},
		{"¤0K;¤0K-'-'", minus, []Part{currency, one, k, minus, {Type: PartCompact, Value: "-"}}},
		{"¤0K;(¤0K)", plus, []Part{plus, currency, one, k}},
	} {
		parsed, err := cldrpattern.ParseCompact(3, tc.raw)
		if err != nil {
			t.Fatal(err)
		}
		pattern := compileCompactAffixPattern(parsed, currency, symbols)
		if got := pattern.append([]Part{tc.sign, one}); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q parts = %#v, want %#v", tc.raw, got, tc.want)
		}
	}
}

func TestCompactExplicitOneRule(t *testing.T) {
	t.Parallel()
	type compactCase struct {
		name string
		opts Options
		val  pubdecimal.Value
		want string
	}
	padded := Options{Notation: CompactNotation, CompactDisplay: LongCompactDisplay, MinimumIntegerDigits: 2}
	cases := []compactCase{
		{"negative padded", padded, pubdecimal.Int(-1000), "-01 millier"},
		{"fractional padded", padded, pubdecimal.Int(1100), "01,1 millier"},
		{
			name: "fr long 1000",
			opts: Options{Notation: CompactNotation, CompactDisplay: LongCompactDisplay},
			val:  pubdecimal.Int(1000),
			want: "mille",
		},
		{
			name: "fr long 1000 with mfd=1",
			opts: Options{Notation: CompactNotation, CompactDisplay: LongCompactDisplay, MinimumFractionDigits: new(1)},
			val:  pubdecimal.Int(1000),
			want: "mille",
		},
		{
			name: "fr long -1000 keeps sign and digit",
			opts: Options{Notation: CompactNotation, CompactDisplay: LongCompactDisplay},
			val:  pubdecimal.Int(-1000),
			want: "-1 millier",
		},
		{
			name: "fr long 1400",
			opts: Options{Notation: CompactNotation, CompactDisplay: LongCompactDisplay},
			val:  pubdecimal.Int(1400),
			want: "1,4 millier",
		},
		{
			name: "fr long 2000",
			opts: Options{Notation: CompactNotation, CompactDisplay: LongCompactDisplay},
			val:  pubdecimal.Int(2000),
			want: "2 mille",
		},
	}
	check := func(tc compactCase) {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f, err := New("fr", tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			if got := f.Format(tc.val); got != tc.want {
				t.Errorf("Format = %q, want %q", got, tc.want)
			}
			if got := string(f.AppendFormat(nil, tc.val)); got != tc.want {
				t.Errorf("AppendFormat = %q, want %q", got, tc.want)
			}
			parts := f.FormatToParts(tc.val)
			if tc.want == "mille" && (len(parts) != 1 || parts[0].Type != PartCompact) {
				t.Errorf("want only a compact part, got %#v", parts)
			}
			if got := partsText(parts); got != tc.want {
				t.Errorf("FormatToParts text = %q, want %q (%#v)", got, tc.want, parts)
			}
		})
	}
	for _, tc := range cases {
		check(tc)
	}
	for _, width := range []int{2, 21} {
		opts := Options{Notation: CompactNotation, CompactDisplay: LongCompactDisplay, MinimumIntegerDigits: width}
		for _, n := range []float64{999.9, 1000, 1001} {
			check(compactCase{fmt.Sprintf("padded-%d/%g", width, n), opts, pubdecimal.Float(n), "mille"})
		}
	}
}

func TestCompactLargeMagnitudes(t *testing.T) {
	t.Parallel()
	one := Part{Type: PartInteger, Value: "1"}
	kei := Part{Type: PartCompact, Value: "京"}
	large, err := pubdecimal.Parse("1e20")
	if err != nil {
		t.Fatal(err)
	}
	const boundary = 10_000_000_000_000_000
	checkCompactOutput(t, "ja", Options{}, pubdecimal.Int(9_999_499_999_999_999),
		Part{Type: PartInteger, Value: "9999"}, Part{Type: PartCompact, Value: "兆"})
	checkCompactOutput(t, "ja", Options{}, pubdecimal.Int(boundary-1), one, kei)
	checkCompactOutput(t, "ja-JP", Options{CompactDisplay: LongCompactDisplay}, pubdecimal.Int(boundary), one, kei)
	checkCompactOutput(t, "ja", Options{Style: CurrencyStyle, Currency: "JPY"}, pubdecimal.Int(boundary),
		Part{Type: PartCurrency, Value: "￥"}, one, kei)
	checkCompactOutput(t, "ja", Options{MaximumFractionDigits: new(0)}, pubdecimal.Int(12_345_000_000_000_000), one, kei)

	ten := Part{Type: PartInteger, Value: "10"}
	group := Part{Type: PartGroup, Value: ","}
	zeros := Part{Type: PartInteger, Value: "000"}
	checkCompactOutput(t, "ja-JP", Options{}, large, ten, group, zeros, kei)
	checkCompactOutput(t, "en", Options{}, pubdecimal.Int(boundary), ten, group, zeros, Part{Type: PartCompact, Value: "T"})
}

func TestCompactRoundedZeroInflection(t *testing.T) {
	t.Parallel()
	v := pubdecimal.Int(1_000_000)
	zero := Part{Type: PartInteger, Value: "0"}
	space := Part{Type: PartLiteral, Value: " "}
	million := Part{Type: PartCompact, Value: "million"}
	checkCompactOutput(t, "fr", Options{
		CompactDisplay: LongCompactDisplay, MaximumFractionDigits: new(0), RoundingIncrement: 5,
		Style: UnitStyle, Unit: "day", UnitDisplay: LongUnitDisplay,
	}, v, zero, space, million, Part{Type: PartLiteral, Value: "\u00a0"}, Part{Type: PartUnit, Value: "jour"})
	checkCompactOutput(t, "fr", Options{
		CompactDisplay: LongCompactDisplay, MaximumFractionDigits: new(0), RoundingIncrement: 5,
		Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayName,
	}, v, zero, space, million, space, Part{Type: PartCurrency, Value: "dollar des États-Unis"})
}

func TestCompactSigns(t *testing.T) {
	t.Parallel()
	one := Part{PartInteger, "1"}
	minus := Part{PartMinusSign, "-"}
	plus := Part{PartPlusSign, "+"}
	thousand := Part{PartCompact, "elfu"}
	space := Part{PartLiteral, " "}
	nbsp := Part{PartLiteral, "\u00a0"}
	long := Options{CompactDisplay: LongCompactDisplay}
	checkCompactOutput(t, "sw", long, pubdecimal.Int(-999), minus, Part{PartInteger, "999"})
	for _, v := range []pubdecimal.Value{pubdecimal.Float(-999.9), pubdecimal.Int(-1000)} {
		checkCompactOutput(t, "sw", long, v, thousand, space, minus, one)
		checkCompactOutput(t, "sw", Options{}, v, thousand, nbsp, minus, one)
	}
	checkCompactOutput(t, "sw", long, pubdecimal.Int(-1000000), Part{PartCompact, "milioni"}, space, minus, one)
	checkCompactOutput(t, "sw", Options{SignDisplay: AlwaysSignDisplay}, pubdecimal.Int(1000), thousand, nbsp, plus, one)
	checkCompactOutput(t, "sw", Options{SignDisplay: NeverSignDisplay}, pubdecimal.Int(-1000), thousand, nbsp, one)
	checkCompactOutput(t, "sw-u-nu-arab", Options{}, pubdecimal.Int(-1000),
		thousand, nbsp, Part{PartLiteral, "\u061c"}, minus, Part{PartInteger, "١"})
	checkCompactOutput(t, "sw", Options{Style: PercentStyle}, pubdecimal.Int(-10),
		thousand, nbsp, minus, one, Part{PartPercentSign, "%"})
	checkCompactOutput(t, "sw", Options{Style: UnitStyle, Unit: "meter", UnitDisplay: LongUnitDisplay}, pubdecimal.Int(-1000),
		Part{PartUnit, "mita"}, space, thousand, nbsp, minus, one)
	checkCompactOutput(t, "sw", Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayName}, pubdecimal.Int(-1000),
		Part{PartCurrency, "dola za Marekani"}, space, thousand, nbsp, minus, one)
}

func TestCompactMultiwordScale(t *testing.T) {
	t.Parallel()
	opts := Options{CompactDisplay: LongCompactDisplay}
	one, space := Part{PartInteger, "1"}, Part{PartLiteral, " "}
	checkCompactOutput(t, "es", opts, pubdecimal.Int(1_000_000), one, space, Part{PartCompact, "millón"})
	checkCompactOutput(t, "es", opts, pubdecimal.Int(-1_000_000_000), Part{PartMinusSign, "-"}, one, space, Part{PartCompact, "mil"}, space, Part{PartCompact, "millones"})
}

func TestCompactPercentDirectionMarks(t *testing.T) {
	t.Parallel()
	opts := Options{Style: PercentStyle, Notation: CompactNotation, CompactDisplay: LongCompactDisplay, SignDisplay: AlwaysSignDisplay}
	checkCompactOutput(t, "he", opts, pubdecimal.Int(-10), Part{PartLiteral, "\u200e"}, Part{PartMinusSign, "-"},
		Part{PartLiteral, "\u200f"}, Part{PartInteger, "1"}, Part{PartLiteral, " "}, Part{PartCompact, "אלף"}, Part{PartPercentSign, "%"})
	checkCompactOutput(t, "he", Options{Style: PercentStyle, CompactDisplay: LongCompactDisplay, SignDisplay: NeverSignDisplay}, pubdecimal.Int(-10),
		Part{PartLiteral, "\u200f"}, Part{PartInteger, "1"}, Part{PartLiteral, " "}, Part{PartCompact, "אלף"}, Part{PartPercentSign, "%"})
	for _, tag := range []string{"he", "he-u-nu-arab", "he-u-nu-arabext"} {
		f, err := New(tag, opts)
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range []int64{-10, 10} {
			v := pubdecimal.Int(n)
			text := f.Format(v)
			if got := partsText(f.FormatToParts(v)); got != text {
				t.Errorf("%s parts for %d = %q, want %q", tag, n, got, text)
			}
			if got := mustFormatRange(t, f, v, v); got != "~"+text {
				t.Errorf("%s range for %d = %q, want %q", tag, n, got, "~"+text)
			}
		}
	}
}

func TestCompactCurrencySigns(t *testing.T) {
	t.Parallel()
	minus := Part{Type: PartMinusSign, Value: "-"}
	plus := Part{Type: PartPlusSign, Value: "+"}
	space := Part{Type: PartLiteral, Value: "\u00a0"}
	thousand := Part{Type: PartCompact, Value: "elfu"}
	one := Part{Type: PartInteger, Value: "1"}
	for code, symbol := range map[string]string{"USD": "US$", "EUR": "€"} {
		currency := Part{Type: PartCurrency, Value: symbol}
		opts := Options{Style: CurrencyStyle, Currency: code}
		checkCompactOutput(t, "sw", opts, pubdecimal.Int(-999), minus, currency, space, Part{Type: PartInteger, Value: "999"})
		for _, v := range []pubdecimal.Value{pubdecimal.Float(-999.9), pubdecimal.Int(-1000)} {
			checkCompactOutput(t, "sw", opts, v, currency, space, thousand, space, minus, one)
		}
		opts.SignDisplay = AlwaysSignDisplay
		checkCompactOutput(t, "sw", opts, pubdecimal.Int(1000), currency, space, thousand, space, plus, one)
		opts.SignDisplay = NeverSignDisplay
		checkCompactOutput(t, "sw", opts, pubdecimal.Int(-1000), currency, space, thousand, space, one)
	}
}

func TestCompactCurrencySpacing(t *testing.T) {
	t.Parallel()
	opts := Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayCode}
	usd := Part{PartCurrency, "USD"}
	space := Part{PartLiteral, "\u00a0"}
	minus := Part{PartMinusSign, "-"}
	one := Part{PartInteger, "1"}
	k := Part{PartCompact, "K"}
	checkCompactOutput(t, "en", opts, pubdecimal.Int(1234567), usd, space, one,
		Part{PartDecimal, "."}, Part{PartFraction, "2"}, Part{PartCompact, "M"})
	v := pubdecimal.Int(-1000)
	checkCompactOutput(t, "fr", opts, v, minus, one, space, Part{PartCompact, "k"}, space, usd)
	checkCompactOutput(t, "he", opts, v, Part{PartLiteral, "\u200e"}, minus,
		Part{PartLiteral, "\u200f"}, one, k, Part{PartLiteral, "\u200f\u00a0\u200f"}, usd)
	checkCompactOutput(t, "en-u-nu-hanidec", opts, v, minus, usd, Part{PartInteger, "一"}, k)
	checkCompactOutput(t, "en-u-nu-arab", opts, v, Part{PartLiteral, "\u061c"}, minus, usd, space, Part{PartInteger, "١"}, k)
	checkCompactOutput(t, "bn", opts, v, minus, Part{PartInteger, "১"}, space, Part{PartCompact, "হা"}, usd)
}

func checkCompactOutput(t *testing.T, tag string, opts Options, v pubdecimal.Value, want ...Part) {
	t.Helper()
	opts.Notation = CompactNotation
	f, err := New(tag, opts)
	if err != nil {
		t.Fatal(err)
	}
	text := partsText(want)
	if got := f.Format(v); got != text {
		t.Errorf("%s Format(%v) = %q, want %q", tag, v, got, text)
	}
	if got := string(f.AppendFormat([]byte("n="), v)); got != "n="+text {
		t.Errorf("%s AppendFormat(%v) = %q, want %q", tag, v, got, "n="+text)
	}
	if got := f.FormatToParts(v); !reflect.DeepEqual(got, want) {
		t.Errorf("%s FormatToParts(%v) = %#v, want %#v", tag, v, got, want)
	}
}

func TestCompactCarryWithinScale(t *testing.T) {
	t.Parallel()
	// Both rows divide by 1000, but the ten-thousand row uses lowercase k.
	space := Part{PartLiteral, "\u00a0"}
	checkCompactOutput(t, "es-419", Options{}, pubdecimal.Int(9949), Part{PartInteger, "9"}, Part{PartDecimal, "."}, Part{PartFraction, "9"}, space, Part{PartCompact, "K"})
	checkCompactOutput(t, "es-419", Options{}, pubdecimal.Int(9950), Part{PartInteger, "10"}, space, Part{PartCompact, "k"})
	checkCompactOutput(t, "es-419", Options{RoundingMode: FloorRoundingMode}, pubdecimal.Int(-9950), Part{PartMinusSign, "-"}, Part{PartInteger, "10"}, space, Part{PartCompact, "k"})
}
