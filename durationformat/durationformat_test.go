package durationformat

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"reflect"
	"strings"
	"testing"

	intl "github.com/agentable/go-intl"

	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/internal/testcontract"
	"github.com/agentable/go-intl/listformat"
	"github.com/agentable/go-intl/locale"
)

func assertDurationInvalidValue(t testing.TB, err error, name, value, loc, expected string) {
	t.Helper()

	if !errors.Is(err, intl.ErrInvalidValue) {
		t.Fatalf("error = %v, want intl.ErrInvalidValue", err)
	}
	testcontract.AssertIntlError(t, err, intl.InvalidValue, "durationformat", name, value, loc)
	testcontract.AssertErrorExpected(t, err, expected)
}

func TestResolveStyle(t *testing.T) {
	t.Parallel()
	var previous UnitStyle
	for _, tc := range []struct {
		unit  string
		style UnitStyle
		want  UnitStyle
	}{
		{"days", "", ShortUnitStyle},
		{"hours", NumericUnitStyle, NumericUnitStyle},
		{"minutes", "", TwoDigitUnitStyle},
		{"seconds", NumericUnitStyle, TwoDigitUnitStyle},
		{"milliseconds", "", "fractional"},
		{"microseconds", "", "fractional"},
		{"nanoseconds", "", "fractional"},
	} {
		got, err := ResolveStyle("", tc.unit, tc.style, "", previous)
		if err != nil || got != tc.want {
			t.Fatalf("ResolveStyle(%q) = %q, %v, want %q", tc.unit, got, err, tc.want)
		}
		previous = got
	}
	if got, err := ResolveStyle(DigitalStyle, "hours", "", "", ""); err != nil || got != NumericUnitStyle {
		t.Fatalf("digital hours = %q, %v, want numeric", got, err)
	}
	f, err := New("en", Options{Hours: NumericUnitStyle})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.ResolvedOptions().Milliseconds; got != NumericUnitStyle {
		t.Errorf("resolved milliseconds = %q, want numeric", got)
	}
}

func TestResolveStyleErrors(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		base     Style
		unit     string
		style    UnitStyle
		display  Display
		previous UnitStyle
		field    string
		value    string
	}{
		{"bad", "hour", "bad", "bad", "numric", "style", "bad"},
		{"", "hour", "bad", "bad", "numric", "unit", "hour"},
		{"", "minutes", "", "", "numric", "previous", "numric"},
		{"", "minutes", "bad", "bad", "numric", "previous", "numric"},
		{"", "days", NumericUnitStyle, "", "", "days", "numeric"},
		{"", "minutes", "fractional", "", NumericUnitStyle, "minutes", "fractional"},
		{"", "milliseconds", NumericUnitStyle, AlwaysDisplay, "", "millisecondsDisplay", "always"},
		{"", "milliseconds", TwoDigitUnitStyle, "", NumericUnitStyle, "milliseconds", "2-digit"},
		{"", "microseconds", "fractional", "", "fractional", "microseconds", "fractional"},
	} {
		got, err := ResolveStyle(tc.base, tc.unit, tc.style, tc.display, tc.previous)
		if got != "" || !errors.Is(err, intl.ErrInvalidOption) {
			t.Fatalf("ResolveStyle(%q) = %q, %v, want invalid option", tc.unit, got, err)
		}
		testcontract.AssertOptionError(t, err, "durationformat", intl.InvalidOption, tc.field, tc.value, "")
	}
}

