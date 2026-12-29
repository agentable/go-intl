package numberformat

import (
	"reflect"
	"testing"

	pubdecimal "github.com/agentable/go-intl/decimal"
)

func TestCurrencyNamePatterns(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		locale   string
		currency string
		opts     Options
		value    pubdecimal.Value
		want     string
		parts    []Part
	}{
		{
			name: "tr signed lira name", locale: "tr", currency: "TRY", value: pubdecimal.Int(-1),
			want:  "-1,00 Türk lirası",
			parts: []Part{{PartMinusSign, "-"}, {PartInteger, "1"}, {PartDecimal, ","}, {PartFraction, "00"}, {PartLiteral, " "}, {PartCurrency, "Türk lirası"}},
		},
		{
			name: "my name before Myanmar digits", locale: "my", value: pubdecimal.Int(1),
			want:  "အမေရိကန် ဒေါ်လာ ၁.၀၀",
			parts: []Part{{PartCurrency, "အမေရိကန် ဒေါ်လာ"}, {PartLiteral, " "}, {PartInteger, "၁"}, {PartDecimal, "."}, {PartFraction, "၀၀"}},
		},
		{
			name: "sw positive name before number", locale: "sw", value: pubdecimal.Int(123),
			want:  "dola za Marekani 123.00",
			parts: []Part{{Type: PartCurrency, Value: "dola za Marekani"}, {Type: PartLiteral, Value: " "}, {Type: PartInteger, Value: "123"}, {Type: PartDecimal, Value: "."}, {Type: PartFraction, Value: "00"}},
		},
		{
			name: "sw negative name before signed number", locale: "sw", value: pubdecimal.Int(-123),
			want:  "dola za Marekani -123.00",
			parts: []Part{{Type: PartCurrency, Value: "dola za Marekani"}, {Type: PartLiteral, Value: " "}, {Type: PartMinusSign, Value: "-"}, {Type: PartInteger, Value: "123"}, {Type: PartDecimal, Value: "."}, {Type: PartFraction, Value: "00"}},
		},
		{
			name: "sw singular name and number-first pattern", locale: "sw", value: pubdecimal.Int(1),
			opts:  Options{MinimumFractionDigits: new(0), MaximumFractionDigits: new(0)},
			want:  "1 dola ya Marekani",
			parts: []Part{{Type: PartInteger, Value: "1"}, {Type: PartLiteral, Value: " "}, {Type: PartCurrency, Value: "dola ya Marekani"}},
		},
		{
			name: "sw plural name and currency-first pattern", locale: "sw", value: pubdecimal.Int(2),
			opts:  Options{MinimumFractionDigits: new(0), MaximumFractionDigits: new(0)},
			want:  "dola za Marekani 2",
			parts: []Part{{Type: PartCurrency, Value: "dola za Marekani"}, {Type: PartLiteral, Value: " "}, {Type: PartInteger, Value: "2"}},
		},
		{
			name: "en singular", locale: "en", value: pubdecimal.Int(1),
			opts:  Options{MinimumFractionDigits: new(0), MaximumFractionDigits: new(0)},
			want:  "1 US dollar",
			parts: []Part{{Type: PartInteger, Value: "1"}, {Type: PartLiteral, Value: " "}, {Type: PartCurrency, Value: "US dollar"}},
		},
		{
			name: "en plural", locale: "en", value: pubdecimal.Int(2),
			opts:  Options{MinimumFractionDigits: new(0), MaximumFractionDigits: new(0)},
			want:  "2 US dollars",
			parts: []Part{{Type: PartInteger, Value: "2"}, {Type: PartLiteral, Value: " "}, {Type: PartCurrency, Value: "US dollars"}},
		},
		{
			name: "ar preserves bidi literal and sign", locale: "ar", value: pubdecimal.Int(-123),
			want:  "\u200e-123.00 دولار أمريكي",
			parts: []Part{{Type: PartLiteral, Value: "\u200e"}, {Type: PartMinusSign, Value: "-"}, {Type: PartInteger, Value: "123"}, {Type: PartDecimal, Value: "."}, {Type: PartFraction, Value: "00"}, {Type: PartLiteral, Value: " "}, {Type: PartCurrency, Value: "دولار أمريكي"}},
		},
		{
			name: "ar trailing direction mark after name", locale: "ar", currency: "USN", value: pubdecimal.Int(-3),
			want: "\u200e-3.00 دولار أمريكي (اليوم التالي)\u200f",
			parts: []Part{
				{Type: PartLiteral, Value: "\u200e"}, {Type: PartMinusSign, Value: "-"},
				{Type: PartInteger, Value: "3"}, {Type: PartDecimal, Value: "."}, {Type: PartFraction, Value: "00"},
				{Type: PartLiteral, Value: " "}, {Type: PartCurrency, Value: "دولار أمريكي (اليوم التالي)"},
				{Type: PartLiteral, Value: "\u200f"},
			},
		},
		{
			name: "accounting keeps numeric minus", locale: "en", value: pubdecimal.Int(-123),
			opts:  Options{CurrencySign: AccountingCurrencySign},
			want:  "-123.00 US dollars",
			parts: []Part{{Type: PartMinusSign, Value: "-"}, {Type: PartInteger, Value: "123"}, {Type: PartDecimal, Value: "."}, {Type: PartFraction, Value: "00"}, {Type: PartLiteral, Value: " "}, {Type: PartCurrency, Value: "US dollars"}},
		},
		{
			name: "missing numbering-system row uses locale default placement", locale: "en", value: pubdecimal.Int(12),
			opts:  Options{NumberingSystem: "mathbold"},
			want:  "𝟏𝟐.𝟎𝟎 US dollars",
			parts: []Part{{Type: PartInteger, Value: "𝟏𝟐"}, {Type: PartDecimal, Value: "."}, {Type: PartFraction, Value: "𝟎𝟎"}, {Type: PartLiteral, Value: " "}, {Type: PartCurrency, Value: "US dollars"}},
		},
		{
			name: "unknown code is not replaced with an unrelated name", locale: "en", currency: "ZZZ", value: pubdecimal.Int(12),
			want:  "12.00 ZZZ",
			parts: []Part{{Type: PartInteger, Value: "12"}, {Type: PartDecimal, Value: "."}, {Type: PartFraction, Value: "00"}, {Type: PartLiteral, Value: " "}, {Type: PartCurrency, Value: "ZZZ"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			opts := tc.opts
			opts.Style = CurrencyStyle
			currency := tc.currency
			if currency == "" {
				currency = "USD"
			}
			opts.Currency = currency
			opts.CurrencyDisplay = CurrencyDisplayName
			f, err := New(tc.locale, opts)
			if err != nil {
				t.Fatal(err)
			}
			if got := f.Format(tc.value); got != tc.want {
				t.Errorf("Format() = %q, want %q", got, tc.want)
			}
			gotParts := f.FormatToParts(tc.value)
			if !reflect.DeepEqual(gotParts, tc.parts) {
				t.Errorf("FormatToParts() = %#v, want %#v", gotParts, tc.parts)
			}
			if got := joinNumberParts(gotParts); got != tc.want {
				t.Errorf("parts join = %q, want %q", got, tc.want)
			}
		})
	}
}
