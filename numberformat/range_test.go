package numberformat

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"

	intl "github.com/agentable/go-intl"
	pubdecimal "github.com/agentable/go-intl/decimal"
	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
	"github.com/agentable/go-intl/internal/decimal"
	"github.com/agentable/go-intl/internal/testcontract"
)

func mustFormatRange(t *testing.T, f *NumberFormat, start, end pubdecimal.Value) string {
	t.Helper()

	out, err := f.FormatRange(start, end)
	if err != nil {
		t.Fatalf("FormatRange(%v, %v) error = %v", start, end, err)
	}
	return out
}

func mustFormatRangeToParts(t *testing.T, f *NumberFormat, start, end pubdecimal.Value) []RangePart {
	t.Helper()

	parts, err := f.FormatRangeToParts(start, end)
	if err != nil {
		t.Fatalf("FormatRangeToParts(%v, %v) error = %v", start, end, err)
	}
	return parts
}

func TestNumberFormatFormatRangeEqual(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustFormatRange(t, format, pubdecimal.Float(1), pubdecimal.Float(1)); got != "~1" {
		t.Fatalf("FormatRange(1, 1) = %q, want ~1", got)
	}
}

func TestNumberFormatRangeRejectsNaN(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	decimalNaN, err := pubdecimal.Parse("NaN")
	if err != nil {
		t.Fatal(err)
	}
	floatNaN := pubdecimal.Float(math.NaN())
	one := pubdecimal.Int(1)
	for _, tc := range []struct {
		name       string
		start, end pubdecimal.Value
		field      string
	}{
		{"float_start", floatNaN, one, "start"},
		{"float_end", one, floatNaN, "end"},
		{"decimal_start", decimalNaN, one, "start"},
		{"decimal_end", one, decimalNaN, "end"},
		{"both", decimalNaN, floatNaN, "start"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			checkError := func(err error) {
				t.Helper()
				if !errors.Is(err, intl.ErrInvalidValue) || !errors.Is(err, decimal.ErrInvalidDecimal) {
					t.Fatalf("range error = %v, want invalid decimal", err)
				}
				testcontract.AssertIntlError(t, err, intl.InvalidValue, "numberformat", tc.field, "NaN", "en")
				testcontract.AssertErrorExpected(t, err, "a numeric value other than NaN")
			}

			text, err := format.FormatRange(tc.start, tc.end)
			checkError(err)
			if text != "" {
				t.Errorf("FormatRange() = %q, want empty output", text)
			}
			prefix := []byte("price: ")
			buf, err := format.AppendFormatRange(prefix, tc.start, tc.end)
			checkError(err)
			if string(buf) != "price: " || &buf[0] != &prefix[0] {
				t.Errorf("AppendFormatRange() = %q, want original buffer", buf)
			}
			parts, err := format.FormatRangeToParts(tc.start, tc.end)
			checkError(err)
			if parts != nil {
				t.Errorf("FormatRangeToParts() = %#v, want nil", parts)
			}
			if got := mustFormatRange(t, format, one, pubdecimal.Int(2)); got != "1–2" {
				t.Errorf("FormatRange() after invalid range = %q, want 1–2", got)
			}
		})
	}
}

func TestNumberFormatRangeAcceptsInfinity(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	end, err := pubdecimal.Parse("Infinity")
	if err != nil {
		t.Fatal(err)
	}
	if got := mustFormatRange(t, format, pubdecimal.Int(1), end); got != "1–∞" {
		t.Fatalf("FormatRange(1, Infinity) = %q, want 1–∞", got)
	}
	parts := mustFormatRangeToParts(t, format, pubdecimal.Int(1), pubdecimal.Float(math.Inf(1)))
	if len(parts) != 3 || parts[2] != (RangePart{Type: PartInfinity, Value: "∞", Source: intl.EndRange}) {
		t.Fatalf("FormatRangeToParts(1, +Inf) = %#v, want end infinity part", parts)
	}
}

func TestNumberFormatFormatRangeDistinct(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustFormatRange(t, format, pubdecimal.Float(1), pubdecimal.Float(2)); got != "1–2" {
		t.Fatalf("FormatRange(1, 2) = %q, want 1–2", got)
	}
}

func TestNumberFormatRangeUsesLocaleRangeSign(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		locale string
		want   string
	}{
		{name: "hyphen", locale: "zh", want: "1-2"},
		{name: "wave dash", locale: "ja", want: "1～2"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := New(tc.locale, Options{})
			if err != nil {
				t.Fatal(err)
			}
			if got := mustFormatRange(t, format, pubdecimal.Int(1), pubdecimal.Int(2)); got != tc.want {
				t.Fatalf("FormatRange(1, 2) for %s = %q, want %q", tc.locale, got, tc.want)
			}
		})
	}
}

func TestNumberRangeSeparatorPreservesExistingSpacing(t *testing.T) {
	t.Parallel()
	start := []Part{{Type: PartMinusSign, Value: "-"}, {Type: PartInteger, Value: "3"}}
	for _, tc := range []struct {
		name      string
		separator string
		want      string
	}{
		{name: "both sides", separator: " - ", want: " - "},
		{name: "left side", separator: " -", want: " - "},
		{name: "right side", separator: "- ", want: " - "},
		{name: "unicode space", separator: "\u00a0⇔", want: "\u00a0⇔ "},
		{name: "multiple characters", separator: "⇔ to", want: " ⇔ to "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := numberRangeSeparator(start, tc.separator); got != tc.want {
				t.Fatalf("numberRangeSeparator(%q) = %q, want %q", tc.separator, got, tc.want)
			}
		})
	}
}

func TestNumberFormatFormatRangeToParts(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := []RangePart{
		{Type: PartInteger, Value: "1", Source: intl.StartRange},
		{Type: PartLiteral, Value: "–", Source: intl.Shared},
		{Type: PartInteger, Value: "2", Source: intl.EndRange},
	}
	if got := mustFormatRangeToParts(t, format, pubdecimal.Float(1), pubdecimal.Float(2)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatRangeToParts(1, 2) = %#v, want %#v", got, want)
	}
}

func TestNumberFormatRangeTextEqualsPartsJoin(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		opts       Options
		start, end pubdecimal.Value
	}{
		{name: "distinct", start: pubdecimal.Int(1), end: pubdecimal.Int(2)},
		{name: "signed", start: pubdecimal.Int(-1), end: pubdecimal.Int(2)},
		{name: "reversed", start: pubdecimal.Int(2), end: pubdecimal.Int(1)},
		{name: "infinity", start: pubdecimal.Int(1), end: pubdecimal.Float(math.Inf(1))},
		{name: "approximate", opts: Options{MaximumFractionDigits: new(0)}, start: pubdecimal.Float(1.1), end: pubdecimal.Float(1.2)},
		{name: "scientific", opts: Options{Notation: ScientificNotation, MaximumFractionDigits: new(0)}, start: pubdecimal.Int(1000), end: pubdecimal.Int(10000)},
		{name: "currency collapse", opts: Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayCode}, start: pubdecimal.Int(1), end: pubdecimal.Int(2)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := New("en", tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			text := mustFormatRange(t, format, tc.start, tc.end)
			parts := mustFormatRangeToParts(t, format, tc.start, tc.end)
			var joined strings.Builder
			for _, part := range parts {
				joined.WriteString(part.Value)
			}
			if got := joined.String(); got != text {
				t.Errorf("FormatRangeToParts join = %q, want FormatRange %q", got, text)
			}
		})
	}
}