func TestDurationStyleConflictGuidance(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		unit                     string
		previous, invalid, valid UnitStyle
		options                  func(UnitStyle) Options
		expected                 string
	}{
		{"minutes", NumericUnitStyle, LongUnitStyle, TwoDigitUnitStyle,
			func(style UnitStyle) Options { return Options{Hours: NumericUnitStyle, Minutes: style} },
			"numeric or 2-digit style for clock units"},
		{"minutes", NumericUnitStyle, "fractional", TwoDigitUnitStyle,
			func(style UnitStyle) Options { return Options{Hours: NumericUnitStyle, Minutes: style} },
			"numeric or 2-digit style for clock units"},
		{"milliseconds", NumericUnitStyle, LongUnitStyle, NumericUnitStyle,
			func(style UnitStyle) Options { return Options{Seconds: NumericUnitStyle, Milliseconds: style} },
			"numeric style with auto display for subsecond units"},
		{"milliseconds", NumericUnitStyle, TwoDigitUnitStyle, NumericUnitStyle,
			func(style UnitStyle) Options { return Options{Seconds: NumericUnitStyle, Milliseconds: style} },
			"numeric style with auto display for subsecond units"},
		{"microseconds", "fractional", ShortUnitStyle, NumericUnitStyle,
			func(style UnitStyle) Options { return Options{Milliseconds: NumericUnitStyle, Microseconds: style} },
			"numeric style with auto display for subsecond units"},
	} {
		t.Run(tc.unit+"/"+string(tc.invalid), func(t *testing.T) {
			t.Parallel()
			check := func(err error, loc string) {
				t.Helper()
				if !errors.Is(err, intl.ErrInvalidOption) {
					t.Fatalf("error = %v, want ErrInvalidOption", err)
				}
				testcontract.AssertOptionError(t, err, "durationformat", intl.InvalidOption, tc.unit, string(tc.invalid), loc)
				testcontract.AssertOptionExpected(t, err, tc.expected)
			}
			_, err := New("fr", tc.options(tc.invalid))
			check(err, "fr")
			got, err := ResolveStyle("", tc.unit, tc.invalid, "", tc.previous)
			check(err, "")
			if got != "" {
				t.Errorf("ResolveStyle returned %q on error", got)
			}
			if _, err := New("fr", tc.options(tc.valid)); err != nil {
				t.Errorf("New with %q failed: %v", tc.valid, err)
			}
			if _, err := ResolveStyle("", tc.unit, tc.valid, "", tc.previous); err != nil {
				t.Errorf("ResolveStyle with %q failed: %v", tc.valid, err)
			}
		})
	}
}

func TestDurationFormatResolvedOptionsDefault(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, Options{})
	if err != nil {
		t.Fatalf("New(en) error = %v", err)
	}

	got := format.ResolvedOptions()
	want := ResolvedOptions{
		Locale:              intltest.Locale(t, "en"),
		NumberingSystem:     "latn",
		Style:               ShortStyle,
		Years:               ShortUnitStyle,
		YearsDisplay:        AutoDisplay,
		Months:              ShortUnitStyle,
		MonthsDisplay:       AutoDisplay,
		Weeks:               ShortUnitStyle,
		WeeksDisplay:        AutoDisplay,
		Days:                ShortUnitStyle,
		DaysDisplay:         AutoDisplay,
		Hours:               ShortUnitStyle,
		HoursDisplay:        AutoDisplay,
		Minutes:             ShortUnitStyle,
		MinutesDisplay:      AutoDisplay,
		Seconds:             ShortUnitStyle,
		SecondsDisplay:      AutoDisplay,
		Milliseconds:        ShortUnitStyle,
		MillisecondsDisplay: AutoDisplay,
		Microseconds:        ShortUnitStyle,
		MicrosecondsDisplay: AutoDisplay,
		Nanoseconds:         ShortUnitStyle,
		NanosecondsDisplay:  AutoDisplay,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ResolvedOptions() = %#v, want %#v", got, want)
	}
}

func TestDurationFormatResolvedOptionsPreservesUnitOverrides(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, Options{
		Years:               LongUnitStyle,
		YearsDisplay:        AlwaysDisplay,
		Months:              NarrowUnitStyle,
		MonthsDisplay:       AutoDisplay,
		Weeks:               ShortUnitStyle,
		WeeksDisplay:        AlwaysDisplay,
		Days:                LongUnitStyle,
		DaysDisplay:         AutoDisplay,
		Hours:               NarrowUnitStyle,
		HoursDisplay:        AlwaysDisplay,
		Minutes:             LongUnitStyle,
		MinutesDisplay:      AutoDisplay,
		Seconds:             ShortUnitStyle,
		SecondsDisplay:      AlwaysDisplay,
		Milliseconds:        NarrowUnitStyle,
		MillisecondsDisplay: AutoDisplay,
		Microseconds:        LongUnitStyle,
		MicrosecondsDisplay: AlwaysDisplay,
		Nanoseconds:         ShortUnitStyle,
		NanosecondsDisplay:  AutoDisplay,
	})
	if err != nil {
		t.Fatalf("New(en) error = %v", err)
	}

	got := format.ResolvedOptions()
	tests := []struct {
		name        string
		gotStyle    UnitStyle
		wantStyle   UnitStyle
		gotDisplay  Display
		wantDisplay Display
	}{
		{"years", got.Years, LongUnitStyle, got.YearsDisplay, AlwaysDisplay},
		{"months", got.Months, NarrowUnitStyle, got.MonthsDisplay, AutoDisplay},
		{"weeks", got.Weeks, ShortUnitStyle, got.WeeksDisplay, AlwaysDisplay},
		{"days", got.Days, LongUnitStyle, got.DaysDisplay, AutoDisplay},
		{"hours", got.Hours, NarrowUnitStyle, got.HoursDisplay, AlwaysDisplay},
		{"minutes", got.Minutes, LongUnitStyle, got.MinutesDisplay, AutoDisplay},
		{"seconds", got.Seconds, ShortUnitStyle, got.SecondsDisplay, AlwaysDisplay},
		{"milliseconds", got.Milliseconds, NarrowUnitStyle, got.MillisecondsDisplay, AutoDisplay},
		{"microseconds", got.Microseconds, LongUnitStyle, got.MicrosecondsDisplay, AlwaysDisplay},
		{"nanoseconds", got.Nanoseconds, ShortUnitStyle, got.NanosecondsDisplay, AutoDisplay},
	}
	for _, tc := range tests {
		if tc.gotStyle != tc.wantStyle {
			t.Errorf("%s style = %q, want %q", tc.name, tc.gotStyle, tc.wantStyle)
		}
		if tc.gotDisplay != tc.wantDisplay {
			t.Errorf("%s display = %q, want %q", tc.name, tc.gotDisplay, tc.wantDisplay)
		}
	}
}

