package durationformat

import (
	"slices"
	"testing"
)

func TestDurationUnitAffixes(t *testing.T) {
	t.Parallel()

	d := Duration{Seconds: -2, Nanoseconds: -1}
	for _, tc := range []struct {
		tag   string
		style Style
		parts []Part
	}{
		{"si", LongStyle, []Part{
			{PartUnit, "තත්පර", Second}, {PartLiteral, " ", Second},
			{PartMinusSign, "-", Second}, {PartInteger, "2", Second},
			{PartDecimal, ".", Second}, {PartFraction, "000", Second},
		}},
		{"fr", LongStyle, []Part{
			{PartMinusSign, "-", Second}, {PartInteger, "2", Second},
			{PartDecimal, ",", Second}, {PartFraction, "000", Second},
			{PartLiteral, "\u00a0", Second}, {PartUnit, "secondes", Second},
		}},
		{"fr", ShortStyle, []Part{
			{PartMinusSign, "-", Second}, {PartInteger, "2", Second},
			{PartDecimal, ",", Second}, {PartFraction, "000", Second},
			{PartLiteral, "\u202f", Second}, {PartUnit, "s", Second},
		}},
		{"ar-EG", LongStyle, []Part{
			{PartLiteral, "\u061c", Second}, {PartMinusSign, "-", Second}, {PartUnit, "ثانيتان", Second},
		}},
	} {
		t.Run(tc.tag+"/"+string(tc.style), func(t *testing.T) {
			t.Parallel()
			f, err := New(tc.tag, Options{Style: tc.style, Milliseconds: NumericUnitStyle, FractionalDigits: new(3)})
			if err != nil {
				t.Fatal(err)
			}
			if got, err := f.FormatToParts(d); err != nil || !slices.Equal(got, tc.parts) {
				t.Errorf("FormatToParts() = %q, %v, want %q", got, err, tc.parts)
			}
			want := ">" + durationPartsText(tc.parts)
			if got, err := f.AppendFormat([]byte(">"), d); err != nil || string(got) != want {
				t.Errorf("AppendFormat() = %q, %v, want %q", got, err, want)
			}
		})
	}
}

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

func TestDigitalMinutesBeforeTruncatedSeconds(t *testing.T) {
	t.Parallel()
	f, err := New("en", Options{
		Style: DigitalStyle, MinutesDisplay: AutoDisplay, SecondsDisplay: AutoDisplay, FractionalDigits: new(0),
	})
	if err != nil {
		t.Fatal(err)
	}
	hour := []Part{{PartMinusSign, "-", Hour}, {PartInteger, "1", Hour}}
	zeroHour := []Part{{PartMinusSign, "-", Hour}, {PartInteger, "0", Hour}}
	dayHour := []Part{
		{PartMinusSign, "-", Day}, {PartInteger, "1", Day}, {PartLiteral, " ", Day}, {PartUnit, "day", Day},
		{PartLiteral, ", ", ""}, {PartInteger, "1", Hour},
	}
	tail := []Part{{PartLiteral, ":", ""}, {PartInteger, "00", Minute}, {PartLiteral, ":", ""}, {PartInteger, "00", Second}}
	for _, tc := range []struct {
		d     Duration
		want  string
		parts []Part
	}{
		{Duration{Hours: -1, Nanoseconds: -1}, "-1:00:00", slices.Concat(hour, tail)},
		{Duration{Nanoseconds: -1}, "-0:00:00", slices.Concat(zeroHour, tail)},
		{Duration{Hours: -1}, "-1", hour},
		{Duration{Days: -1, Hours: -1, Nanoseconds: -1}, "-1 day, 1:00:00", slices.Concat(dayHour, tail)},
	} {
		if got, err := f.Format(tc.d); err != nil || got != tc.want {
			t.Errorf("Format(%+v) = %q, %v, want %q", tc.d, got, err, tc.want)
		}
		if got, err := f.FormatToParts(tc.d); err != nil || !slices.Equal(got, tc.parts) {
			t.Errorf("FormatToParts(%+v) = %v, %v, want %v", tc.d, got, err, tc.parts)
		}
	}
}