func TestNumberFormatPublicRangeIntegerBridges(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{UseGrouping: UseGroupingFalse})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		format func() string
		want   string
	}{
		{name: "int64", format: func() string { return mustFormatRange(t, format, pubdecimal.Int(-1), pubdecimal.Int(2)) }, want: "-1 – 2"},
		{name: "uint", format: func() string { return mustFormatRange(t, format, pubdecimal.Uint(1), pubdecimal.Uint(2)) }, want: "1–2"},
		{name: "uint64 max", format: func() string {
			return mustFormatRange(t, format, pubdecimal.Uint(^uint64(0)-1), pubdecimal.Uint(^uint64(0)))
		}, want: "18446744073709551614–18446744073709551615"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.format(); got != tc.want {
				t.Fatalf("%s range = %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestNumberFormatPublicRangeDecimalAndFloatBridges(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{UseGrouping: UseGroupingFalse})
	if err != nil {
		t.Fatal(err)
	}

	gotFloat := mustFormatRange(t, format, pubdecimal.Float(1.5), pubdecimal.Float(2.5))
	if gotFloat != "1.5–2.5" {
		t.Fatalf("FormatRange(1.5, 2.5) = %q, want 1.5–2.5", gotFloat)
	}

	start, err := pubdecimal.Parse("1.25")
	if err != nil {
		t.Fatal(err)
	}
	end, err := pubdecimal.Parse("1.50")
	if err != nil {
		t.Fatal(err)
	}
	gotDecimal := mustFormatRange(t, format, start, end)
	if gotDecimal != "1.25–1.5" {
		t.Fatalf("FormatRange(1.25, 1.50) = %q, want 1.25–1.5", gotDecimal)
	}

	equalStart, err := pubdecimal.Parse("1.5")
	if err != nil {
		t.Fatal(err)
	}
	equalEnd, err := pubdecimal.Parse("1.50")
	if err != nil {
		t.Fatal(err)
	}
	if got := mustFormatRange(t, format, equalStart, equalEnd); got != "~1.5" {
		t.Fatalf("FormatRange(1.5, 1.50) = %q, want ~1.5", got)
	}
}

func TestNumberFormatPublicRangeToPartsIntegerBridges(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{UseGrouping: UseGroupingFalse})
	if err != nil {
		t.Fatal(err)
	}

	intParts := mustFormatRangeToParts(t, format, pubdecimal.Int(-1), pubdecimal.Int(2))
	if len(intParts) != 4 || intParts[0].Type != PartMinusSign || intParts[0].Source != intl.StartRange || intParts[2].Value != " – " || intParts[3].Source != intl.EndRange {
		t.Fatalf("FormatRangeToParts(-1, 2) = %#v, want start minus, shared separator, end integer", intParts)
	}

	uintParts := mustFormatRangeToParts(t, format, pubdecimal.Uint(5), pubdecimal.Uint(5))
	if len(uintParts) != 2 || uintParts[0].Type != PartApproximatelySign || uintParts[0].Source != intl.Shared || uintParts[1].Value != "5" || uintParts[1].Source != intl.Shared {
		t.Fatalf("FormatRangeToParts(5, 5) = %#v, want shared approximate 5", uintParts)
	}

	uintBridgeParts := mustFormatRangeToParts(t, format, pubdecimal.Uint(1), pubdecimal.Uint(2))
	if len(uintBridgeParts) != 3 || uintBridgeParts[0].Value != "1" || uintBridgeParts[1].Value != "–" || uintBridgeParts[2].Value != "2" {
		t.Fatalf("FormatRangeToParts(1, 2) = %#v, want public uint bridge range parts", uintBridgeParts)
	}
}

func TestNumberFormatFormatRangeReversed(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustFormatRange(t, format, pubdecimal.Float(2), pubdecimal.Float(1)); got != "2–1" {
		t.Fatalf("FormatRange(2, 1) = %q, want 2–1", got)
	}
	want := []RangePart{
		{Type: PartInteger, Value: "2", Source: intl.StartRange},
		{Type: PartLiteral, Value: "–", Source: intl.Shared},
		{Type: PartInteger, Value: "1", Source: intl.EndRange},
	}
	if got := mustFormatRangeToParts(t, format, pubdecimal.Float(2), pubdecimal.Float(1)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatRangeToParts(2, 1) = %#v, want %#v", got, want)
	}
}

func TestNumberFormatFormatRangeReversedUsesExactDecimalComparison(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{UseGrouping: UseGroupingFalse})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustFormatRange(t, format, mustDecimalValue(t, "9007199254740993"), mustDecimalValue(t, "9007199254740992")); got != "9007199254740993–9007199254740992" {
		t.Fatalf("FormatRange() = %q, want input-order collapsed range", got)
	}
}

func TestNumberFormatRangeEqualAfterRoundingUsesApproximateSign(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{MaximumFractionDigits: new(0)})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustFormatRange(t, format, pubdecimal.Float(1.1), pubdecimal.Float(1.2)); got != "~1" {
		t.Fatalf("FormatRange(1.1, 1.2) = %q; want ~1", got)
	}
	want := []RangePart{
		{Type: PartApproximatelySign, Value: "~", Source: intl.Shared},
		{Type: PartInteger, Value: "1", Source: intl.Shared},
	}
	if got := mustFormatRangeToParts(t, format, pubdecimal.Float(1.1), pubdecimal.Float(1.2)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatRangeToParts(1.1, 1.2) = %#v, want %#v", got, want)
	}
}

func TestNumberFormatRangeHiddenSigns(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		opts  Options
		value float64
		want  string
	}{
		{Options{SignDisplay: NegativeSignDisplay, MaximumFractionDigits: new(0)}, 0.01, "~0"},
		{Options{SignDisplay: NeverSignDisplay, Style: CurrencyStyle, Currency: "USD"}, 1, "~$1.00"},
		{Options{SignDisplay: NeverSignDisplay}, math.Inf(1), "~∞"},
	} {
		f, err := New("en", tc.opts)
		if err != nil {
			t.Fatal(err)
		}
		if got := mustFormatRange(t, f, pubdecimal.Float(-tc.value), pubdecimal.Float(tc.value)); got != tc.want {
			t.Errorf("range ±%v = %q, want %q", tc.value, got, tc.want)
		}
	}
}

func TestNumberFormatRangeEqualAfterRoundingPreservesNegativeZero(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{MaximumFractionDigits: new(0)})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustFormatRange(t, format, pubdecimal.Float(-0.1), pubdecimal.Float(-0.2)); got != "~-0" {
		t.Fatalf("FormatRange(-0.1, -0.2) = %q; want ~-0", got)
	}
	want := []RangePart{
		{Type: PartApproximatelySign, Value: "~", Source: intl.Shared},
		{Type: PartMinusSign, Value: "-", Source: intl.Shared},
		{Type: PartInteger, Value: "0", Source: intl.Shared},
	}
	if got := mustFormatRangeToParts(t, format, pubdecimal.Float(-0.1), pubdecimal.Float(-0.2)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatRangeToParts(-0.1, -0.2) = %#v, want %#v", got, want)
	}
}

