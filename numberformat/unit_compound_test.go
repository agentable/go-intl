package numberformat

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	pubdecimal "github.com/agentable/go-intl/decimal"
)

func TestCompoundUnitFormattingMatchesNative(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, locale, unit string
		display            UnitDisplay
		value              int64
		want               string
		parts              []Part
	}{
		{name: "en long", locale: "en", unit: "meter-per-second", display: LongUnitDisplay, value: 3, want: "3 meters per second", parts: []Part{{Type: PartInteger, Value: "3"}, {Type: PartLiteral, Value: " "}, {Type: PartUnit, Value: "meters per second"}}},
		{name: "en short", locale: "en", unit: "meter-per-second", display: ShortUnitDisplay, value: 3, want: "3 m/s", parts: []Part{{Type: PartInteger, Value: "3"}, {Type: PartLiteral, Value: " "}, {Type: PartUnit, Value: "m/s"}}},
		{name: "en narrow", locale: "en", unit: "meter-per-second", display: NarrowUnitDisplay, value: 3, want: "3m/s", parts: []Part{{Type: PartInteger, Value: "3"}, {Type: PartUnit, Value: "m/s"}}},
		{name: "ja direct short", locale: "ja", unit: "kilometer-per-hour", display: ShortUnitDisplay, value: 3, want: "3 km/h", parts: []Part{{Type: PartInteger, Value: "3"}, {Type: PartLiteral, Value: " "}, {Type: PartUnit, Value: "km/h"}}},
		{name: "ja direct long", locale: "ja", unit: "kilometer-per-hour", display: LongUnitDisplay, value: 3, want: "時速 3 キロメートル", parts: []Part{{Type: PartUnit, Value: "時速"}, {Type: PartLiteral, Value: " "}, {Type: PartInteger, Value: "3"}, {Type: PartLiteral, Value: " "}, {Type: PartUnit, Value: "キロメートル"}}},
		{name: "fr direct pinned CLDR", locale: "fr", unit: "liter-per-kilometer", display: LongUnitDisplay, value: 3, want: "3 litres au kilomètre", parts: []Part{{Type: PartInteger, Value: "3"}, {Type: PartLiteral, Value: " "}, {Type: PartUnit, Value: "litres au kilomètre"}}},
		{name: "en generic", locale: "en", unit: "meter-per-megabyte", display: LongUnitDisplay, value: 3, want: "3 meters per megabyte", parts: []Part{{Type: PartInteger, Value: "3"}, {Type: PartLiteral, Value: " "}, {Type: PartUnit, Value: "meters per megabyte"}}},
		{name: "ru one", locale: "ru", unit: "meter-per-second", display: LongUnitDisplay, value: 1, want: "1 метр в секунду", parts: []Part{{Type: PartInteger, Value: "1"}, {Type: PartLiteral, Value: " "}, {Type: PartUnit, Value: "метр в секунду"}}},
		{name: "ru few", locale: "ru", unit: "meter-per-second", display: LongUnitDisplay, value: 2, want: "2 метра в секунду", parts: []Part{{Type: PartInteger, Value: "2"}, {Type: PartLiteral, Value: " "}, {Type: PartUnit, Value: "метра в секунду"}}},
		{name: "ru many", locale: "ru", unit: "meter-per-second", display: LongUnitDisplay, value: 5, want: "5 метров в секунду", parts: []Part{{Type: PartInteger, Value: "5"}, {Type: PartLiteral, Value: " "}, {Type: PartUnit, Value: "метров в секунду"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			f, err := New(tc.locale, Options{
				Style:       UnitStyle,
				Unit:        tc.unit,
				UnitDisplay: tc.display,
			})
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}
			value := pubdecimal.Int(tc.value)
			gotParts := f.FormatToParts(value)
			if !reflect.DeepEqual(gotParts, tc.parts) {
				t.Errorf("FormatToParts() = %#v, want %#v", gotParts, tc.parts)
			}
			if got := f.Format(value); got != tc.want {
				t.Errorf("Format() = %q, want %q", got, tc.want)
			}
			var joined strings.Builder
			for _, part := range gotParts {
				joined.WriteString(part.Value)
			}
			if got := f.Format(value); got != joined.String() {
				t.Errorf("Format() = %q, parts join = %q", got, joined.String())
			}
			if strings.Contains(f.Format(value), "-per-") {
				t.Errorf("Format() leaked raw compound identifier: %q", f.Format(value))
			}
		})
	}
}

func TestUnitPatternsMayOmitNumericPartition(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, unit, want string
		value            int64
		parts            []Part
	}{
		{name: "simple one", unit: "degree", value: 1, want: "درجة", parts: []Part{{Type: PartUnit, Value: "درجة"}}},
		{name: "simple two", unit: "degree", value: 2, want: "درجتان", parts: []Part{{Type: PartUnit, Value: "درجتان"}}},
		{name: "specialized compound one", unit: "degree-per-second", value: 1, want: "درجة في الثانية", parts: []Part{{Type: PartUnit, Value: "درجة في الثانية"}}},
		{name: "generic compound two", unit: "degree-per-megabyte", value: 2, want: "درجتان لكل ميغابايت", parts: []Part{{Type: PartUnit, Value: "درجتان لكل ميغابايت"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			f, err := New("ar", Options{
				Style:       UnitStyle,
				Unit:        tc.unit,
				UnitDisplay: LongUnitDisplay,
			})
			if err != nil {
				t.Fatal(err)
			}
			value := pubdecimal.Int(tc.value)
			if got := f.Format(value); got != tc.want {
				t.Errorf("Format() = %q, want %q", got, tc.want)
			}
			if got := f.FormatToParts(value); !reflect.DeepEqual(got, tc.parts) {
				t.Errorf("FormatToParts() = %#v, want %#v", got, tc.parts)
			}
		})
	}
}

