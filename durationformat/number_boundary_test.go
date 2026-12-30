package durationformat

import (
	"errors"
	"math"
	"reflect"
	"testing"
	"time"

	intl "github.com/agentable/go-intl"
)

func TestDurationFormatPreservesIntegralNumberBoundaries(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{Style: DigitalStyle})
	if err != nil {
		t.Fatalf("New(en, digital) error = %v", err)
	}

	tests := []struct {
		name        string
		nanoseconds int64
		want        string
	}{
		{name: "2^53-1", nanoseconds: (1 << 53) - 1, want: "0:00:9007199.254740991"},
		{name: "2^53", nanoseconds: 1 << 53, want: "0:00:9007199.254740992"},
		{name: "2^53+2", nanoseconds: (1 << 53) + 2, want: "0:00:9007199.254740994"},
		{name: "MaxInt64", nanoseconds: math.MaxInt64, want: "0:00:9223372036.854775807"},
		{name: "MinInt64", nanoseconds: math.MinInt64, want: "-0:00:9223372036.854775808"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := format.Format(Duration{Nanoseconds: tc.nanoseconds})
			if err != nil {
				t.Fatalf("Format(nanoseconds=%d) error = %v", tc.nanoseconds, err)
			}
			if got != tc.want {
				t.Fatalf("Format(nanoseconds=%d) = %q, want %q", tc.nanoseconds, got, tc.want)
			}
			parts, err := format.FormatToParts(Duration{Nanoseconds: tc.nanoseconds})
			if err != nil {
				t.Fatalf("FormatToParts(nanoseconds=%d) error = %v", tc.nanoseconds, err)
			}
			if joined := durationPartsText(parts); joined != got {
				t.Fatalf("joined FormatToParts(nanoseconds=%d) = %q, want Format() %q", tc.nanoseconds, joined, got)
			}
		})
	}
}

func TestDurationFormatFromStd(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{Style: DigitalStyle})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		d    time.Duration
		want string
	}{
		{"zero", 0, "0:00:00"},
		{"positive", 2*time.Hour + 3*time.Minute + 4*time.Second + 5*time.Millisecond + 6*time.Microsecond + 7*time.Nanosecond, "2:03:04.005006007"},
		{"negative", -(1*time.Hour + 30*time.Minute + 500*time.Millisecond), "-1:30:00.5"},
		{"min int64", time.Duration(math.MinInt64), "-2562047:47:16.854775808"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := format.Format(FromStd(tc.d))
			if err != nil {
				t.Fatalf("Format(FromStd(%v)) error = %v", tc.d, err)
			}
			if got != tc.want {
				t.Fatalf("Format(FromStd(%v)) = %q, want %q", tc.d, got, tc.want)
			}
		})
	}
}