func TestSupportedLocalesOf(t *testing.T) {
	t.Parallel()

	requested := locale.List{intltest.Locale(t, "en-US"), intltest.Locale(t, "hi"), intltest.Locale(t, "zh-Hans-CN")}
	got, err := SupportedLocalesOf(requested, intl.Lookup)
	if err != nil {
		t.Fatalf("SupportedLocalesOf() error = %v", err)
	}
	testcontract.AssertLocaleListStrings(t, "SupportedLocalesOf()", got, []string{"en-US", "hi", "zh-Hans-CN"})

	_, err = SupportedLocalesOf(requested, intl.LocaleMatcher("bad"))
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("SupportedLocalesOf(invalid matcher) error = %v, want intl.ErrInvalidOption", err)
	}
	testcontract.AssertOptionError(t, err, "durationformat", intl.InvalidOption, "localeMatcher", "bad", "en-US")
	testcontract.AssertOptionExpected(t, err, `one of "lookup", "best fit"`)
}

func TestDurationFormatFormatDefaultShort(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, Options{})
	if err != nil {
		t.Fatalf("New(en) error = %v", err)
	}

	got, err := format.Format(Duration{
		Years:        1,
		Months:       2,
		Days:         3,
		Hours:        4,
		Minutes:      5,
		Seconds:      6,
		Milliseconds: 7,
	})
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}
	const want = "1 yr, 2 mths, 3 days, 4 hr, 5 min, 6 sec, 7 ms"
	if got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
}

func TestDurationFormatFormatEmptyDuration(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		opts Options
	}{
		{"default", Options{}},
		{"fractional seconds", Options{Seconds: LongUnitStyle, SecondsDisplay: AutoDisplay, Milliseconds: NumericUnitStyle}},
		{"fractional milliseconds", Options{Milliseconds: LongUnitStyle, MillisecondsDisplay: AutoDisplay, Microseconds: NumericUnitStyle}},
		{"fractional microseconds", Options{Microseconds: LongUnitStyle, MicrosecondsDisplay: AutoDisplay, Nanoseconds: NumericUnitStyle}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			format, err := NewForLocales(intltest.LocaleList(t, "en"), tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			got, err := format.Format(Duration{})
			if err != nil {
				t.Fatal(err)
			}
			if got != "" {
				t.Errorf("Format(empty) = %q, want empty string", got)
			}
			parts, err := format.FormatToParts(Duration{})
			if err != nil {
				t.Fatal(err)
			}
			if parts == nil || len(parts) != 0 {
				t.Errorf("FormatToParts(empty) = %#v, want []Part{}", parts)
			}
			if data, err := json.Marshal(parts); err != nil || string(data) != "[]" {
				t.Errorf("json.Marshal(parts) = %s, %v, want []", data, err)
			}
			if data, err := jsonv2.Marshal(parts); err != nil || string(data) != "[]" {
				t.Errorf("jsonv2.Marshal(parts) = %s, %v, want []", data, err)
			}
			parts = append(parts, Part{Type: PartLiteral, Value: "caller"})
			again, err := format.FormatToParts(Duration{Seconds: 0})
			if err != nil || again == nil || len(again) != 0 || len(parts) != 1 {
				t.Errorf("FormatToParts after append = %#v, %v, want []Part{}", again, err)
			}
		})
	}
}

