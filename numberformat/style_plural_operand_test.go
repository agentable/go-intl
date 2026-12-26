package numberformat

import (
	"reflect"
	"testing"

	pubdecimal "github.com/agentable/go-intl/decimal"
)

func TestStylePluralOperandMatchesNative(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		locale string
		opts   Options
		want   string
		parts  []Part
	}{
		{
			name: "standard currency preserves visible fraction", locale: "en",
			opts:  Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayName, MinimumFractionDigits: new(2), MaximumFractionDigits: new(2)},
			want:  "1.00 US dollars",
			parts: []Part{{Type: PartInteger, Value: "1"}, {Type: PartDecimal, Value: "."}, {Type: PartFraction, Value: "00"}, {Type: PartLiteral, Value: " "}, {Type: PartCurrency, Value: "US dollars"}},
		},
		{
			name: "standard unit preserves visible fraction", locale: "en",
			opts:  Options{Style: UnitStyle, Unit: "meter", UnitDisplay: LongUnitDisplay, MinimumFractionDigits: new(2), MaximumFractionDigits: new(2)},
			want:  "1.00 meters",
			parts: []Part{{Type: PartInteger, Value: "1"}, {Type: PartDecimal, Value: "."}, {Type: PartFraction, Value: "00"}, {Type: PartLiteral, Value: " "}, {Type: PartUnit, Value: "meters"}},
		},
		{
			name: "scientific currency uses exponent", locale: "en",
			opts:  Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayName, Notation: ScientificNotation},
			want:  "1E3 US dollars",
			parts: []Part{{Type: PartInteger, Value: "1"}, {Type: PartExponentSeparator, Value: "E"}, {Type: PartExponentInteger, Value: "3"}, {Type: PartLiteral, Value: " "}, {Type: PartCurrency, Value: "US dollars"}},
		},
		{
			name: "engineering currency uses exponent", locale: "en",
			opts:  Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayName, Notation: EngineeringNotation},
			want:  "1E3 US dollars",
			parts: []Part{{Type: PartInteger, Value: "1"}, {Type: PartExponentSeparator, Value: "E"}, {Type: PartExponentInteger, Value: "3"}, {Type: PartLiteral, Value: " "}, {Type: PartCurrency, Value: "US dollars"}},
		},
		{
			name: "compact currency uses exponent", locale: "en",
			opts:  Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayName, Notation: CompactNotation},
			want:  "1K US dollars",
			parts: []Part{{Type: PartInteger, Value: "1"}, {Type: PartCompact, Value: "K"}, {Type: PartLiteral, Value: " "}, {Type: PartCurrency, Value: "US dollars"}},
		},
		{
			name: "scientific unit uses exponent", locale: "en",
			opts:  Options{Style: UnitStyle, Unit: "meter", UnitDisplay: LongUnitDisplay, Notation: ScientificNotation},
			want:  "1E3 meters",
			parts: []Part{{Type: PartInteger, Value: "1"}, {Type: PartExponentSeparator, Value: "E"}, {Type: PartExponentInteger, Value: "3"}, {Type: PartLiteral, Value: " "}, {Type: PartUnit, Value: "meters"}},
		},
		{
			name: "engineering unit uses exponent", locale: "en",
			opts:  Options{Style: UnitStyle, Unit: "meter", UnitDisplay: LongUnitDisplay, Notation: EngineeringNotation},
			want:  "1E3 meters",
			parts: []Part{{Type: PartInteger, Value: "1"}, {Type: PartExponentSeparator, Value: "E"}, {Type: PartExponentInteger, Value: "3"}, {Type: PartLiteral, Value: " "}, {Type: PartUnit, Value: "meters"}},
		},
		{
			name: "compact unit uses exponent", locale: "en",
			opts:  Options{Style: UnitStyle, Unit: "meter", UnitDisplay: LongUnitDisplay, Notation: CompactNotation},
			want:  "1K meters",
			parts: []Part{{Type: PartInteger, Value: "1"}, {Type: PartCompact, Value: "K"}, {Type: PartLiteral, Value: " "}, {Type: PartUnit, Value: "meters"}},
		},
		{
			name: "sw scientific exponent selects plural placement", locale: "sw",
			opts:  Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayName, Notation: ScientificNotation},
			want:  "dola za Marekani 1E3",
			parts: []Part{{Type: PartCurrency, Value: "dola za Marekani"}, {Type: PartLiteral, Value: " "}, {Type: PartInteger, Value: "1"}, {Type: PartExponentSeparator, Value: "E"}, {Type: PartExponentInteger, Value: "3"}},
		},
		{
			name: "sw compact exponent selects plural placement", locale: "sw",
			opts:  Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayName, Notation: CompactNotation},
			want:  "dola za Marekani elfu\u00a01",
			parts: []Part{{Type: PartCurrency, Value: "dola za Marekani"}, {Type: PartLiteral, Value: " "}, {Type: PartCompact, Value: "elfu"}, {Type: PartLiteral, Value: "\u00a0"}, {Type: PartInteger, Value: "1"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := New(tc.locale, tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			value := pubdecimal.Int(1000)
			if tc.opts.Notation == "" {
				value = pubdecimal.Int(1)
			}
			if got := format.Format(value); got != tc.want {
				t.Errorf("Format() = %q, want %q", got, tc.want)
			}
			if got := format.FormatToParts(value); !reflect.DeepEqual(got, tc.parts) {
				t.Errorf("FormatToParts() = %#v, want %#v", got, tc.parts)
			}
		})
	}
}