func TestDurationFormatSubsecondMathValueWitnesses(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{Style: DigitalStyle})
	if err != nil {
		t.Fatalf("New(en-US, digital) error = %v", err)
	}

	tests := []struct {
		name     string
		duration Duration
		want     string
	}{
		{name: "milliseconds", duration: Duration{Seconds: 2, Milliseconds: 712}, want: "0:00:02.712"},
		{name: "first millisecond beyond int64 nanoseconds", duration: Duration{Milliseconds: 9_223_372_036_855}, want: "0:00:9223372036.855"},
		{name: "next millisecond beyond int64 nanoseconds", duration: Duration{Milliseconds: 9_223_372_036_856}, want: "0:00:9223372036.856"},
		{name: "seconds nanoseconds", duration: Duration{Seconds: 17_179_869_194, Nanoseconds: 712}, want: "0:00:17179869194.000000712"},
		{name: "seconds microseconds", duration: Duration{Seconds: 17_179_869_194, Microseconds: 712}, want: "0:00:17179869194.000712"},
		{name: "seconds milliseconds", duration: Duration{Seconds: 17_179_869_194, Milliseconds: 712}, want: "0:00:17179869194.712"},
		{name: "nanoseconds", duration: Duration{Nanoseconds: 17_179_869_194_712}, want: "0:00:17179.869194712"},
		{name: "unsafe nanoseconds", duration: Duration{Nanoseconds: 9_007_199_254_740_992}, want: "0:00:9007199.254740992"},
		{name: "unsafe seconds", duration: Duration{Seconds: 9_007_199_254_740_991, Nanoseconds: 712}, want: "0:00:9007199254740991.000000712"},
		{name: "microseconds into milliseconds", duration: Duration{Milliseconds: 2, Microseconds: 712}, want: "0:00:00.002712"},
		{name: "milliseconds nanoseconds", duration: Duration{Milliseconds: 17_179_869_194, Nanoseconds: 712}, want: "0:00:17179869.194000712"},
		{name: "milliseconds microseconds", duration: Duration{Milliseconds: 17_179_869_194, Microseconds: 712}, want: "0:00:17179869.194712"},
		{name: "microseconds nanoseconds", duration: Duration{Microseconds: 17_179_869_194, Nanoseconds: 712}, want: "0:00:17179.869194712"},
		{name: "negative milliseconds", duration: Duration{Seconds: -2, Milliseconds: -712}, want: "-0:00:02.712"},
		{name: "negative seconds nanoseconds", duration: Duration{Seconds: -17_179_869_194, Nanoseconds: -712}, want: "-0:00:17179869194.000000712"},
		{name: "negative seconds microseconds", duration: Duration{Seconds: -17_179_869_194, Microseconds: -712}, want: "-0:00:17179869194.000712"},
		{name: "negative seconds milliseconds", duration: Duration{Seconds: -17_179_869_194, Milliseconds: -712}, want: "-0:00:17179869194.712"},
		{name: "negative microseconds into milliseconds", duration: Duration{Milliseconds: -2, Microseconds: -712}, want: "-0:00:00.002712"},
		{name: "negative milliseconds nanoseconds", duration: Duration{Milliseconds: -17_179_869_194, Nanoseconds: -712}, want: "-0:00:17179869.194000712"},
		{name: "negative milliseconds microseconds", duration: Duration{Milliseconds: -17_179_869_194, Microseconds: -712}, want: "-0:00:17179869.194712"},
		{name: "negative microseconds nanoseconds", duration: Duration{Microseconds: -17_179_869_194, Nanoseconds: -712}, want: "-0:00:17179.869194712"},
		{name: "negative nanoseconds", duration: Duration{Nanoseconds: -17_179_869_194_712}, want: "-0:00:17179.869194712"},
		{name: "negative unsafe nanoseconds", duration: Duration{Nanoseconds: -9_007_199_254_740_992}, want: "-0:00:9007199.254740992"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := format.Format(tc.duration)
			if err != nil {
				t.Fatalf("Format(%#v) error = %v", tc.duration, err)
			}
			if got != tc.want {
				t.Fatalf("Format(%#v) = %q, want %q", tc.duration, got, tc.want)
			}
		})
	}
}

func TestDurationFormatRejectsNormalizedSecondsLimit(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{Style: DigitalStyle})
	if err != nil {
		t.Fatalf("New(en, digital) error = %v", err)
	}

	_, err = format.Format(Duration{Seconds: 1 << 53, Nanoseconds: 712})
	if err == nil {
		t.Fatal("Format(seconds=2^53) error = nil, want invalid value")
	}
	assertDurationInvalidValue(t, err, "duration", "normalized seconds", "en", expectedDurationNormalizedSeconds)
}

func TestDurationFormatNanosecondCarry(t *testing.T) {
	t.Parallel()
	f, err := New("en", Options{Style: DigitalStyle})
	if err != nil {
		t.Fatal(err)
	}
	for _, sign := range []int64{1, -1} {
		for _, tc := range []struct {
			d    Duration
			want string
		}{
			{Duration{Seconds: sign * (1<<53 - 1), Milliseconds: sign * 999, Microseconds: sign * 999, Nanoseconds: sign * 999}, "0:00:9007199254740991.999999999"},
			{Duration{Days: sign * 104_249_991_374, Hours: sign * 7, Minutes: sign * 36, Seconds: sign * 31, Nanoseconds: sign * 999_999_999}, "104,249,991,374 days, 7:36:31.999999999"},
		} {
			d, want := tc.d, tc.want
			if sign < 0 {
				want = "-" + want
			}
			if got, err := f.Format(d); err != nil || got != want {
				t.Errorf("Format(%+v) = %q, %v, want %q", d, got, err, want)
			}
			if got, err := f.AppendFormat([]byte("+"), d); err != nil || string(got) != "+"+want {
				t.Errorf("AppendFormat(%+v) = %q, %v, want %q", d, got, err, "+"+want)
			}
			parts, err := f.FormatToParts(d)
			fraction := Part{Type: PartFraction, Value: "999999999", Unit: Second}
			if err != nil || durationPartsText(parts) != want || parts[len(parts)-1] != fraction {
				t.Errorf("FormatToParts(%+v) = %v, %v, want %q ending in %v", d, parts, err, want, fraction)
			}

			for range 2 {
				d.Nanoseconds += sign
				if got, err := f.Format(d); !errors.Is(err, intl.ErrInvalidValue) || got != "" {
					t.Errorf("Format(%+v) = %q, %v, want empty text and ErrInvalidValue", d, got, err)
				}
				if got, err := f.AppendFormat([]byte("+"), d); !errors.Is(err, intl.ErrInvalidValue) || string(got) != "+" {
					t.Errorf("AppendFormat(%+v) = %q, %v, want unchanged prefix and ErrInvalidValue", d, got, err)
				}
				if got, err := f.FormatToParts(d); !errors.Is(err, intl.ErrInvalidValue) || got != nil {
					t.Errorf("FormatToParts(%+v) = %v, %v, want nil and ErrInvalidValue", d, got, err)
				}
			}
		}
	}
}