func TestDurationFormatDigitalZero(t *testing.T) {
	t.Parallel()
	f, err := NewForLocales(intltest.LocaleList(t, "en"), Options{Style: Style("digital")})
	if err != nil {
		t.Fatal(err)
	}
	zero := Duration{Seconds: 0}
	text, err := f.Format(zero)
	if err != nil || text != "0:00:00" {
		t.Fatalf("Format(zero) = %q, %v, want 0:00:00", text, err)
	}
	if parts, err := f.FormatToParts(zero); err != nil || durationPartsText(parts) != text {
		t.Fatalf("FormatToParts(zero) = %v, %v, want %q", parts, err, text)
	}
}

func TestDurationFormatFractionalDisplayBeforeRounding(t *testing.T) {
	t.Parallel()
	for _, parent := range []struct {
		unit     Unit
		opts     Options
		positive Duration
		negative Duration
	}{
		{Second, Options{Seconds: LongUnitStyle, Milliseconds: NumericUnitStyle}, Duration{Milliseconds: 1}, Duration{Milliseconds: -1}},
		{Millisecond, Options{Milliseconds: LongUnitStyle, Microseconds: NumericUnitStyle}, Duration{Microseconds: 1}, Duration{Microseconds: -1}},
		{Microsecond, Options{Microseconds: LongUnitStyle, Nanoseconds: NumericUnitStyle}, Duration{Nanoseconds: 1}, Duration{Nanoseconds: -1}},
	} {
		t.Run(string(parent.unit), func(t *testing.T) {
			t.Parallel()
			withPrior := parent.negative
			withPrior.Days = -1
			for _, tc := range []struct {
				name     string
				duration Duration
				always   bool
				digits   *int
				want     string
			}{
				{"child nonzero", parent.positive, false, nil, "0.001 " + string(parent.unit) + "s"},
				{"always zero", Duration{}, true, nil, "0 " + string(parent.unit) + "s"},
				{"prior unit only", Duration{Days: 1}, false, nil, "1 day"},
				{"positive rounded zero", parent.positive, false, new(0), "0 " + string(parent.unit) + "s"},
				{"negative rounded zero", parent.negative, false, new(0), "-0 " + string(parent.unit) + "s"},
				{"negative prior unit", withPrior, false, new(0), "-1 day, 0 " + string(parent.unit) + "s"},
			} {
				t.Run(tc.name, func(t *testing.T) {
					t.Parallel()
					opts := parent.opts
					opts.Style = LongStyle
					opts.FractionalDigits = tc.digits
					display := AutoDisplay
					if tc.always {
						display = AlwaysDisplay
					}
					switch parent.unit {
					case Second:
						opts.SecondsDisplay = display
					case Millisecond:
						opts.MillisecondsDisplay = display
					case Microsecond:
						opts.MicrosecondsDisplay = display
					default:
						t.Fatalf("unexpected fractional parent unit %q", parent.unit)
					}
					format, err := NewForLocales(intltest.LocaleList(t, "en"), opts)
					if err != nil {
						t.Fatal(err)
					}
					got, err := format.Format(tc.duration)
					if err != nil {
						t.Fatal(err)
					}
					if got != tc.want {
						t.Errorf("Format() = %q, want %q", got, tc.want)
					}
					parts, err := format.FormatToParts(tc.duration)
					if err != nil {
						t.Fatal(err)
					}
					var text strings.Builder
					minusSigns := 0
					for _, part := range parts {
						text.WriteString(part.Value)
						if part.Type == PartMinusSign {
							minusSigns++
						}
						if part.Unit == parent.unit || tc.duration.Days != 0 && part.Unit == Day || part.Type == PartLiteral && part.Unit == "" {
							continue
						}
						t.Errorf("unexpected part unit: %#v", part)
					}
					if text.String() != tc.want || minusSigns != strings.Count(tc.want, "-") {
						t.Errorf("parts = %#v, want text %q with one duration sign", parts, tc.want)
					}
				})
			}
		})
	}
}

func TestDurationFormatFormatDigital(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, Options{Style: DigitalStyle})
	if err != nil {
		t.Fatalf("NewForLocales(en, digital) error = %v", err)
	}

	got, err := format.Format(Duration{Years: 1})
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}
	const want = "1 yr, 0:00:00"
	if got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
}