func TestNumberFormatRangeScientificExponentChangesVisibleOutput(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{
		Notation:              ScientificNotation,
		MaximumFractionDigits: new(0),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustFormatRange(t, format, pubdecimal.Int(1000), pubdecimal.Int(10000)); got != "1E3–1E4" {
		t.Fatalf("FormatRange(1000, 10000) = %q; want 1E3–1E4", got)
	}
	want := []RangePart{
		{Type: PartInteger, Value: "1", Source: intl.StartRange},
		{Type: PartExponentSeparator, Value: "E", Source: intl.StartRange},
		{Type: PartExponentInteger, Value: "3", Source: intl.StartRange},
		{Type: PartLiteral, Value: "–", Source: intl.Shared},
		{Type: PartInteger, Value: "1", Source: intl.EndRange},
		{Type: PartExponentSeparator, Value: "E", Source: intl.EndRange},
		{Type: PartExponentInteger, Value: "4", Source: intl.EndRange},
	}
	if got := mustFormatRangeToParts(t, format, pubdecimal.Int(1000), pubdecimal.Int(10000)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatRangeToParts(1000, 10000) = %#v, want %#v", got, want)
	}
	for _, tc := range []struct {
		a, b float64
		want string
	}{{0.001, 0.0001, "1E-3–1E-4"}, {0.0001, 0.001, "1E-4–1E-3"}} {
		a, b := pubdecimal.Float(tc.a), pubdecimal.Float(tc.b)
		parts := mustFormatRangeToParts(t, format, a, b)
		if got := mustFormatRange(t, format, a, b); got != tc.want || len(parts) != 9 ||
			parts[2] != (RangePart{Type: PartExponentMinusSign, Value: "-", Source: intl.StartRange}) ||
			parts[7] != (RangePart{Type: PartExponentMinusSign, Value: "-", Source: intl.EndRange}) {
			t.Errorf("range = %q, parts %#v, want %q with separate exponent signs", got, parts, tc.want)
		}
	}
}

func TestNumberFormatFormatRangeToPartsCollapsesCurrency(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayCode})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustFormatRange(t, format, pubdecimal.Float(1), pubdecimal.Float(2)); got != "USD\u00a01.00–2.00" {
		t.Fatalf("FormatRange(1, 2) = %q, want USD\u00a01.00–2.00", got)
	}
	want := []RangePart{
		{Type: PartCurrency, Value: "USD", Source: intl.Shared},
		{Type: PartLiteral, Value: "\u00a0", Source: intl.Shared},
		{Type: PartInteger, Value: "1", Source: intl.StartRange},
		{Type: PartDecimal, Value: ".", Source: intl.StartRange},
		{Type: PartFraction, Value: "00", Source: intl.StartRange},
		{Type: PartLiteral, Value: "–", Source: intl.Shared},
		{Type: PartInteger, Value: "2", Source: intl.EndRange},
		{Type: PartDecimal, Value: ".", Source: intl.EndRange},
		{Type: PartFraction, Value: "00", Source: intl.EndRange},
	}
	if got := mustFormatRangeToParts(t, format, pubdecimal.Float(1), pubdecimal.Float(2)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatRangeToParts(1, 2) = %#v, want %#v", got, want)
	}
}

func TestRangePreservesUnsharedUnits(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		tag, unit       string
		width           UnitDisplay
		sign            SignDisplay
		start, end      int64
		separator, want string
	}{
		{"ne", "mile", LongUnitDisplay, "", 0, 1, "–", "० माइल–माइल"},
		{"ne", "mile", LongUnitDisplay, "", 2, 1, "–", "२ माइल–माइल"},
		{"ne", "mile", LongUnitDisplay, "", -2, 1, " – ", "-२ माइल – माइल"},
		{"da", "mile-per-gallon", LongUnitDisplay, "", 2, 1, "-", "2 mil pr. gallon-mil pr. gallon"},
		{"mn", "mile-per-gallon", ShortUnitDisplay, "", 2, 1, "–", "2 ми/гал–миль/гал"},
		{"sw", "year", LongUnitDisplay, "", -2, 1, "–", "miaka -2–mwaka 1"},
		{"sw", "year", LongUnitDisplay, "", -1, 2, "–", "mwaka -1–miaka 2"},
		{"sw", "month-per-year", LongUnitDisplay, AlwaysSignDisplay, 1, 2, "–", "mwezi +1 kwa mwaka–miezi +2 kwa mwaka"},
		{"sw", "month-per-year", LongUnitDisplay, "", -2, 1, "–", "miezi -2 kwa mwaka–mwezi 1 kwa mwaka"},
		{"sw-u-nu-arab", "year", LongUnitDisplay, AlwaysSignDisplay, 2, 1, "–", "miaka \u061c+٢–mwaka \u061c+١"},
		{"si", "stone", LongUnitDisplay, AlwaysSignDisplay, 1, 2, " – ", "+1 ගල – ගල් +2"},
	} {
		f, err := New(tc.tag, Options{Style: UnitStyle, Unit: tc.unit, UnitDisplay: tc.width, SignDisplay: tc.sign})
		if err != nil {
			t.Fatal(err)
		}
		start, end := pubdecimal.Int(tc.start), pubdecimal.Int(tc.end)
		if got := mustFormatRange(t, f, start, end); got != tc.want {
			t.Errorf("%s FormatRange(%d, %d) = %q, want %q", tc.tag, tc.start, tc.end, got, tc.want)
		}
		if got, err := f.AppendFormatRange([]byte("!"), start, end); err != nil || string(got) != "!"+tc.want {
			t.Errorf("%s AppendFormatRange(%d, %d) = %q, %v", tc.tag, tc.start, tc.end, got, err)
		}
		first, last := f.FormatToParts(start), f.FormatToParts(end)
		want := make([]RangePart, 0, len(first)+1+len(last))
		for _, part := range first {
			want = append(want, RangePart{Type: part.Type, Value: part.Value, Source: intl.StartRange})
		}
		want = append(want, RangePart{Type: PartLiteral, Value: tc.separator, Source: intl.Shared})
		for _, part := range last {
			want = append(want, RangePart{Type: part.Type, Value: part.Value, Source: intl.EndRange})
		}
		parts := mustFormatRangeToParts(t, f, start, end)
		if !reflect.DeepEqual(parts, want) || rangePartsText(parts) != tc.want {
			t.Errorf("%s FormatRangeToParts(%d, %d) = %#v, want %#v", tc.tag, tc.start, tc.end, parts, want)
		}
	}
}

func TestSwahiliRangeNames(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		opts  Options
		start int64
		want  string
	}{
		{Options{Style: UnitStyle, Unit: "month-per-year", UnitDisplay: LongUnitDisplay}, 1, "miezi 1–2 kwa mwaka"},
		{Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayName, MaximumFractionDigits: new(0)}, 1, "dola za Marekani 1–2"},
		{Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayName, MaximumFractionDigits: new(0)}, -1, "-1 dola ya Marekani – dola za Marekani 2"},
	} {
		f, err := New("sw", tc.opts)
		if err != nil {
			t.Fatal(err)
		}
		a, b := pubdecimal.Int(tc.start), pubdecimal.Int(2)
		parts := mustFormatRangeToParts(t, f, a, b)
		if got := mustFormatRange(t, f, a, b); got != tc.want || rangePartsText(parts) != tc.want {
			t.Errorf("got %q, parts %v, want %q", got, parts, tc.want)
		}
		for _, part := range parts {
			if part.Type == PartCurrency && part.Source == intl.StartRange && part.Value != "dola ya Marekani" {
				t.Errorf("unexpected currency at start: %v", part)
			}
		}
	}
}