func TestArabicDayPluralAfterRounding(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		in       float64
		min, max *int
		text     string
		unit     string
	}{
		{3.5, nil, nil, "3.5 يوم", "يوم"},
		{3, new(1), nil, "3.0 أيام", "أيام"},
		{3.5, nil, new(0), "4 أيام", "أيام"},
	} {
		f, err := New("ar", Options{
			Style: UnitStyle, Unit: "day", UnitDisplay: LongUnitDisplay,
			MinimumFractionDigits: tc.min, MaximumFractionDigits: tc.max,
		})
		if err != nil {
			t.Fatal(err)
		}
		if got := f.FormatFloat(tc.in); got != tc.text {
			t.Errorf("FormatFloat(%g) = %q, want %q", tc.in, got, tc.text)
		}
		parts := f.FormatToParts(pubdecimal.Float(tc.in))
		if len(parts) == 0 || parts[len(parts)-1] != (Part{Type: PartUnit, Value: tc.unit}) {
			t.Errorf("FormatToParts(%g) = %v, want unit %q", tc.in, parts, tc.unit)
		}
	}
}

func TestStylePluralOperandNegativeExponentMatchesNative(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{
		Style:       UnitStyle,
		Unit:        "meter",
		UnitDisplay: LongUnitDisplay,
		Notation:    ScientificNotation,
	})
	if err != nil {
		t.Fatal(err)
	}
	value := pubdecimal.Float(0.001)
	want := "1E-3 meters"
	if got := format.Format(value); got != want {
		t.Errorf("Format() = %q, want %q", got, want)
	}
	wantParts := []Part{
		{Type: PartInteger, Value: "1"},
		{Type: PartExponentSeparator, Value: "E"},
		{Type: PartExponentMinusSign, Value: "-"},
		{Type: PartExponentInteger, Value: "3"},
		{Type: PartLiteral, Value: " "},
		{Type: PartUnit, Value: "meters"},
	}
	if got := format.FormatToParts(value); !reflect.DeepEqual(got, wantParts) {
		t.Errorf("FormatToParts() = %#v, want %#v", got, wantParts)
	}
}

func TestArabicDaySignsWithoutDigits(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		value   pubdecimal.Value
		display SignDisplay
		sign    Part
		unit    string
	}{
		{pubdecimal.Int(-1), "", Part{PartMinusSign, "-"}, "يوم"},
		{pubdecimal.Int(1), "", Part{}, "يوم"},
		{pubdecimal.Int(-2), "", Part{PartMinusSign, "-"}, "يومان"},
		{pubdecimal.Int(2), "", Part{}, "يومان"},
		{pubdecimal.Float(-1.2), "", Part{PartMinusSign, "-"}, "يوم"},
		{pubdecimal.Int(1), AlwaysSignDisplay, Part{PartPlusSign, "+"}, "يوم"},
		{pubdecimal.Int(-2), AlwaysSignDisplay, Part{PartMinusSign, "-"}, "يومان"},
		{pubdecimal.Int(-1), NeverSignDisplay, Part{}, "يوم"},
		{pubdecimal.Int(2), NeverSignDisplay, Part{}, "يومان"},
	} {
		f, err := New("ar", Options{
			Style: UnitStyle, Unit: "day", UnitDisplay: LongUnitDisplay,
			SignDisplay: tc.display, MaximumFractionDigits: new(0),
		})
		if err != nil {
			t.Fatal(err)
		}
		want := make([]Part, 0, 3)
		if tc.sign.Type != "" {
			want = append(want, Part{PartLiteral, "\u200e"}, tc.sign)
		}
		want = append(want, Part{PartUnit, tc.unit})
		if got := f.FormatToParts(tc.value); !reflect.DeepEqual(got, want) {
			t.Errorf("parts(%v, %q) = %#v, want %#v", tc.value, tc.display, got, want)
		}
		text := partsText(want)
		if got := f.Format(tc.value); got != text {
			t.Errorf("Format(%v, %q) = %q, want %q", tc.value, tc.display, got, text)
		}
		if got := f.AppendFormat([]byte("prefix"), tc.value); string(got) != "prefix"+text {
			t.Errorf("AppendFormat(%v, %q) = %q", tc.value, tc.display, got)
		}
	}
}