func TestUnitPatternPreservesRoundedQuantity(t *testing.T) {
	t.Parallel()

	degree := Options{Unit: "degree", UnitDisplay: LongUnitDisplay}

	zero := Part{Type: PartInteger, Value: "0"}
	point := Part{Type: PartDecimal, Value: "."}
	five := Part{Type: PartFraction, Value: "5"}
	space := Part{Type: PartLiteral, Value: " "}
	mark := Part{Type: PartLiteral, Value: "\u200e"}
	degrees := Part{Type: PartUnit, Value: "מעלות"}
	oneDegree := Part{Type: PartUnit, Value: "מעלה אחת"}
	checkUnitOutput(t, "he", degree, pubdecimal.Float(0.5), zero, point, five, space, degrees)
	checkUnitOutput(t, "he", Options{Unit: "degree-per-day", UnitDisplay: LongUnitDisplay}, pubdecimal.Float(-0.5),
		mark, Part{Type: PartMinusSign, Value: "-"}, zero, point, five, space, Part{Type: PartUnit, Value: "מעלות/יום"})
	padded := degree
	padded.MinimumFractionDigits = new(1)
	checkUnitOutput(t, "he", padded, pubdecimal.Int(0),
		zero, point, Part{Type: PartFraction, Value: "0"}, space, degrees)
	scientific := degree
	scientific.Notation = ScientificNotation
	checkUnitOutput(t, "he", scientific, pubdecimal.Float(0.01),
		Part{Type: PartInteger, Value: "1"}, Part{Type: PartExponentSeparator, Value: "E"},
		mark, Part{Type: PartExponentMinusSign, Value: "-"}, Part{Type: PartExponentInteger, Value: "2"}, space, degrees)
	rounded := degree
	rounded.MaximumFractionDigits = new(0)
	checkUnitOutput(t, "he", rounded, pubdecimal.Float(0.5), oneDegree)
	checkUnitOutput(t, "he", degree, pubdecimal.Int(1), oneDegree)
	checkUnitOutput(t, "he", degree, pubdecimal.Int(2), Part{Type: PartUnit, Value: "שתי מעלות"})
	checkUnitOutput(t, "da", Options{Unit: "mile-per-gallon", UnitDisplay: LongUnitDisplay}, pubdecimal.Float(1.5),
		Part{Type: PartInteger, Value: "1"}, Part{Type: PartDecimal, Value: ","}, five, space, Part{Type: PartUnit, Value: "mil pr. gallon"})
}

func TestUnitDirectionMarksAreLiteral(t *testing.T) {
	t.Parallel()

	compact := Options{Unit: "day", UnitDisplay: LongUnitDisplay, Notation: CompactNotation}
	want := []Part{{Type: PartInteger, Value: "1"}, {Type: PartCompact, Value: "K"}, {Type: PartLiteral, Value: "\u200f "}, {Type: PartUnit, Value: "ימים"}}
	checkUnitOutput(t, "he", compact, pubdecimal.Int(1000), want...)
	negative := []Part{{Type: PartLiteral, Value: "\u200e"}, {Type: PartMinusSign, Value: "-"}}
	checkUnitOutput(t, "he", compact, pubdecimal.Int(-1000), slices.Concat(negative, want)...)

	checkUnitOutput(t, "fa", Options{Unit: "kilometer-per-hour"}, pubdecimal.Int(-3),
		Part{Type: PartLiteral, Value: "\u200e"}, Part{Type: PartMinusSign, Value: "−"},
		Part{Type: PartInteger, Value: "۳"}, Part{Type: PartLiteral, Value: "\u200e "}, Part{Type: PartUnit, Value: "km/h"})
	checkUnitOutput(t, "he", Options{Unit: "petabyte", UnitDisplay: NarrowUnitDisplay}, pubdecimal.Int(3),
		Part{Type: PartUnit, Value: "PB"}, Part{Type: PartLiteral, Value: "\u200f"}, Part{Type: PartInteger, Value: "3"})
	checkUnitOutput(t, "ur", Options{Unit: "celsius"}, pubdecimal.Int(3),
		Part{Type: PartInteger, Value: "3"}, Part{Type: PartLiteral, Value: "\u200e"}, Part{Type: PartUnit, Value: "°C"})
}

func TestSimpleUnitKeepsDisplayPhraseInOnePart(t *testing.T) {
	t.Parallel()

	f, err := New("en", Options{
		Style:       UnitStyle,
		Unit:        "fluid-ounce",
		UnitDisplay: LongUnitDisplay,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []Part{
		{Type: PartInteger, Value: "3"},
		{Type: PartLiteral, Value: " "},
		{Type: PartUnit, Value: "fluid ounces"},
	}
	if got := f.FormatToParts(pubdecimal.Int(3)); !reflect.DeepEqual(got, want) {
		t.Errorf("FormatToParts() = %#v, want %#v", got, want)
	}
}

func checkUnitOutput(t *testing.T, tag string, opts Options, value pubdecimal.Value, want ...Part) {
	t.Helper()
	opts.Style = UnitStyle
	f, err := New(tag, opts)
	if err != nil {
		t.Fatal(err)
	}
	text := partsText(want)
	if got := f.Format(value); got != text {
		t.Errorf("%s Format(%v) = %q, want %q", tag, value, got, text)
	}
	if got := string(f.AppendFormat([]byte("n="), value)); got != "n="+text {
		t.Errorf("%s AppendFormat(%v) = %q, want %q", tag, value, got, "n="+text)
	}
	if got := f.FormatToParts(value); !reflect.DeepEqual(got, want) {
		t.Errorf("%s FormatToParts(%v) = %#v, want %#v", tag, value, got, want)
	}
}
