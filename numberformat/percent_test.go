package numberformat

import (
	"math"
	"reflect"
	"testing"

	intl "github.com/agentable/go-intl"
	pubdecimal "github.com/agentable/go-intl/decimal"
)

func TestPercentPatterns(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		locale string
		value  float64
		text   string
		parts  []Part
	}{
		{"fr", .12, "12\u00a0%", []Part{{PartInteger, "12"}, {PartLiteral, "\u00a0"}, {PartPercentSign, "%"}}},
		{"fr", -.12, "-12\u00a0%", []Part{{PartMinusSign, "-"}, {PartInteger, "12"}, {PartLiteral, "\u00a0"}, {PartPercentSign, "%"}}},
		{"tr", .12, "%12", []Part{{PartPercentSign, "%"}, {PartInteger, "12"}}},
		{"tr", -.12, "-%12", []Part{{PartMinusSign, "-"}, {PartPercentSign, "%"}, {PartInteger, "12"}}},
		{"en", .12, "12%", []Part{{PartInteger, "12"}, {PartPercentSign, "%"}}},
		{"ar-EG-u-nu-arab", -.12, "\u061c-١٢٪\u061c", []Part{{PartLiteral, "\u061c"}, {PartMinusSign, "-"}, {PartInteger, "١٢"}, {PartPercentSign, "٪"}, {PartLiteral, "\u061c"}}},
		{"ar-u-nu-latn", -.12, "\u200e-12\u200e%\u200e", []Part{{PartLiteral, "\u200e"}, {PartMinusSign, "-"}, {PartInteger, "12"}, {PartLiteral, "\u200e"}, {PartPercentSign, "%"}, {PartLiteral, "\u200e"}}},
	} {
		t.Run(tc.locale+tc.text, func(t *testing.T) {
			t.Parallel()
			f, err := New(tc.locale, Options{Style: PercentStyle})
			if err != nil {
				t.Fatal(err)
			}
			got := f.FormatToParts(pubdecimal.Float(tc.value))
			if !reflect.DeepEqual(got, tc.parts) {
				t.Errorf("parts = %#v, want %#v", got, tc.parts)
			}
			if text := f.FormatFloat(tc.value); text != tc.text || text != partsText(got) {
				t.Errorf("Format = %q, want %q", text, tc.text)
			}
		})
	}
}

func TestPercentPatternNotationAndSpecials(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		locale   string
		notation Notation
		value    float64
		text     string
	}{
		{"fr", StandardNotation, math.NaN(), "NaN\u00a0%"}, {"tr", StandardNotation, math.Inf(-1), "-%∞"},
		{"fr", ScientificNotation, 12, "1E3\u00a0%"}, {"tr", ScientificNotation, 12, "%1E3"},
		{"fr", CompactNotation, 120, "12\u00a0k\u00a0%"}, {"tr", CompactNotation, 120, "%12\u00a0B"},
	} {
		f, err := New(tc.locale, Options{Style: PercentStyle, Notation: tc.notation})
		if err != nil {
			t.Fatal(err)
		}
		if got := f.FormatFloat(tc.value); got != tc.text {
			t.Errorf("%s %s = %q, want %q", tc.locale, tc.notation, got, tc.text)
		}
	}
}

func TestPercentRangePatternSources(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		locale, text string
		parts        []RangePart
	}{
		{"fr", "12–34\u00a0%", []RangePart{{PartInteger, "12", intl.StartRange}, {PartLiteral, "–", intl.Shared}, {PartInteger, "34", intl.EndRange}, {PartLiteral, "\u00a0", intl.Shared}, {PartPercentSign, "%", intl.Shared}}},
		{"tr", "%12 – %34", []RangePart{{PartPercentSign, "%", intl.StartRange}, {PartInteger, "12", intl.StartRange}, {PartLiteral, " – ", intl.Shared}, {PartPercentSign, "%", intl.EndRange}, {PartInteger, "34", intl.EndRange}}},
	} {
		f, err := New(tc.locale, Options{Style: PercentStyle})
		if err != nil {
			t.Fatal(err)
		}
		parts, err := f.FormatRangeToParts(pubdecimal.Float(.12), pubdecimal.Float(.34))
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(parts, tc.parts) {
			t.Errorf("%s range parts = %#v, want %#v", tc.locale, parts, tc.parts)
		}
		text, err := f.FormatRange(pubdecimal.Float(.12), pubdecimal.Float(.34))
		if err != nil || text != tc.text || rangePartsText(parts) != text {
			t.Errorf("%s range = %q, %v; want %q", tc.locale, text, err, tc.text)
		}
	}
}