func TestDurationLowWordCarry(t *testing.T) {
	t.Parallel()
	f, err := New("en", Options{Style: DigitalStyle})
	if err != nil {
		t.Fatal(err)
	}
	// 2^64 nanoseconds and its immediate neighbors straddle an addition carry.
	for _, tc := range []struct {
		ns       int64
		fraction string
	}{{615, "709551615"}, {616, "709551616"}, {617, "709551617"}} {
		for _, sign := range []int64{1, -1} {
			d := Duration{Seconds: sign * 18_446_744_073, Milliseconds: sign * 709, Microseconds: sign * 551, Nanoseconds: sign * tc.ns}
			want := "0:00:18446744073." + tc.fraction
			if sign < 0 {
				want = "-" + want
			}
			if got, err := f.AppendFormat([]byte(">"), d); err != nil || string(got) != ">"+want {
				t.Errorf("AppendFormat(%+v) = %q, %v, want >%s", d, got, err, want)
			}
			parts, err := f.FormatToParts(d)
			if err != nil || durationPartsText(parts) != want || parts[len(parts)-1] != (Part{Type: PartFraction, Value: tc.fraction, Unit: Second}) {
				t.Errorf("FormatToParts(%+v) = %v, %v, want %q", d, parts, err, want)
			}
		}
	}
}

func TestDurationFormatPreservesExactValuesAcrossUnitStyles(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		options  Options
		duration Duration
		want     string
		wantPart []Part
	}{
		{
			name:     "group only days in a digital duration",
			options:  Options{Style: DigitalStyle},
			duration: Duration{Days: -1234567, Hours: -1234, Minutes: -1234567, Seconds: -12345678},
			want:     "-1,234,567 days, 1234:1234567:12345678",
			wantPart: []Part{
				{Type: PartMinusSign, Value: "-", Unit: Day}, {Type: PartInteger, Value: "1", Unit: Day},
				{Type: PartGroup, Value: ",", Unit: Day}, {Type: PartInteger, Value: "234", Unit: Day},
				{Type: PartGroup, Value: ",", Unit: Day}, {Type: PartInteger, Value: "567", Unit: Day},
				{Type: PartLiteral, Value: " ", Unit: Day}, {Type: PartUnit, Value: "days", Unit: Day},
				{Type: PartLiteral, Value: ", "}, {Type: PartInteger, Value: "1234", Unit: Hour},
				{Type: PartLiteral, Value: ":"}, {Type: PartInteger, Value: "1234567", Unit: Minute},
				{Type: PartLiteral, Value: ":"}, {Type: PartInteger, Value: "12345678", Unit: Second},
			},
		},
		{
			name:     "wide negative year",
			options:  Options{Style: LongStyle},
			duration: Duration{Years: -4_294_967_295},
			want:     "-4,294,967,295 years",
			wantPart: []Part{{Type: PartMinusSign, Value: "-", Unit: Year}, {Type: PartInteger, Value: "4", Unit: Year}, {Type: PartGroup, Value: ",", Unit: Year}, {Type: PartInteger, Value: "294", Unit: Year}, {Type: PartGroup, Value: ",", Unit: Year}, {Type: PartInteger, Value: "967", Unit: Year}, {Type: PartGroup, Value: ",", Unit: Year}, {Type: PartInteger, Value: "295", Unit: Year}, {Type: PartLiteral, Value: " ", Unit: Year}, {Type: PartUnit, Value: "years", Unit: Year}},
		},
		{
			name: "fractional seconds include nanoseconds",
			options: Options{
				Style:        NarrowStyle,
				Milliseconds: NumericUnitStyle,
			},
			duration: Duration{Seconds: -1, Nanoseconds: -2},
			want:     "-1.000000002s",
			wantPart: []Part{{Type: PartMinusSign, Value: "-", Unit: Second}, {Type: PartInteger, Value: "1", Unit: Second}, {Type: PartDecimal, Value: ".", Unit: Second}, {Type: PartFraction, Value: "000000002", Unit: Second}, {Type: PartUnit, Value: "s", Unit: Second}},
		},
		{
			name: "numeric seconds retain one sign",
			options: Options{
				Hours:   NumericUnitStyle,
				Minutes: TwoDigitUnitStyle,
				Seconds: TwoDigitUnitStyle,
			},
			duration: Duration{Minutes: -2, Seconds: -3},
			want:     "-0:02:03",
			wantPart: []Part{{Type: PartMinusSign, Value: "-", Unit: Hour}, {Type: PartInteger, Value: "0", Unit: Hour}, {Type: PartLiteral, Value: ":"}, {Type: PartInteger, Value: "02", Unit: Minute}, {Type: PartLiteral, Value: ":"}, {Type: PartInteger, Value: "03", Unit: Second}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := New("en-US", tc.options)
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}
			got, err := format.Format(tc.duration)
			if err != nil {
				t.Fatalf("Format() error = %v", err)
			}
			if got != tc.want {
				t.Fatalf("Format() = %q, want %q", got, tc.want)
			}
			parts, err := format.FormatToParts(tc.duration)
			if err != nil {
				t.Fatalf("FormatToParts() error = %v", err)
			}
			if !reflect.DeepEqual(parts, tc.wantPart) {
				t.Fatalf("FormatToParts() = %#v, want %#v", parts, tc.wantPart)
			}
		})
	}
}