func TestDurationFormatFormatToPartsDigital(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, Options{Style: DigitalStyle})
	if err != nil {
		t.Fatalf("NewForLocales(en, digital) error = %v", err)
	}

	got, err := format.FormatToParts(Duration{Hours: 1, Minutes: 2, Seconds: 3})
	if err != nil {
		t.Fatalf("FormatToParts() error = %v", err)
	}
	want := []Part{
		{Type: PartInteger, Value: "1", Unit: Hour},
		{Type: PartLiteral, Value: ":"},
		{Type: PartInteger, Value: "02", Unit: Minute},
		{Type: PartLiteral, Value: ":"},
		{Type: PartInteger, Value: "03", Unit: Second},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts() = %#v, want %#v", got, want)
	}
}

func TestDurationFormatDigitalSignAfterTextUnit(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(intltest.LocaleList(t, "ar-EG"), Options{Style: Style("digital"), NumberingSystem: "arab"})
	if err != nil {
		t.Fatal(err)
	}
	duration := Duration{Days: -3, Minutes: -2, Seconds: -3, Milliseconds: -678}
	got, err := format.FormatToParts(duration)
	if err != nil {
		t.Fatal(err)
	}
	want := []Part{
		{Type: PartLiteral, Value: "\u061c", Unit: Day},
		{Type: PartMinusSign, Value: "-", Unit: Day},
		{Type: PartInteger, Value: "٣", Unit: Day},
		{Type: PartLiteral, Value: " ", Unit: Day},
		{Type: PartUnit, Value: "أيام", Unit: Day},
		{Type: PartLiteral, Value: " و"},
		{Type: PartInteger, Value: "٠", Unit: Hour},
		{Type: PartLiteral, Value: ":"},
		{Type: PartInteger, Value: "٠٢", Unit: Minute},
		{Type: PartLiteral, Value: ":"},
		{Type: PartInteger, Value: "٠٣", Unit: Second},
		{Type: PartDecimal, Value: "٫", Unit: Second},
		{Type: PartFraction, Value: "٦٧٨", Unit: Second},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts() = %#v, want %#v", got, want)
	}
}

func TestDurationFormatUsesNumberingSystemForEmbeddedNumberFormat(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, Options{
		NumberingSystem: "arab",
		Style:           DigitalStyle,
	})
	if err != nil {
		t.Fatalf("NewForLocales(en, arab digital) error = %v", err)
	}
	if got := format.ResolvedOptions().NumberingSystem; got != "arab" {
		t.Fatalf("ResolvedOptions().NumberingSystem = %q, want %q", got, "arab")
	}

	got, err := format.Format(Duration{Hours: 1, Minutes: 2, Seconds: 3})
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}
	const want = "١:٠٢:٠٣"
	if got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
}

func TestDurationFormatRejectsInvalidDurationValues(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, Options{})
	if err != nil {
		t.Fatalf("New(en) error = %v", err)
	}

	tests := []struct {
		name         string
		duration     Duration
		wantName     string
		wantValue    string
		wantExpected string
	}{
		{
			name:         "mixed signs",
			duration:     Duration{Hours: 1, Minutes: -1},
			wantName:     "duration",
			wantValue:    "mixed signs",
			wantExpected: "all non-zero duration fields to have the same sign",
		},
		{
			name:         "years too large",
			duration:     Duration{Years: 1 << 32},
			wantName:     "years",
			wantValue:    "4294967296",
			wantExpected: "an absolute value less than 2^32",
		},
		{
			name:         "months too negative",
			duration:     Duration{Months: -(1 << 32)},
			wantName:     "months",
			wantValue:    "-4294967296",
			wantExpected: "an absolute value less than 2^32",
		},
		{
			name:         "normalized seconds too large",
			duration:     Duration{Days: 1 << 40},
			wantName:     "duration",
			wantValue:    "normalized seconds",
			wantExpected: "normalized day and smaller fields below 1e9 * 2^53 nanoseconds",
		},
		{
			name:         "normalized seconds too large from seconds",
			duration:     Duration{Seconds: 1 << 53},
			wantName:     "duration",
			wantValue:    "normalized seconds",
			wantExpected: "normalized day and smaller fields below 1e9 * 2^53 nanoseconds",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if _, err := format.Format(tc.duration); err == nil {
				t.Fatalf("Format(%s) error = nil, want intl.ErrInvalidValue", tc.name)
			} else {
				assertDurationInvalidValue(t, err, tc.wantName, tc.wantValue, "en", tc.wantExpected)
			}
			if _, err := format.FormatToParts(tc.duration); err == nil {
				t.Fatalf("FormatToParts(%s) error = nil, want intl.ErrInvalidValue", tc.name)
			} else {
				assertDurationInvalidValue(t, err, tc.wantName, tc.wantValue, "en", tc.wantExpected)
			}
		})
	}
}