func TestNumberFormatRangeUsesPluralRangeCategory(t *testing.T) {
	t.Parallel()

	t.Run("czech long meter", func(t *testing.T) {
		t.Parallel()

		format, err := New("cs", Options{
			Style:       UnitStyle,
			Unit:        "meter",
			UnitDisplay: LongUnitDisplay,
		})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}
		const want = "2–1 metrů"
		if got := mustFormatRange(t, format, pubdecimal.Int(2), pubdecimal.Int(1)); got != want {
			t.Fatalf("FormatRange() = %q, want %q", got, want)
		}
		wantParts := []RangePart{
			{Type: PartInteger, Value: "2", Source: intl.StartRange},
			{Type: PartLiteral, Value: "–", Source: intl.Shared},
			{Type: PartInteger, Value: "1", Source: intl.EndRange},
			{Type: PartLiteral, Value: " ", Source: intl.Shared},
			{Type: PartUnit, Value: "metrů", Source: intl.Shared},
		}
		if got := mustFormatRangeToParts(t, format, pubdecimal.Int(2), pubdecimal.Int(1)); !reflect.DeepEqual(got, wantParts) {
			t.Fatalf("FormatRangeToParts() = %#v, want %#v", got, wantParts)
		}
	})

	t.Run("czech USD display name", func(t *testing.T) {
		t.Parallel()

		format, err := New("cs", Options{
			Style:                 CurrencyStyle,
			Currency:              "USD",
			CurrencyDisplay:       CurrencyDisplayName,
			MaximumFractionDigits: new(0),
		})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}
		const want = "2–1 amerických dolarů"
		if got := mustFormatRange(t, format, pubdecimal.Int(2), pubdecimal.Int(1)); got != want {
			t.Fatalf("FormatRange() = %q, want %q", got, want)
		}
		wantParts := []RangePart{
			{Type: PartInteger, Value: "2", Source: intl.StartRange},
			{Type: PartLiteral, Value: "–", Source: intl.Shared},
			{Type: PartInteger, Value: "1", Source: intl.EndRange},
			{Type: PartLiteral, Value: " ", Source: intl.Shared},
			{Type: PartCurrency, Value: "amerických dolarů", Source: intl.Shared},
		}
		if got := mustFormatRangeToParts(t, format, pubdecimal.Int(2), pubdecimal.Int(1)); !reflect.DeepEqual(got, wantParts) {
			t.Fatalf("FormatRangeToParts() = %#v, want %#v", got, wantParts)
		}
	})
}

