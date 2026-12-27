package numberformat

import (
	"math"
	"reflect"
	"strings"
	"testing"

	intl "github.com/agentable/go-intl"
	pubdecimal "github.com/agentable/go-intl/decimal"
)

func TestBidiSignPartitions(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ tag, mark, minus, digits, nan string }{{"ar-EG", "\u061c", "-", "١٢٣", "ليس\u00a0رقمًا"}, {"fa", "\u200e", "−", "۱۲۳", "ناعدد"}} {
		t.Run(tc.tag, func(t *testing.T) {
			t.Parallel()
			for _, v := range []struct {
				x        float64
				typ      PartType
				value    string
				negative bool
			}{{-123, PartInteger, tc.digits, true}, {123, PartInteger, tc.digits, false}, {math.Copysign(0, -1), PartInteger, map[string]string{"ar-EG": "٠", "fa": "۰"}[tc.tag], true}, {0, PartInteger, map[string]string{"ar-EG": "٠", "fa": "۰"}[tc.tag], false}, {math.NaN(), PartNaN, tc.nan, false}, {math.Inf(1), PartInfinity, "∞", false}, {math.Inf(-1), PartInfinity, "∞", true}} {
				f, err := New(tc.tag, Options{SignDisplay: AlwaysSignDisplay})
				if err != nil {
					t.Fatal(err)
				}
				sign := Part{Type: PartPlusSign, Value: "+"}
				if v.negative {
					sign = Part{Type: PartMinusSign, Value: tc.minus}
				}
				want := []Part{{Type: PartLiteral, Value: tc.mark}, sign, {Type: v.typ, Value: v.value}}
				got := f.FormatToParts(pubdecimal.Float(v.x))
				if !reflect.DeepEqual(got, want) {
					t.Errorf("parts(%v) = %#v, want %#v", v.x, got, want)
				}
				if f.FormatFloat(v.x) != partsText(want) {
					t.Errorf("text(%v) = %q, want %q", v.x, f.FormatFloat(v.x), partsText(want))
				}
			}
			for _, notation := range []Notation{ScientificNotation, EngineeringNotation} {
				f, err := New(tc.tag, Options{Notation: notation})
				if err != nil {
					t.Fatal(err)
				}
				for _, x := range []float64{-0.0123, 1, 12345} {
					got := f.FormatToParts(pubdecimal.Float(x))
					if partsText(got) != f.FormatFloat(x) {
						t.Fatal("text differs from parts")
					}
					found := false
					for i, p := range got {
						if p.Type == PartExponentMinusSign {
							found = true
							if p.Value != tc.minus || i == 0 || got[i-1] != (Part{Type: PartLiteral, Value: tc.mark}) {
								t.Errorf("exponent boundary = %#v", got)
							}
						}
					}
					if found != (x == -0.0123) {
						t.Errorf("exponent sign = %#v", got)
					}
				}
			}
			for _, opts := range []Options{{Style: UnitStyle, Unit: "meter"}, {Style: CurrencyStyle, Currency: "USD"}, {Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayCode}, {Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayName}, {Style: PercentStyle}} {
				f, err := New(tc.tag, opts)
				if err != nil {
					t.Fatal(err)
				}
				got := f.FormatToParts(pubdecimal.Int(-123))
				if partsText(got) != f.FormatInt(-123) {
					t.Fatal("style text differs from parts")
				}
				signs := 0
				for _, p := range got {
					if p.Type == PartMinusSign {
						signs++
						if p.Value != tc.minus {
							t.Errorf("style sign = %#v", got)
						}
					}
				}
				if signs != 1 || strings.Count(partsText(got), tc.mark) > 2 {
					t.Errorf("duplicate sign/literal = %#v", got)
				}
			}
			f, err := New(tc.tag, Options{})
			if err != nil {
				t.Fatal(err)
			}
			got, err := f.FormatRangeToParts(pubdecimal.Int(-123), pubdecimal.Int(-456))
			if err != nil {
				t.Fatal(err)
			}
			wantRange := []RangePart{
				{Type: PartLiteral, Value: tc.mark, Source: intl.StartRange},
				{Type: PartMinusSign, Value: tc.minus, Source: intl.StartRange},
				{Type: PartInteger, Value: tc.digits, Source: intl.StartRange},
				{Type: PartLiteral, Value: " – ", Source: intl.Shared},
				{Type: PartLiteral, Value: tc.mark, Source: intl.EndRange},
				{Type: PartMinusSign, Value: tc.minus, Source: intl.EndRange},
				{Type: PartInteger, Value: map[string]string{"ar-EG": "٤٥٦", "fa": "۴۵۶"}[tc.tag], Source: intl.EndRange},
			}
			if !reflect.DeepEqual(got, wantRange) {
				t.Errorf("range = %#v, want %#v", got, wantRange)
			}
			text, err := f.FormatRange(pubdecimal.Int(-123), pubdecimal.Int(-456))
			if err != nil {
				t.Fatal(err)
			}
			joined := ""
			shared := false
			for _, p := range got {
				joined += p.Value
				shared = shared || p.Source == intl.Shared
			}
			if joined != text || !shared {
				t.Errorf("range join/source = %#v", got)
			}
		})
	}
}

