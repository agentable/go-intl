package relativetimeformat

import (
	"math"
	"slices"
	"strings"
	"sync"
	"testing"

	ecma402nf "github.com/agentable/go-intl/internal/ecma402/numberformat"
	"github.com/agentable/go-intl/internal/testprocess"
)

func TestEmbeddedNumberLiteralCarriesUnit(t *testing.T) {
	t.Parallel()

	pat, err := compilePattern("in {0} days")
	if err != nil {
		t.Fatal(err)
	}
	got := patternParts(pat, Day, []ecma402nf.Part{
		{Type: "literal", Value: "\u200e"},
		{Type: "integer", Value: "1"},
	})
	want := []Part{
		{PartLiteral, "in ", ""}, {PartLiteral, "\u200e", Day},
		{PartInteger, "1", Day}, {PartLiteral, " days", ""},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("patternParts = %#v, want %#v", got, want)
	}
}

func TestFormatAmountPlaceholders(t *testing.T) {
	t.Parallel()
	f, err := New("en-US", Options{})
	if err != nil {
		t.Fatal(err)
	}
	number := []Part{
		{Type: PartInteger, Value: "1", Unit: Day},
		{Type: PartGroup, Value: ",", Unit: Day},
		{Type: PartInteger, Value: "234", Unit: Day},
		{Type: PartDecimal, Value: ".", Unit: Day},
		{Type: PartFraction, Value: "5", Unit: Day},
	}
	for _, tc := range []struct {
		pattern string
		parts   []Part
	}{
		{"a few days", []Part{{Type: PartLiteral, Value: "a few days"}}},
		{"{0} days ({0})", slices.Concat(number, []Part{{Type: PartLiteral, Value: " days ("}},
			number, []Part{{Type: PartLiteral, Value: ")"}})},
	} {
		patterns, err := compilePatternSet(map[string]string{"other": tc.pattern})
		if err != nil {
			t.Fatal(err)
		}
		_, dayIdx, _ := singularUnit(Day)
		fields := *f.fields
		fields[dayIdx] = compiledField{future: patterns}
		f.fields = &fields
		got, err := f.Format(1234.5, Day)
		if want := partsText(tc.parts); err != nil || got != want {
			t.Fatalf("Format with %q = %q, %v, want %q", tc.pattern, got, err, want)
		}
		parts, err := f.FormatToParts(1234.5, "days")
		if err != nil || !slices.Equal(parts, tc.parts) {
			t.Fatalf("FormatToParts with %q = %#v, %v, want %#v", tc.pattern, parts, err, tc.parts)
		}
	}
}

func TestArabicDayParts(t *testing.T) {
	t.Parallel()

	f, err := New("ar-EG", Options{})
	if err != nil {
		t.Fatal(err)
	}
	assertDayParts(t, f, 2, []Part{{PartLiteral, "خلال يومين", ""}})
	assertDayParts(t, f, -2, []Part{{PartLiteral, "قبل يومين", ""}})
	assertDayParts(t, f, 3, []Part{
		{PartLiteral, "خلال ", ""}, {PartInteger, "٣", Day}, {PartLiteral, " أيام", ""},
	})
	assertDayParts(t, f, 11, []Part{
		{PartLiteral, "خلال ", ""}, {PartInteger, "١١", Day}, {PartLiteral, " يومًا", ""},
	})
	assertDayParts(t, f, 3.5, []Part{
		{PartLiteral, "خلال ", ""}, {PartInteger, "٣", Day}, {PartDecimal, "٫", Day},
		{PartFraction, "٥", Day}, {PartLiteral, " يوم", ""},
	})
}

func TestArabicAutoDayRounding(t *testing.T) {
	t.Parallel()
	f, err := New("ar-EG", Options{Numeric: NumericAuto})
	if err != nil {
		t.Fatal(err)
	}
	assertDayParts(t, f, 2, []Part{{PartLiteral, "بعد الغد", ""}})
	assertDayParts(t, f, 1.9995, []Part{{PartLiteral, "خلال يومين", ""}})
	assertDayParts(t, f, -1.9996, []Part{{PartLiteral, "قبل يومين", ""}})
	assertDayParts(t, f, 1.9994, []Part{
		{PartLiteral, "خلال ", ""}, {PartInteger, "١", Day}, {PartDecimal, "٫", Day},
		{PartFraction, "٩٩٩", Day}, {PartLiteral, " يوم", ""},
	})
	assertDayParts(t, f, -0.0004, []Part{{PartLiteral, "قبل ", ""}, {PartInteger, "٠", Day}, {PartLiteral, " يوم", ""}})
	assertDayParts(t, f, math.Copysign(0, -1), []Part{{PartLiteral, "اليوم", ""}})
}