func TestDurationFormatNanosecondsAtInt64Boundary(t *testing.T) {
	t.Parallel()
	f, err := New("en-US", Options{})
	if err != nil {
		t.Fatal(err)
	}
	const minMag = "9,223,372,036,854,775,808 ns"
	const maxMag = "9,223,372,036,854,775,807 ns"
	for _, tc := range []struct {
		duration Duration
		want     string
	}{
		{Duration{Nanoseconds: math.MaxInt64}, maxMag},
		{Duration{Nanoseconds: math.MinInt64}, "-" + minMag},
		{Duration{Seconds: -1, Nanoseconds: math.MinInt64}, "-1 sec, " + minMag},
	} {
		if got, err := f.Format(tc.duration); err != nil || got != tc.want {
			t.Errorf("Format(%+v) = %q, %v, want %q", tc.duration, got, err, tc.want)
		}
		parts, err := f.FormatToParts(tc.duration)
		if err != nil || durationPartsText(parts) != tc.want || parts[len(parts)-1].Unit != Nanosecond {
			t.Errorf("FormatToParts(%+v) = %v, %v, want %q", tc.duration, parts, err, tc.want)
		}
	}
}

func TestDurationFormatRejectsEveryUnitBeyondItsPublicLimit(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{})
	if err != nil {
		t.Fatalf("New(en) error = %v", err)
	}
	tests := []struct {
		name     string
		duration Duration
		value    string
	}{
		{name: "years", duration: Duration{Years: 4_294_967_296}, value: "4294967296"},
		{name: "months", duration: Duration{Months: -4_294_967_296}, value: "-4294967296"},
		{name: "weeks", duration: Duration{Weeks: 4_294_967_296}, value: "4294967296"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := format.Format(tc.duration)
			if got != "" || !errors.Is(err, intl.ErrInvalidValue) {
				t.Fatalf("Format() = %q, error %v, want empty output and ErrInvalidValue", got, err)
			}
			assertDurationInvalidValue(t, err, tc.name, tc.value, "en", "an absolute value less than 2^32")
		})
	}
}

func TestDurationFormatArabicDaySign(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		duration Duration
		display  Display
		first    Part
	}{
		{Duration{Days: -1}, "", Part{Type: PartUnit, Value: "يوم", Unit: Day}},
		{Duration{Days: -2}, "", Part{Type: PartUnit, Value: "يومان", Unit: Day}},
		{Duration{Days: -1, Hours: -3}, "", Part{Type: PartUnit, Value: "يوم", Unit: Day}},
		{Duration{Hours: -3}, AlwaysDisplay, Part{Type: PartInteger, Value: "0", Unit: Day}},
	} {
		f, err := New("ar", Options{Style: LongStyle, DaysDisplay: tc.display})
		if err != nil {
			t.Fatal(err)
		}
		parts, err := f.FormatToParts(tc.duration)
		if err != nil {
			t.Fatal(err)
		}
		prefix := []Part{
			{Type: PartLiteral, Value: "\u200e", Unit: Day},
			{Type: PartMinusSign, Value: "-", Unit: Day},
			tc.first,
		}
		if len(parts) < len(prefix) || !reflect.DeepEqual(parts[:len(prefix)], prefix) {
			t.Fatalf("FormatToParts(%+v) = %#v, want prefix %#v", tc.duration, parts, prefix)
		}
		for _, p := range parts[len(prefix):] {
			if p.Type == PartMinusSign {
				t.Errorf("duplicate sign in %#v", parts)
			}
		}
		text := durationPartsText(parts)
		if got, err := f.Format(tc.duration); err != nil || got != text {
			t.Errorf("Format(%+v) = %q, %v, want %q", tc.duration, got, err, text)
		}
		if got, err := f.AppendFormat([]byte("prefix"), tc.duration); err != nil || string(got) != "prefix"+text {
			t.Errorf("AppendFormat(%+v) = %q, %v", tc.duration, got, err)
		}
	}
}