func TestBidiMixedSignRanges(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ tag, mark, minus, first, second string }{
		{"ar-EG", "\u061c", "-", "١٢٣", "٤٥٦"},
		{"fa", "\u200e", "−", "۱۲۳", "۴۵۶"},
	} {
		for _, signDisplay := range []SignDisplay{AutoSignDisplay, AlwaysSignDisplay} {
			for _, negativeStart := range []bool{true, false} {
				t.Run(tc.tag+"/"+string(signDisplay)+"/"+map[bool]string{true: "negative start", false: "negative end"}[negativeStart], func(t *testing.T) {
					t.Parallel()
					f, err := New(tc.tag, Options{SignDisplay: signDisplay})
					if err != nil {
						t.Fatal(err)
					}
					start, end := int64(123), int64(-456)
					startSign, endSign := "+", tc.minus
					if negativeStart {
						start, end = -123, 456
						startSign, endSign = tc.minus, "+"
					}
					want := []RangePart{}
					separator := "–"
					if negativeStart || signDisplay == AlwaysSignDisplay {
						separator = " – "
						typ := PartPlusSign
						if negativeStart {
							typ = PartMinusSign
						}
						want = append(want, RangePart{Type: PartLiteral, Value: tc.mark, Source: intl.StartRange}, RangePart{Type: typ, Value: startSign, Source: intl.StartRange})
					}
					want = append(want,
						RangePart{Type: PartInteger, Value: tc.first, Source: intl.StartRange},
						RangePart{Type: PartLiteral, Value: separator, Source: intl.Shared},
					)
					if !negativeStart || signDisplay == AlwaysSignDisplay {
						typ := PartPlusSign
						if !negativeStart {
							typ = PartMinusSign
						}
						want = append(want, RangePart{Type: PartLiteral, Value: tc.mark, Source: intl.EndRange}, RangePart{Type: typ, Value: endSign, Source: intl.EndRange})
					}
					want = append(want, RangePart{Type: PartInteger, Value: tc.second, Source: intl.EndRange})
					parts, err := f.FormatRangeToParts(pubdecimal.Int(start), pubdecimal.Int(end))
					if err != nil || !reflect.DeepEqual(parts, want) {
						t.Errorf("range parts = %#v, %v; want %#v", parts, err, want)
					}
					text, err := f.FormatRange(pubdecimal.Int(start), pubdecimal.Int(end))
					if err != nil || text != rangePartsText(want) {
						t.Errorf("range text = %q, %v; want %q", text, err, rangePartsText(want))
					}
				})
			}
		}
	}
}