func TestDurationFormatRejectsInvalidFractionalDigits(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		digits int
	}{
		{name: "negative", digits: -1},
		{name: "above max", digits: 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, Options{FractionalDigits: new(tc.digits)})
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("New(fractionalDigits=%d) error = %v, want intl.ErrInvalidOption", tc.digits, err)
			}
		})
	}
}

func TestDurationFormatFractionalDigitsExplicitZero(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(intltest.LocaleList(t, "en"), Options{FractionalDigits: new(0)})
	if err != nil {
		t.Fatalf("New(fractionalDigits=0) error = %v, want nil", err)
	}
	resolved := format.ResolvedOptions()
	if resolved.FractionalDigits == nil || *resolved.FractionalDigits != 0 {
		t.Fatalf("ResolvedOptions().FractionalDigits = %v, want pointer to 0", resolved.FractionalDigits)
	}
}

func TestDurationFormatRejectsInvalidOptions(t *testing.T) {
	t.Parallel()

	en := locale.List{intltest.Locale(t, "en")}
	tests := []struct {
		name         string
		opts         Options
		wantName     string
		wantValue    string
		wantExpected string
	}{
		{name: "locale matcher", opts: Options{LocaleMatcher: "bad"}, wantName: "localeMatcher", wantValue: "bad"},
		{name: "style", opts: Options{Style: "bad"}, wantName: "style", wantValue: "bad"},
		{name: "numbering system", opts: Options{NumberingSystem: "bad!"}, wantName: "numberingSystem", wantValue: "bad!"},
		{
			name:         "date unit numeric style",
			opts:         Options{Years: NumericUnitStyle},
			wantName:     "years",
			wantValue:    "numeric",
			wantExpected: `one of "long", "short", "narrow"`,
		},
		{
			name:         "unit display",
			opts:         Options{HoursDisplay: "sometimes"},
			wantName:     "hoursDisplay",
			wantValue:    "sometimes",
			wantExpected: `one of "auto", "always"`,
		},
		{
			name:         "fractional unit always display",
			opts:         Options{Milliseconds: NumericUnitStyle, MillisecondsDisplay: AlwaysDisplay},
			wantName:     "millisecondsDisplay",
			wantValue:    "always",
			wantExpected: "auto display when formatting subsecond units as a fractional part",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := NewForLocales(en, tc.opts)
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("New(%s) error = %v, want intl.ErrInvalidOption", tc.name, err)
			}
			testcontract.AssertOptionError(t, err, "durationformat", intl.InvalidOption, tc.wantName, tc.wantValue, "en")
			if tc.wantExpected != "" {
				testcontract.AssertOptionExpected(t, err, tc.wantExpected)
			}
		})
	}
}

func TestDurationFormatSubsecondRollupIsExact(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, Options{
		Style:        NarrowStyle,
		Milliseconds: NumericUnitStyle,
	})
	if err != nil {
		t.Fatalf("New(en) error = %v", err)
	}

	got, err := format.Format(Duration{Seconds: 1, Milliseconds: 473})
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}
	const want = "1.473s"
	if got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
}

func TestDurationFormatDigitalNegativeSignAppearsOnce(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, Options{Style: DigitalStyle})
	if err != nil {
		t.Fatalf("NewForLocales(en, digital) error = %v", err)
	}
	got, err := format.Format(Duration{Hours: -1, Minutes: -2, Seconds: -3})
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}
	if got != "-1:02:03" {
		t.Fatalf("Format() = %q, want -1:02:03", got)
	}
}

func TestDurationFormatDigitalNegativeZeroLeadingUnit(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, Options{Style: DigitalStyle})
	if err != nil {
		t.Fatalf("NewForLocales(en, digital) error = %v", err)
	}
	got, err := format.Format(Duration{Minutes: -1})
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}
	if got != "-0:01:00" {
		t.Fatalf("Format() = %q, want -0:01:00", got)
	}
}

func TestDurationFormatDigitalFormatsSubsecondOnly(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, Options{Style: DigitalStyle})
	if err != nil {
		t.Fatalf("NewForLocales(en, digital) error = %v", err)
	}
	got, err := format.Format(Duration{Milliseconds: 473})
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}
	if got != "0:00:00.473" {
		t.Fatalf("Format() = %q, want 0:00:00.473", got)
	}
}