func TestNumberFormatRangeCollapsesCallerVisibleAffixes(t *testing.T) {
	t.Parallel()

	hebrewLongRange := func(kind PartType, name string) []RangePart {
		return []RangePart{
			{Type: PartLiteral, Value: "\u200f", Source: intl.StartRange},
			{Type: PartInteger, Value: "1", Source: intl.StartRange},
			{Type: PartLiteral, Value: " ", Source: intl.StartRange},
			{Type: PartCompact, Value: "אלף", Source: intl.StartRange},
			{Type: PartLiteral, Value: "–", Source: intl.Shared},
			{Type: PartLiteral, Value: "\u200f", Source: intl.EndRange},
			{Type: PartInteger, Value: "2", Source: intl.EndRange},
			{Type: PartLiteral, Value: " ", Source: intl.EndRange},
			{Type: PartCompact, Value: "מיליון", Source: intl.EndRange},
			{Type: PartLiteral, Value: " ", Source: intl.Shared},
			{Type: kind, Value: name, Source: intl.Shared},
		}
	}

	tests := []struct {
		name    string
		locale  string
		options Options
		start   pubdecimal.Value
		end     pubdecimal.Value
		want    string
		parts   []RangePart
	}{
		{
			name: "compact direction mark and unit space share one literal", locale: "he",
			options: Options{Style: UnitStyle, Unit: "day", UnitDisplay: LongUnitDisplay, Notation: CompactNotation},
			start:   pubdecimal.Int(1000), end: pubdecimal.Int(1000), want: "~1K\u200f ימים",
			parts: []RangePart{
				{Type: PartApproximatelySign, Value: "~", Source: intl.Shared},
				{Type: PartInteger, Value: "1", Source: intl.Shared},
				{Type: PartCompact, Value: "K", Source: intl.Shared},
				{Type: PartLiteral, Value: "\u200f ", Source: intl.Shared},
				{Type: PartUnit, Value: "ימים", Source: intl.Shared},
			},
		},
		{
			name: "compact percent keeps both marks", locale: "he",
			options: Options{Style: PercentStyle, Notation: CompactNotation},
			start:   pubdecimal.Int(10), end: pubdecimal.Int(20000), want: "1K\u200f%–2M\u200f%",
			parts: []RangePart{
				{Type: PartInteger, Value: "1", Source: intl.StartRange},
				{Type: PartCompact, Value: "K", Source: intl.StartRange},
				{Type: PartLiteral, Value: "\u200f", Source: intl.StartRange},
				{Type: PartPercentSign, Value: "%", Source: intl.StartRange},
				{Type: PartLiteral, Value: "–", Source: intl.Shared},
				{Type: PartInteger, Value: "2", Source: intl.EndRange},
				{Type: PartCompact, Value: "M", Source: intl.EndRange},
				{Type: PartLiteral, Value: "\u200f", Source: intl.EndRange},
				{Type: PartPercentSign, Value: "%", Source: intl.EndRange},
			},
		},
		{
			name: "long compact percent keeps both leading marks", locale: "he",
			options: Options{Style: PercentStyle, Notation: CompactNotation, CompactDisplay: LongCompactDisplay},
			start:   pubdecimal.Int(10), end: pubdecimal.Int(20000), want: "\u200f1 אלף%–\u200f2 מיליון%",
			parts: []RangePart{
				{Type: PartLiteral, Value: "\u200f", Source: intl.StartRange},
				{Type: PartInteger, Value: "1", Source: intl.StartRange},
				{Type: PartLiteral, Value: " ", Source: intl.StartRange},
				{Type: PartCompact, Value: "אלף", Source: intl.StartRange},
				{Type: PartPercentSign, Value: "%", Source: intl.StartRange},
				{Type: PartLiteral, Value: "–", Source: intl.Shared},
				{Type: PartLiteral, Value: "\u200f", Source: intl.EndRange},
				{Type: PartInteger, Value: "2", Source: intl.EndRange},
				{Type: PartLiteral, Value: " ", Source: intl.EndRange},
				{Type: PartCompact, Value: "מיליון", Source: intl.EndRange},
				{Type: PartPercentSign, Value: "%", Source: intl.EndRange},
			},
		},
		{
			name: "long compact percent with hidden signs", locale: "he",
			options: Options{Style: PercentStyle, Notation: CompactNotation, CompactDisplay: LongCompactDisplay, SignDisplay: NeverSignDisplay},
			start:   pubdecimal.Int(-20), end: pubdecimal.Int(-10), want: "\u200f2 אלף%–\u200f1 אלף%",
		},
		{
			name: "long compact shared unit", locale: "he",
			options: Options{Style: UnitStyle, Unit: "day", UnitDisplay: LongUnitDisplay, Notation: CompactNotation, CompactDisplay: LongCompactDisplay},
			start:   pubdecimal.Int(1000), end: pubdecimal.Int(2000000), want: "\u200f1 אלף–\u200f2 מיליון ימים",
			parts: hebrewLongRange(PartUnit, "ימים"),
		},
		{
			name: "long compact shared currency name", locale: "he",
			options: Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayName, Notation: CompactNotation, CompactDisplay: LongCompactDisplay},
			start:   pubdecimal.Int(1000), end: pubdecimal.Int(2000000), want: "\u200f1 אלף–\u200f2 מיליון דולר אמריקאי",
			parts: hebrewLongRange(PartCurrency, "דולר אמריקאי"),
		},
		{
			name: "long compact mark on end only", locale: "he",
			options: Options{Style: PercentStyle, Notation: CompactNotation, CompactDisplay: LongCompactDisplay},
			start:   pubdecimal.Int(0), end: pubdecimal.Int(20), want: "0%–\u200f2 אלף%",
		},
		{
			name: "equal long compact percent", locale: "he",
			options: Options{Style: PercentStyle, Notation: CompactNotation, CompactDisplay: LongCompactDisplay},
			start:   pubdecimal.Int(10), end: pubdecimal.Int(10), want: "~\u200f1 אלף%",
			parts: []RangePart{
				{Type: PartApproximatelySign, Value: "~", Source: intl.Shared},
				{Type: PartLiteral, Value: "\u200f", Source: intl.Shared},
				{Type: PartInteger, Value: "1", Source: intl.Shared},
				{Type: PartLiteral, Value: " ", Source: intl.Shared},
				{Type: PartCompact, Value: "אלף", Source: intl.Shared},
				{Type: PartPercentSign, Value: "%", Source: intl.Shared},
			},
		},
		{
			name: "compact currency pattern shares its leading mark", locale: "ar",
			options: Options{Style: CurrencyStyle, Currency: "USD", Notation: CompactNotation},
			start:   pubdecimal.Int(10000), end: pubdecimal.Int(2000000), want: "\u200f10\u00a0ألف–2\u00a0مليون\u00a0US$",
		},
		{
			name: "negative compact percent", locale: "he", options: Options{Style: PercentStyle, Notation: CompactNotation},
			start: pubdecimal.Int(-10), end: pubdecimal.Int(-20000), want: "\u200e-1K\u200f% – \u200e-2M\u200f%",
		},
		{
			name: "equal compact percent", locale: "he", options: Options{Style: PercentStyle, Notation: CompactNotation},
			start: pubdecimal.Int(10), end: pubdecimal.Int(10), want: "~1K\u200f%",
		},
		{
			name: "percent marks come from the style", locale: "ar", options: Options{Style: PercentStyle, Notation: CompactNotation},
			start: pubdecimal.Int(1), end: pubdecimal.Int(1000), want: "100–100\u00a0ألف\u200e%\u200e",
		},
		{
			name: "compact shared currency name", locale: "he",
			options: Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayName, Notation: CompactNotation},
			start:   pubdecimal.Int(1000), end: pubdecimal.Int(2000000), want: "1K\u200f–2M\u200f דולר אמריקאי",
			parts: []RangePart{
				{Type: PartInteger, Value: "1", Source: intl.StartRange},
				{Type: PartCompact, Value: "K", Source: intl.StartRange},
				{Type: PartLiteral, Value: "\u200f", Source: intl.StartRange},
				{Type: PartLiteral, Value: "–", Source: intl.Shared},
				{Type: PartInteger, Value: "2", Source: intl.EndRange},
				{Type: PartCompact, Value: "M", Source: intl.EndRange},
				{Type: PartLiteral, Value: "\u200f", Source: intl.EndRange},
				{Type: PartLiteral, Value: " ", Source: intl.Shared},
				{Type: PartCurrency, Value: "דולר אמריקאי", Source: intl.Shared},
			},
		},
		{
			name: "mixed compact currency spacing", locale: "he",
			options: Options{Style: CurrencyStyle, Currency: "ILS", Notation: CompactNotation},
			start:   pubdecimal.Int(1), end: pubdecimal.Int(2000000), want: "\u200f1\u00a0\u200f₪–\u200f2M\u200f\u00a0\u200f₪",
			parts: []RangePart{
				{Type: PartLiteral, Value: "\u200f", Source: intl.StartRange},
				{Type: PartInteger, Value: "1", Source: intl.StartRange},
				{Type: PartLiteral, Value: "\u00a0\u200f", Source: intl.StartRange},
				{Type: PartCurrency, Value: "₪", Source: intl.StartRange},
				{Type: PartLiteral, Value: "–", Source: intl.Shared},
				{Type: PartLiteral, Value: "\u200f", Source: intl.EndRange},
				{Type: PartInteger, Value: "2", Source: intl.EndRange},
				{Type: PartCompact, Value: "M", Source: intl.EndRange},
				{Type: PartLiteral, Value: "\u200f\u00a0\u200f", Source: intl.EndRange},
				{Type: PartCurrency, Value: "₪", Source: intl.EndRange},
			},
		},
		{
			name: "mixed compact currency reversed", locale: "he",
			options: Options{Style: CurrencyStyle, Currency: "ILS", Notation: CompactNotation},
			start:   pubdecimal.Int(2000000), end: pubdecimal.Int(1), want: "\u200f2M\u200f\u00a0\u200f₪–\u200f1\u00a0\u200f₪",
		},
		{
			name: "each compact magnitude keeps its direction mark", locale: "he",
			options: Options{Style: UnitStyle, Unit: "day", UnitDisplay: LongUnitDisplay, Notation: CompactNotation},
			start:   pubdecimal.Int(1000), end: pubdecimal.Int(2000000), want: "1K\u200f–2M\u200f ימים",
			parts: []RangePart{
				{Type: PartInteger, Value: "1", Source: intl.StartRange},
				{Type: PartCompact, Value: "K", Source: intl.StartRange},
				{Type: PartLiteral, Value: "\u200f", Source: intl.StartRange},
				{Type: PartLiteral, Value: "–", Source: intl.Shared},
				{Type: PartInteger, Value: "2", Source: intl.EndRange},
				{Type: PartCompact, Value: "M", Source: intl.EndRange},
				{Type: PartLiteral, Value: "\u200f", Source: intl.EndRange},
				{Type: PartLiteral, Value: " ", Source: intl.Shared},
				{Type: PartUnit, Value: "ימים", Source: intl.Shared},
			},
		},
		{
			name: "both compact magnitudes use K", locale: "he",
			options: Options{Style: UnitStyle, Unit: "day", UnitDisplay: LongUnitDisplay, Notation: CompactNotation},
			start:   pubdecimal.Int(1000), end: pubdecimal.Int(2000), want: "1K\u200f–2K\u200f ימים",
		},
		{
			name: "reversed compact magnitudes", locale: "he",
			options: Options{Style: UnitStyle, Unit: "day", UnitDisplay: LongUnitDisplay, Notation: CompactNotation},
			start:   pubdecimal.Int(2000000), end: pubdecimal.Int(1000), want: "2M\u200f–1K\u200f ימים",
		},
		{
			name: "negative compact magnitudes", locale: "he",
			options: Options{Style: UnitStyle, Unit: "day", UnitDisplay: LongUnitDisplay, Notation: CompactNotation},
			start:   pubdecimal.Int(-1000), end: pubdecimal.Int(-2000000), want: "\u200e-1K\u200f – \u200e-2M\u200f ימים",
		},
		{
			name: "compact direction mark belongs to end only", locale: "he",
			options: Options{Style: UnitStyle, Unit: "day", UnitDisplay: LongUnitDisplay, Notation: CompactNotation},
			start:   pubdecimal.Int(1), end: pubdecimal.Int(2000), want: "1–2K\u200f ימים",
			parts: []RangePart{
				{Type: PartInteger, Value: "1", Source: intl.StartRange},
				{Type: PartLiteral, Value: "–", Source: intl.Shared},
				{Type: PartInteger, Value: "2", Source: intl.EndRange},
				{Type: PartCompact, Value: "K", Source: intl.EndRange},
				{Type: PartLiteral, Value: "\u200f", Source: intl.EndRange},
				{Type: PartLiteral, Value: " ", Source: intl.Shared},
				{Type: PartUnit, Value: "ימים", Source: intl.Shared},
			},
		},
		{
			name: "compact direction mark belongs to start only", locale: "he",
			options: Options{Style: UnitStyle, Unit: "day", UnitDisplay: LongUnitDisplay, Notation: CompactNotation},
			start:   pubdecimal.Int(2000), end: pubdecimal.Int(1), want: "2K\u200f–1 ימים",
			parts: []RangePart{
				{Type: PartInteger, Value: "2", Source: intl.StartRange},
				{Type: PartCompact, Value: "K", Source: intl.StartRange},
				{Type: PartLiteral, Value: "\u200f", Source: intl.StartRange},
				{Type: PartLiteral, Value: "–", Source: intl.Shared},
				{Type: PartInteger, Value: "1", Source: intl.EndRange},
				{Type: PartLiteral, Value: " ", Source: intl.Shared},
				{Type: PartUnit, Value: "ימים", Source: intl.Shared},
			},
		},
		{
			name:    "fraction and whole degree stay distinct",
			locale:  "he",
			options: Options{Style: UnitStyle, Unit: "degree", UnitDisplay: LongUnitDisplay},
			start:   pubdecimal.Float(0.5), end: pubdecimal.Int(1), want: "0.5–1 מעלות",
			parts: []RangePart{
				{Type: PartInteger, Value: "0", Source: intl.StartRange},
				{Type: PartDecimal, Value: ".", Source: intl.StartRange},
				{Type: PartFraction, Value: "5", Source: intl.StartRange},
				{Type: PartLiteral, Value: "–", Source: intl.Shared},
				{Type: PartInteger, Value: "1", Source: intl.EndRange},
				{Type: PartLiteral, Value: " ", Source: intl.Shared},
				{Type: PartUnit, Value: "מעלות", Source: intl.Shared},
			},
		},
		{
			name:    "both endpoints round to one degree",
			locale:  "he",
			options: Options{Style: UnitStyle, Unit: "degree", UnitDisplay: LongUnitDisplay, MaximumFractionDigits: new(0)},
			start:   pubdecimal.Float(0.5), end: pubdecimal.Int(1), want: "~מעלה אחת",
			parts: []RangePart{
				{Type: PartApproximatelySign, Value: "~", Source: intl.Shared},
				{Type: PartUnit, Value: "מעלה אחת", Source: intl.Shared},
			},
		},
		{
			name:    "fractional fuel economy retains both quantities",
			locale:  "da",
			options: Options{Style: UnitStyle, Unit: "mile-per-gallon", UnitDisplay: LongUnitDisplay},
			start:   pubdecimal.Float(0.2), end: pubdecimal.Float(1.8), want: "0,2 mil pr. gallon-1,8 mil pr. gallon",
			parts: []RangePart{
				{Type: PartInteger, Value: "0", Source: intl.StartRange},
				{Type: PartDecimal, Value: ",", Source: intl.StartRange},
				{Type: PartFraction, Value: "2", Source: intl.StartRange},
				{Type: PartLiteral, Value: " ", Source: intl.StartRange},
				{Type: PartUnit, Value: "mil pr. gallon", Source: intl.StartRange},
				{Type: PartLiteral, Value: "-", Source: intl.Shared},
				{Type: PartInteger, Value: "1", Source: intl.EndRange},
				{Type: PartDecimal, Value: ",", Source: intl.EndRange},
				{Type: PartFraction, Value: "8", Source: intl.EndRange},
				{Type: PartLiteral, Value: " ", Source: intl.EndRange},
				{Type: PartUnit, Value: "mil pr. gallon", Source: intl.EndRange},
			},
		},
		{
			name:    "currency prefix with one-sided spacing",
			locale:  "en",
			options: Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayCode},
			start:   pubdecimal.Float(math.Inf(1)), end: pubdecimal.Int(1), want: "USD∞–USD\u00a01.00",
		},
		{
			name:    "accounting keeps both parentheses around each amount",
			locale:  "en",
			options: Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayCode, CurrencySign: AccountingCurrencySign},
			start:   pubdecimal.Int(-1), end: pubdecimal.Float(math.Inf(-1)), want: "(USD\u00a01.00)–(USD∞)",
		},
		{
			name:    "compact currency suffix with one-sided spacing",
			locale:  "bn",
			options: Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayCode, Notation: CompactNotation},
			start:   pubdecimal.Int(1), end: pubdecimal.Int(1000), want: "১\u00a0USD–১\u00a0হাUSD",
		},
		{
			name:    "hyphen next to negative percent",
			locale:  "zh",
			options: Options{Style: PercentStyle},
			start:   pubdecimal.Float(0.01), end: pubdecimal.Float(-0.02), want: "1% - -2%",
			parts: []RangePart{
				{Type: PartInteger, Value: "1", Source: intl.StartRange},
				{Type: PartPercentSign, Value: "%", Source: intl.StartRange},
				{Type: PartLiteral, Value: " - ", Source: intl.Shared},
				{Type: PartMinusSign, Value: "-", Source: intl.EndRange},
				{Type: PartInteger, Value: "2", Source: intl.EndRange},
				{Type: PartPercentSign, Value: "%", Source: intl.EndRange},
			},
		},
		{
			name:    "hyphen next to negative zero",
			locale:  "zh",
			options: Options{Style: CurrencyStyle, Currency: "CNY"},
			start:   pubdecimal.Int(1), end: pubdecimal.Float(math.Copysign(0, -1)), want: "¥1.00 - -¥0.00",
		},
		{
			name:   "negative percent shares paired affixes",
			locale: "en",
			options: Options{
				Style:                 PercentStyle,
				MaximumFractionDigits: new(0),
			},
			start: pubdecimal.Float(-0.01), end: pubdecimal.Float(-0.02), want: "-1–2%",
			parts: []RangePart{
				{Type: PartMinusSign, Value: "-", Source: intl.Shared},
				{Type: PartInteger, Value: "1", Source: intl.StartRange},
				{Type: PartLiteral, Value: "–", Source: intl.Shared},
				{Type: PartInteger, Value: "2", Source: intl.EndRange},
				{Type: PartPercentSign, Value: "%", Source: intl.Shared},
			},
		},
		{
			name:    "mixed percent repeats the single percent sign",
			locale:  "en",
			options: Options{Style: PercentStyle},
			start:   pubdecimal.Float(-0.01), end: pubdecimal.Float(0.02), want: "-1% – 2%",
		},
		{
			name:    "range pattern restores the singular number",
			locale:  "ne",
			options: Options{Style: UnitStyle, Unit: "mile", UnitDisplay: LongUnitDisplay},
			start:   pubdecimal.Int(1), end: pubdecimal.Int(2), want: "१–२ माइल",
		},
		{
			name:    "equal singular units stay approximate",
			locale:  "ne",
			options: Options{Style: UnitStyle, Unit: "mile", UnitDisplay: LongUnitDisplay},
			start:   pubdecimal.Int(1), end: pubdecimal.Int(1), want: "~माइल",
		},
		{
			name:    "shared unit prefix uses the range plural",
			locale:  "sw",
			options: Options{Style: UnitStyle, Unit: "year", UnitDisplay: LongUnitDisplay},
			start:   pubdecimal.Int(2), end: pubdecimal.Int(1), want: "mwaka 2–1",
			parts: []RangePart{
				{Type: PartUnit, Value: "mwaka", Source: intl.Shared},
				{Type: PartLiteral, Value: " ", Source: intl.Shared},
				{Type: PartInteger, Value: "2", Source: intl.StartRange},
				{Type: PartLiteral, Value: "–", Source: intl.Shared},
				{Type: PartInteger, Value: "1", Source: intl.EndRange},
			},
		},
		{
			name:   "unit suffix collapses",
			locale: "fr",
			options: Options{
				Style:       UnitStyle,
				Unit:        "kilometer-per-hour",
				UnitDisplay: LongUnitDisplay,
			},
			start: pubdecimal.Int(1), end: pubdecimal.Int(2), want: "1–2\u00a0kilomètres par heure",
			parts: []RangePart{
				{Type: PartInteger, Value: "1", Source: intl.StartRange},
				{Type: PartLiteral, Value: "–", Source: intl.Shared},
				{Type: PartInteger, Value: "2", Source: intl.EndRange},
				{Type: PartLiteral, Value: "\u00a0", Source: intl.Shared},
				{Type: PartUnit, Value: "kilomètres par heure", Source: intl.Shared},
			},
		},
		{
			name:   "narrow unit suffix collapses",
			locale: "en",
			options: Options{
				Style:       UnitStyle,
				Unit:        "meter",
				UnitDisplay: NarrowUnitDisplay,
			},
			start: pubdecimal.Int(1), end: pubdecimal.Int(2), want: "1–2m",
			parts: []RangePart{
				{Type: PartInteger, Value: "1", Source: intl.StartRange},
				{Type: PartLiteral, Value: "–", Source: intl.Shared},
				{Type: PartInteger, Value: "2", Source: intl.EndRange},
				{Type: PartUnit, Value: "m", Source: intl.Shared},
			},
		},
		{
			name:   "negative unit keeps endpoint signs",
			locale: "en",
			options: Options{
				Style:       UnitStyle,
				Unit:        "meter",
				UnitDisplay: LongUnitDisplay,
			},
			start: pubdecimal.Int(-1), end: pubdecimal.Int(-2), want: "-1 – -2 meters",
			parts: []RangePart{
				{Type: PartMinusSign, Value: "-", Source: intl.StartRange},
				{Type: PartInteger, Value: "1", Source: intl.StartRange},
				{Type: PartLiteral, Value: " – ", Source: intl.Shared},
				{Type: PartMinusSign, Value: "-", Source: intl.EndRange},
				{Type: PartInteger, Value: "2", Source: intl.EndRange},
				{Type: PartLiteral, Value: " ", Source: intl.Shared},
				{Type: PartUnit, Value: "meters", Source: intl.Shared},
			},
		},
		{
			name:   "negative currency name keeps endpoint signs",
			locale: "en",
			options: Options{
				Style:                 CurrencyStyle,
				Currency:              "USD",
				CurrencyDisplay:       CurrencyDisplayName,
				MaximumFractionDigits: new(0),
			},
			start: pubdecimal.Int(-1), end: pubdecimal.Int(-2), want: "-1 – -2 US dollars",
			parts: []RangePart{
				{Type: PartMinusSign, Value: "-", Source: intl.StartRange},
				{Type: PartInteger, Value: "1", Source: intl.StartRange},
				{Type: PartLiteral, Value: " – ", Source: intl.Shared},
				{Type: PartMinusSign, Value: "-", Source: intl.EndRange},
				{Type: PartInteger, Value: "2", Source: intl.EndRange},
				{Type: PartLiteral, Value: " ", Source: intl.Shared},
				{Type: PartCurrency, Value: "US dollars", Source: intl.Shared},
			},
		},
		{
			name:   "accounting currency prefix and suffix",
			locale: "en-US",
			options: Options{
				Style:        CurrencyStyle,
				Currency:     "USD",
				CurrencySign: AccountingCurrencySign,
			},
			start: pubdecimal.Int(-1), end: pubdecimal.Int(-2), want: "($1.00–2.00)",
			parts: []RangePart{
				{Type: PartLiteral, Value: "(", Source: intl.Shared},
				{Type: PartCurrency, Value: "$", Source: intl.Shared},
				{Type: PartInteger, Value: "1", Source: intl.StartRange},
				{Type: PartDecimal, Value: ".", Source: intl.StartRange},
				{Type: PartFraction, Value: "00", Source: intl.StartRange},
				{Type: PartLiteral, Value: "–", Source: intl.Shared},
				{Type: PartInteger, Value: "2", Source: intl.EndRange},
				{Type: PartDecimal, Value: ".", Source: intl.EndRange},
				{Type: PartFraction, Value: "00", Source: intl.EndRange},
				{Type: PartLiteral, Value: ")", Source: intl.Shared},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := New(tc.locale, tc.options)
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}
			if got := mustFormatRange(t, format, tc.start, tc.end); got != tc.want {
				t.Fatalf("FormatRange() = %q, want %q", got, tc.want)
			}
			if got, err := format.AppendFormatRange([]byte("!"), tc.start, tc.end); err != nil || string(got) != "!"+tc.want {
				t.Fatalf("AppendFormatRange() = %q, %v", got, err)
			}
			parts := mustFormatRangeToParts(t, format, tc.start, tc.end)
			if got := rangePartsText(parts); got != tc.want {
				t.Fatalf("joined FormatRangeToParts() = %q, want %q; parts=%#v", got, tc.want, parts)
			}
			if tc.parts != nil && !reflect.DeepEqual(parts, tc.parts) {
				t.Fatalf("FormatRangeToParts() = %#v, want %#v", parts, tc.parts)
			}
			seenShared := false
			for _, part := range parts {
				seenShared = seenShared || part.Source == intl.Shared
			}
			if !seenShared {
				t.Fatalf("FormatRangeToParts() has no shared affix or separator: %#v", parts)
			}
		})
	}
}