func TestCurrencyAffixSignPartitions(t *testing.T) {
	t.Parallel()
	t.Run("nl-NL negative currency emits minusSign part", func(t *testing.T) {
		t.Parallel()
		f, err := New("nl-NL", Options{
			Style:    CurrencyStyle,
			Currency: "EUR",
		})
		if err != nil {
			t.Fatal(err)
		}
		got := f.FormatToParts(pubdecimal.Int(-5))
		want := []Part{
			{Type: PartCurrency, Value: "€"},
			{Type: PartLiteral, Value: "\u00a0"},
			{Type: PartMinusSign, Value: "-"},
			{Type: PartInteger, Value: "5"},
			{Type: PartDecimal, Value: ","},
			{Type: PartFraction, Value: "00"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("parts(-5) = %#v, want %#v", got, want)
		}
		if text := f.FormatInt(-5); text != partsText(want) {
			t.Errorf("format(-5) = %q, want %q", text, partsText(want))
		}
	})

	t.Run("nl-NL signDisplay always places plus after currency", func(t *testing.T) {
		t.Parallel()
		f, err := New("nl-NL", Options{
			Style:       CurrencyStyle,
			Currency:    "EUR",
			SignDisplay: AlwaysSignDisplay,
		})
		if err != nil {
			t.Fatal(err)
		}
		wantPos := "€\u00a0+5,00"
		if got := f.FormatInt(5); got != wantPos {
			t.Errorf("format(+5) = %q, want %q", got, wantPos)
		}
		if got := partsText(f.FormatToParts(pubdecimal.Int(5))); got != wantPos {
			t.Errorf("parts(+5) text = %q, want %q", got, wantPos)
		}
		wantZero := "€\u00a0+0,00"
		if got := f.FormatInt(0); got != wantZero {
			t.Errorf("format(0) = %q, want %q", got, wantZero)
		}
	})

	for _, tag := range []string{"he", "ar"} {
		t.Run(tag+" negative EUR emits minusSign part", func(t *testing.T) {
			t.Parallel()
			f, err := New(tag, Options{
				Style:    CurrencyStyle,
				Currency: "EUR",
			})
			if err != nil {
				t.Fatal(err)
			}
			got := f.FormatToParts(pubdecimal.Int(-5))
			if text := f.FormatInt(-5); text != partsText(got) {
				t.Errorf("format(-5) = %q, partsText = %q", text, partsText(got))
			}
			foundMinus := false
			for _, p := range got {
				if p.Type == PartMinusSign {
					foundMinus = true
					if strings.ContainsAny(p.Value, "\u200e\u200f\u061c") {
						t.Errorf("minusSign contains bidi mark: %#v", p)
					}
				}
			}
			if !foundMinus {
				t.Errorf("missing PartMinusSign in %#v", got)
			}
		})
	}
}

func TestCurrencyDirectionMarksAreLiteral(t *testing.T) {
	t.Parallel()
	for _, notation := range []Notation{StandardNotation, CompactNotation} {
		f, err := New("ar-EG", Options{Style: CurrencyStyle, Currency: "EGP", Notation: notation})
		if err != nil {
			t.Fatal(err)
		}
		check := func(typ PartType, value string) {
			if typ == PartCurrency && value != "ج.م." || typ == PartCompact && strings.ContainsRune(value, '\u200f') {
				t.Errorf("%s: unexpected %s %q", notation, typ, value)
			}
		}
		for _, v := range []int64{12, -12, 12345, -12345} {
			parts := f.FormatToParts(pubdecimal.Int(v))
			if got, want := partsText(parts), f.FormatInt(v); got != want || !strings.Contains(got, "ج.م.\u200f") {
				t.Errorf("%s: got %q, want %q with currency mark", notation, got, want)
			}
			for _, part := range parts {
				check(part.Type, part.Value)
			}
		}
		start, end := pubdecimal.Int(12), pubdecimal.Int(13)
		parts := mustFormatRangeToParts(t, f, start, end)
		if got, want := rangePartsText(parts), mustFormatRange(t, f, start, end); got != want {
			t.Errorf("range parts = %q, want %q", got, want)
		}
		for _, part := range parts {
			check(part.Type, part.Value)
		}
	}
}