func TestDurationFormatSubsecondRollupCarriesToParentUnit(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, Options{
		Style:        NarrowStyle,
		Milliseconds: NumericUnitStyle,
	})
	if err != nil {
		t.Fatalf("New(en) error = %v", err)
	}

	got, err := format.Format(Duration{Seconds: 1, Milliseconds: 1_000})
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}
	const want = "2s"
	if got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
}

func TestDurationFormatSubsecondRollupFromMicrosecondsToMilliseconds(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, Options{
		Style:        NarrowStyle,
		Microseconds: NumericUnitStyle,
	})
	if err != nil {
		t.Fatalf("New(en) error = %v", err)
	}

	got, err := format.Format(Duration{
		Milliseconds: 1,
		Microseconds: 2,
		Nanoseconds:  3,
	})
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}
	const want = "1.002003ms"
	if got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
}

func TestDurationFormatSubsecondRollupToParts(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, Options{
		Style:        NarrowStyle,
		Milliseconds: NumericUnitStyle,
	})
	if err != nil {
		t.Fatalf("New(en) error = %v", err)
	}

	got, err := format.FormatToParts(Duration{
		Seconds:      1,
		Milliseconds: 2,
		Microseconds: 3,
		Nanoseconds:  4,
	})
	if err != nil {
		t.Fatalf("FormatToParts() error = %v", err)
	}
	want := []Part{
		{Type: PartInteger, Value: "1", Unit: Second},
		{Type: PartDecimal, Value: ".", Unit: Second},
		{Type: PartFraction, Value: "002003004", Unit: Second},
		{Type: PartUnit, Value: "s", Unit: Second},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts() = %#v, want %#v", got, want)
	}
}

func TestDurationFormatFormatToParts(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, Options{})
	if err != nil {
		t.Fatalf("New(en) error = %v", err)
	}

	got, err := format.FormatToParts(Duration{Hours: 1, Minutes: 2})
	if err != nil {
		t.Fatalf("FormatToParts() error = %v", err)
	}
	want := []Part{
		{Type: PartInteger, Value: "1", Unit: Hour},
		{Type: PartLiteral, Value: " ", Unit: Hour},
		{Type: PartUnit, Value: "hr", Unit: Hour},
		{Type: PartLiteral, Value: ", "},
		{Type: PartInteger, Value: "2", Unit: Minute},
		{Type: PartLiteral, Value: " ", Unit: Minute},
		{Type: PartUnit, Value: "min", Unit: Minute},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts() = %#v, want %#v", got, want)
	}
}

func TestDurationFormatListFormatPartsFlattensGroups(t *testing.T) {
	t.Parallel()

	formatter, err := listformat.New("en", listformat.Options{
		Type:  listformat.Unit,
		Style: listformat.LongStyle,
	})
	if err != nil {
		t.Fatalf("listformat.NewForLocales(en, unit long) error = %v", err)
	}

	got := durationListFormatParts(formatter, [][]Part{
		{
			{Type: PartInteger, Value: "1", Unit: Hour},
			{Type: PartLiteral, Value: " ", Unit: Hour},
			{Type: PartUnit, Value: "hr", Unit: Hour},
		},
		{
			{Type: PartInteger, Value: "2", Unit: Minute},
			{Type: PartLiteral, Value: " ", Unit: Minute},
			{Type: PartUnit, Value: "min", Unit: Minute},
		},
		{
			{Type: PartInteger, Value: "3", Unit: Second},
			{Type: PartLiteral, Value: " ", Unit: Second},
			{Type: PartUnit, Value: "sec", Unit: Second},
		},
	})
	want := []Part{
		{Type: PartInteger, Value: "1", Unit: Hour},
		{Type: PartLiteral, Value: " ", Unit: Hour},
		{Type: PartUnit, Value: "hr", Unit: Hour},
		{Type: PartLiteral, Value: ", "},
		{Type: PartInteger, Value: "2", Unit: Minute},
		{Type: PartLiteral, Value: " ", Unit: Minute},
		{Type: PartUnit, Value: "min", Unit: Minute},
		{Type: PartLiteral, Value: ", "},
		{Type: PartInteger, Value: "3", Unit: Second},
		{Type: PartLiteral, Value: " ", Unit: Second},
		{Type: PartUnit, Value: "sec", Unit: Second},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("durationListFormatParts() = %#v, want %#v", got, want)
	}
}