func rangePartsText(parts []RangePart) string {
	var out strings.Builder
	for _, part := range parts {
		out.WriteString(part.Value)
	}
	return out.String()
}

func numberRangeSeparator(startParts []Part, sign string) string {
	return string(appendRangeSeparator(nil, startParts, nil, sign))
}

func TestCompactRangeSignsStayWithEndpoints(t *testing.T) {
	t.Parallel()
	f, err := New("sw-u-nu-arab", Options{Notation: CompactNotation, SignDisplay: AlwaysSignDisplay})
	if err != nil {
		t.Fatal(err)
	}
	start, end := pubdecimal.Int(-1000), pubdecimal.Int(1000)
	parts := mustFormatRangeToParts(t, f, start, end)
	want := []RangePart{
		{Type: PartCompact, Value: "elfu", Source: intl.StartRange},
		{Type: PartLiteral, Value: "\u00a0", Source: intl.StartRange},
		{Type: PartLiteral, Value: "\u061c", Source: intl.StartRange},
		{Type: PartMinusSign, Value: "-", Source: intl.StartRange},
		{Type: PartInteger, Value: "١", Source: intl.StartRange},
		{Type: PartLiteral, Value: "–", Source: intl.Shared},
		{Type: PartCompact, Value: "elfu", Source: intl.EndRange},
		{Type: PartLiteral, Value: "\u00a0", Source: intl.EndRange},
		{Type: PartLiteral, Value: "\u061c", Source: intl.EndRange},
		{Type: PartPlusSign, Value: "+", Source: intl.EndRange},
		{Type: PartInteger, Value: "١", Source: intl.EndRange},
	}
	if !reflect.DeepEqual(parts, want) {
		t.Fatalf("FormatRangeToParts(-1000, 1000) = %#v, want %#v", parts, want)
	}
	text := rangePartsText(want)
	if got := mustFormatRange(t, f, start, end); got != text {
		t.Errorf("FormatRange = %q, want %q", got, text)
	}
	if got, err := f.AppendFormatRange([]byte("!"), start, end); err != nil || string(got) != "!"+text {
		t.Errorf("AppendFormatRange = %q, %v", got, err)
	}
}

