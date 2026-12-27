package durationformat

import (
	"slices"
	"testing"
)

func TestSpanishDurationParts(t *testing.T) {
	t.Parallel()

	pair := Duration{Days: 1, Hours: 2}
	list := Duration{Days: 1, Hours: 2, Minutes: 3, Seconds: 4}
	for _, tc := range []struct {
		style Style
		value Duration
		want  string
	}{
		{LongStyle, pair, "1 día y 2 horas"},
		{ShortStyle, pair, "1 d y 2 h"},
		{LongStyle, list, "1 día, 2 horas, 3 minutos y 4 segundos"},
		{ShortStyle, list, "1 d, 2 h, 3 min, 4 s"},
		{DigitalStyle, list, "1 d y 2:03:04"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			t.Parallel()
			f, err := New("es", Options{Style: tc.style})
			if err != nil {
				t.Fatal(err)
			}
			if got, err := f.Format(tc.value); err != nil || got != tc.want {
				t.Fatalf("Format() = %q, %v, want %q", got, err, tc.want)
			}
			if got, err := f.AppendFormat([]byte("+"), tc.value); err != nil || string(got) != "+"+tc.want {
				t.Fatalf("AppendFormat() = %q, %v, want %q", got, err, "+"+tc.want)
			}
			parts, err := f.FormatToParts(tc.value)
			if err != nil || durationPartsText(parts) != tc.want {
				t.Fatalf("FormatToParts() = %v, %v, want %q", parts, err, tc.want)
			}
			units := []Unit{Day, Hour, Minute, Second}
			var unit Unit
			for _, part := range parts {
				if part.Type == PartInteger {
					if len(units) == 0 {
						t.Fatalf("extra integer in %v", parts)
					}
					unit, units = units[0], units[1:]
				}
				if part.Type == PartLiteral && part.Value != " " {
					unit = ""
				}
				if part.Unit != unit {
					t.Errorf("part %q has unit %q, want %q", part.Value, part.Unit, unit)
				}
			}

			want := slices.Clone(parts)
			clear(parts)
			if got, err := f.FormatToParts(tc.value); err != nil || !slices.Equal(got, want) {
				t.Errorf("after clearing previous parts got %v, %v, want %v", got, err, want)
			}
		})
	}
}

func TestFormatToPartsTypedConstants(t *testing.T) {
	t.Parallel()
	df, err := New("en", Options{
		Hours:   LongUnitStyle,
		Minutes: LongUnitStyle,
	})
	if err != nil {
		t.Fatalf("New err = %v", err)
	}
	parts, err := df.FormatToParts(Duration{Hours: 1, Minutes: 30})
	if err != nil {
		t.Fatalf("FormatToParts err = %v", err)
	}
	seenUnit, seenInteger := false, false
	for _, part := range parts {
		switch part.Type {
		case PartLiteral, PartInteger, PartGroup, PartDecimal, PartFraction,
			PartPlusSign, PartMinusSign, PartInfinity, PartNaN, PartUnit:
			if part.Type == PartUnit {
				seenUnit = true
			}
			if part.Type == PartInteger {
				seenInteger = true
			}
		default:
			t.Fatalf("unexpected PartType %q in parts: %+v", part.Type, parts)
		}
	}
	if !seenUnit {
		t.Fatalf("expected at least one PartUnit in parts: %+v", parts)
	}
	if !seenInteger {
		t.Fatalf("expected at least one PartInteger in parts: %+v", parts)
	}
}