func TestConcurrentFirstConstruction(t *testing.T) {
	t.Parallel()
	if !testprocess.RunInFreshProcess(t, "GO_INTL_RELATIVE_TIME_CONSTRUCTION") {
		return
	}

	// Start with an empty pattern cache. Only locale and style are shared.
	var ready, done sync.WaitGroup
	start := make(chan struct{})
	for _, tc := range []struct {
		system, one, three, separator, five string
	}{
		{"latn", "1", "3", ".", "5"},
		{"arab", "١", "٣", "٫", "٥"},
	} {
		fraction := []Part{
			{PartLiteral, "in ", ""}, {PartInteger, tc.three, Day}, {PartDecimal, tc.separator, Day},
			{PartFraction, tc.five, Day}, {PartLiteral, " days", ""},
		}
		for _, numeric := range []Numeric{NumericAlways, NumericAuto} {
			opts := Options{NumberingSystem: tc.system, Numeric: numeric}
			want := []Part{{PartInteger, tc.one, Day}, {PartLiteral, " day ago", ""}}
			if numeric == NumericAuto {
				want = []Part{{PartLiteral, "yesterday", ""}}
			}
			for range 8 {
				ready.Add(1)
				done.Go(func() {
					ready.Done()
					<-start
					f, err := New("en", opts)
					if err != nil {
						t.Error(err)
						return
					}
					assertDayParts(t, f, -1, want)
					first := assertDayParts(t, f, 3.5, fraction)
					second := assertDayParts(t, f, 3.5, fraction)
					clear(first)
					if !slices.Equal(second, fraction) {
						t.Errorf("%+v: clearing first result changed second to %v", opts, second)
					}
				})
			}
		}
	}
	ready.Wait()
	close(start)
	done.Wait()
}

func TestNumericAutoDayNeighbors(t *testing.T) {
	t.Parallel()

	f, err := New("en-US", Options{Numeric: NumericAuto})
	if err != nil {
		t.Fatal(err)
	}
	assertDayParts(t, f, math.Copysign(0, -1), []Part{{PartLiteral, "today", ""}})
	assertDayParts(t, f, -math.SmallestNonzeroFloat64, []Part{
		{PartInteger, "0", Day}, {PartLiteral, " days ago", ""},
	})
	assertDayParts(t, f, math.SmallestNonzeroFloat64, []Part{
		{PartLiteral, "in ", ""}, {PartInteger, "0", Day}, {PartLiteral, " days", ""},
	})
	assertDayParts(t, f, math.Nextafter(1, 2), []Part{
		{PartLiteral, "in ", ""}, {PartInteger, "1", Day}, {PartLiteral, " day", ""},
	})
}

func TestMaximumFiniteDayParts(t *testing.T) {
	t.Parallel()

	f, err := New("hi-IN-u-nu-deva", Options{})
	if err != nil {
		t.Fatal(err)
	}
	// The shortest decimal is 17976931348623157 followed by 292 zeros.
	// Indian grouping leaves three digits in the final group.
	var want []Part
	for digits := range strings.SplitSeq("१७,९७,६९,३१,३४,८६,२३,१५,७०"+strings.Repeat(",००", 144), ",") {
		want = append(want, Part{PartInteger, digits, Day}, Part{PartGroup, ",", Day})
	}
	want = append(want, Part{PartInteger, "०००", Day}, Part{PartLiteral, " दिन में", ""})
	got := assertDayParts(t, f, math.MaxFloat64, want)
	if _, err := f.FormatToParts(1, Day); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, want) {
		t.Error("a later call changed the maximum finite day parts")
	}
}

func assertDayParts(t *testing.T, f *RelativeTimeFormat, value float64, want []Part) []Part {
	t.Helper()
	text := partsText(want)
	if got, err := f.Format(value, "days"); err != nil || got != text {
		t.Errorf("Format(%v, days) = %q, %v, want %q", value, got, err, text)
	}
	if got, err := f.AppendFormat([]byte(">"), value, Day); err != nil || string(got) != ">"+text {
		t.Errorf("AppendFormat(%v, day) = %q, %v, want %q", value, got, err, ">"+text)
	}
	got, err := f.FormatToParts(value, "days")
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("FormatToParts(%v, days) = %#v, %v, want %#v", value, got, err, want)
	}
	return got
}

func TestFormatProjectsPartition(t *testing.T) {
	t.Parallel()
	for _, loc := range []string{"ar", "ru", "pl", "en"} {
		for _, numeric := range []Numeric{NumericAlways, NumericAuto} {
			t.Run(loc+"/"+string(numeric), func(t *testing.T) {
				t.Parallel()
				f, err := New(loc, Options{Numeric: numeric})
				if err != nil {
					t.Fatal(err)
				}
				for _, value := range []float64{math.Copysign(0, -1), 0, -1, 1, 2, 5, 1.5, -1234.5} {
					for _, unit := range []Unit{Day, Unit("days"), Month, Second} {
						got, err := f.Format(value, unit)
						if err != nil {
							t.Fatal(err)
						}
						parts, err := f.FormatToParts(value, unit)
						if err != nil {
							t.Fatal(err)
						}
						var text strings.Builder
						for _, part := range parts {
							text.WriteString(part.Value)
						}
						if got != text.String() {
							t.Fatalf("Format(%v,%s)=%q, parts=%#v", value, unit, got, parts)
						}
					}
				}
			})
		}
	}
}