func TestArabicDayRangePreservesSign(t *testing.T) {
	t.Parallel()
	f, err := New("ar", Options{Style: UnitStyle, Unit: "day", UnitDisplay: LongUnitDisplay})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.FormatInt(-1); got != "\u200e-يوم" {
		t.Errorf("FormatInt(-1) = %q", got)
	}
	if got := f.FormatInt(3); got != "3 أيام" {
		t.Errorf("FormatInt(3) = %q", got)
	}
	start, end := pubdecimal.Int(-1), pubdecimal.Int(1)
	parts := mustFormatRangeToParts(t, f, start, end)
	want := []RangePart{
		{Type: PartLiteral, Value: "\u200e", Source: intl.StartRange},
		{Type: PartMinusSign, Value: "-", Source: intl.StartRange},
		{Type: PartInteger, Value: "1", Source: intl.StartRange},
		{Type: PartLiteral, Value: " – ", Source: intl.Shared},
		{Type: PartInteger, Value: "1", Source: intl.EndRange},
		{Type: PartLiteral, Value: " ", Source: intl.Shared},
		{Type: PartUnit, Value: "يوم", Source: intl.Shared},
	}
	if !reflect.DeepEqual(parts, want) {
		t.Fatalf("FormatRangeToParts(-1, 1) = %#v, want %#v", parts, want)
	}
	text := mustFormatRange(t, f, start, end)
	if got := rangePartsText(parts); got != text {
		t.Errorf("joined parts = %q, want %q", got, text)
	}
	if got, err := f.AppendFormatRange([]byte("prefix"), start, end); err != nil || string(got) != "prefix"+text {
		t.Errorf("AppendFormatRange = %q, %v", got, err)
	}
}

