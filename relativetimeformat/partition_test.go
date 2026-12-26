package relativetimeformat

import (
	"math"
	"strings"
	"testing"
)

func TestFormatAmountPlaceholders(t *testing.T) {
	t.Parallel()
	f, err := New("en-US", Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ pattern, want string }{
		{"a few days", "a few days"},
		{"{0} days ({0})", "1,234.5 days (1,234.5)"},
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
		if err != nil || got != tc.want {
			t.Fatalf("Format with %q = %q, %v, want %q", tc.pattern, got, err, tc.want)
		}
		parts, err := f.FormatToParts(1234.5, Day)
		if err != nil || partsText(parts) != got {
			t.Fatalf("FormatToParts with %q = %#v, %v, want text %q", tc.pattern, parts, err, got)
		}
	}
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