func TestDurationFormatFormatEqualsFormatToPartsJoin(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		options  Options
		duration Duration
	}{
		{
			name:    "default short",
			options: Options{},
			duration: Duration{
				Years:        1,
				Months:       2,
				Days:         3,
				Hours:        4,
				Minutes:      5,
				Seconds:      6,
				Milliseconds: 7,
			},
		},
		{
			name:     "empty",
			options:  Options{},
			duration: Duration{},
		},
		{
			name:     "digital",
			options:  Options{Style: DigitalStyle},
			duration: Duration{Hours: 1, Minutes: 2, Seconds: 3},
		},
		{
			name:     "negative digital",
			options:  Options{Style: DigitalStyle},
			duration: Duration{Hours: -1, Minutes: -2, Seconds: -3},
		},
		{
			name: "fractional subsecond",
			options: Options{
				Style:        NarrowStyle,
				Milliseconds: NumericUnitStyle,
			},
			duration: Duration{Seconds: 1, Milliseconds: 473},
		},
		{
			name: "explicit fractional digits",
			options: Options{
				Style:            NarrowStyle,
				Milliseconds:     NumericUnitStyle,
				FractionalDigits: new(2),
			},
			duration: Duration{Seconds: 1, Milliseconds: 230},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, tc.options)
			if err != nil {
				t.Fatalf("New(en) error = %v", err)
			}

			got, err := format.Format(tc.duration)
			if err != nil {
				t.Fatalf("Format() error = %v", err)
			}
			parts, err := format.FormatToParts(tc.duration)
			if err != nil {
				t.Fatalf("FormatToParts() error = %v", err)
			}
			if text := durationPartsText(parts); text != got {
				t.Fatalf("Format() = %q, joined FormatToParts() = %q", got, text)
			}
		})
	}
}

func TestDurationFormatRejectsMixedSigns(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, Options{})
	if err != nil {
		t.Fatalf("New(en) error = %v", err)
	}
	duration := Duration{Hours: 1, Minutes: -1}
	if got, err := format.AppendFormat([]byte("prefix"), duration); !errors.Is(err, intl.ErrInvalidValue) || string(got) != "prefix" {
		t.Fatalf("AppendFormat(mixed signs) = %q, %v", got, err)
	}
	if _, err := format.Format(duration); err == nil {
		t.Fatal("Format(mixed signs) error = nil, want intl.ErrInvalidValue")
	} else {
		assertDurationInvalidValue(t, err, "duration", "mixed signs", "en", expectedDurationMixedSigns)
	}
	parts, err := format.FormatToParts(duration)
	assertDurationInvalidValue(t, err, "duration", "mixed signs", "en", expectedDurationMixedSigns)
	if parts != nil {
		t.Fatalf("FormatToParts(mixed signs) = %v, want nil", parts)
	}
}

func TestDurationFormatRejectsInvalidFractionalDigitsAboveMax(t *testing.T) {
	t.Parallel()

	_, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, Options{FractionalDigits: new(10)})
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("New(fractionalDigits=10) error = %v, want intl.ErrInvalidOption", err)
	}
}

func durationPartsText(parts []Part) string {
	var b strings.Builder
	for _, part := range parts {
		b.WriteString(part.Value)
	}
	return b.String()
}

func TestDurationFormatConstructorOptionOrder(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name          string
		opts          Options
		option, value string
	}{
		{"matcher before numbering", Options{LocaleMatcher: intl.LocaleMatcher("bad"), NumberingSystem: "bad!", Style: Style("bad")}, "localeMatcher", "bad"},
		{"numbering before style", Options{NumberingSystem: "bad!", Style: Style("bad")}, "numberingSystem", "bad!"},
		{"style before units", Options{Style: Style("bad"), Years: UnitStyle("bad")}, "style", "bad"},
		{"unit style before display", Options{Years: UnitStyle("bad"), YearsDisplay: Display("bad")}, "years", "bad"},
		{"earlier unit before later", Options{YearsDisplay: Display("bad"), Months: UnitStyle("bad")}, "yearsDisplay", "bad"},
		{"unit before fraction", Options{Years: UnitStyle("bad"), FractionalDigits: new(10)}, "years", "bad"},
		{"last display before fraction", Options{NanosecondsDisplay: Display("bad"), FractionalDigits: new(10)}, "nanosecondsDisplay", "bad"},
		{"chain before fraction", Options{Hours: UnitStyle("numeric"), Minutes: UnitStyle("long"), FractionalDigits: new(10)}, "minutes", "long"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, tc.opts)
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("error = %v, want ErrInvalidOption", err)
			}
			testcontract.AssertOptionError(t, err, "durationformat", intl.InvalidOption, tc.option, tc.value, "en")
		})
	}
}