func TestRangeCollapsePreservesIdentity(t *testing.T) {
	t.Parallel()

	values := [...]pubdecimal.Value{
		pubdecimal.Float(math.Inf(-1)), pubdecimal.Int(-5), pubdecimal.Int(-2),
		pubdecimal.Float(math.Copysign(0, -1)), pubdecimal.Int(0), pubdecimal.Int(1),
		pubdecimal.Int(2), pubdecimal.Int(2000), pubdecimal.Float(math.Inf(1)),
	}
	cases := []Options{
		{Style: PercentStyle},
		{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayName},
		{Style: CurrencyStyle, Currency: "USD", CurrencySign: AccountingCurrencySign},
		{Style: UnitStyle, Unit: "day", UnitDisplay: LongUnitDisplay},
		{Style: PercentStyle, Notation: CompactNotation},
		{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayCode, Notation: CompactNotation},
	}
	for _, tag := range cldrnumber.SupportedLocales() {
		separator := mustNumberSymbolsForLocale(t, tag).RangeSign
		for _, opts := range cases {
			f, err := New(tag, opts)
			if err != nil {
				t.Fatal(err)
			}
			var labels [len(values)]string
			for i, v := range values {
				labels[i] = f.Format(v)
			}
			// CollapseNumberRange must preserve distinctions visible before collapse.
			seen := make(map[string]string)
			for i, start := range values {
				for j, end := range values {
					if labels[i] == labels[j] {
						continue // Equal labels take the approximate path before collapse.
					}
					original := labels[i] + separator + labels[j]
					got := mustFormatRange(t, f, start, end)
					if previous, ok := seen[got]; ok && previous != original {
						t.Errorf("%s %s %s: %q and %q both collapse to %q", tag, opts.Style, f.ResolvedOptions().Notation, previous, original, got)
					}
					seen[got] = original
				}
			}
		}
	}
}

func TestSignedRangeDistinguishesCrossingZero(t *testing.T) {
	t.Parallel()
	for _, tag := range []string{"ro", "hr", "mk", "sk", "my"} {
		t.Run(tag, func(t *testing.T) {
			t.Parallel()
			opts := Options{Style: PercentStyle}
			start, neg, pos := pubdecimal.Float(-0.05), pubdecimal.Float(-0.02), pubdecimal.Float(0.02)
			if tag == "my" {
				opts = Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayName}
				start, neg, pos = pubdecimal.Int(-5), pubdecimal.Int(-2), pubdecimal.Int(2)
			}
			f, err := New(tag, opts)
			if err != nil {
				t.Fatal(err)
			}
			both := mustFormatRange(t, f, start, neg)
			if mixed := mustFormatRange(t, f, start, pos); both == mixed {
				t.Errorf("negative and mixed ranges both formatted as %q", both)
			}
			if got, err := f.AppendFormatRange([]byte("range "), start, neg); err != nil || string(got) != "range "+both {
				t.Errorf("AppendFormatRange = %q, %v", got, err)
			}
			parts := mustFormatRangeToParts(t, f, start, neg)
			var signs []intl.RangeSource
			for _, part := range parts {
				if part.Type == PartMinusSign {
					signs = append(signs, part.Source)
				}
			}
			if !reflect.DeepEqual(signs, []intl.RangeSource{intl.StartRange, intl.EndRange}) || rangePartsText(parts) != both {
				t.Errorf("wrong endpoint signs for %q: %#v", both, parts)
			}
		})
	}
}
