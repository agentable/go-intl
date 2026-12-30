package datetimeformat

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	intl "github.com/agentable/go-intl"

	cldrdate "github.com/agentable/go-intl/internal/cldr/date"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/internal/testcontract"
	"github.com/agentable/go-intl/internal/tz"
	"github.com/agentable/go-intl/locale"
)

func TestMain(m *testing.M) {
	oldLocal := time.Local
	time.Local = time.UTC
	code := m.Run()
	time.Local = oldLocal
	os.Exit(code)
}

func mustFormatRange(_ *testing.T, f *DateTimeFormat, start, end time.Time) string {
	return f.FormatRange(start, end)
}

func mustFormatRangeToParts(_ *testing.T, f *DateTimeFormat, start, end time.Time) []RangePart {
	return f.FormatRangeToParts(start, end)
}

func joinPartValues(parts []Part) string {
	var joined strings.Builder
	for _, part := range parts {
		joined.WriteString(part.Value)
	}
	return joined.String()
}

func joinRangePartValues(parts []RangePart) string {
	var joined strings.Builder
	for _, part := range parts {
		joined.WriteString(part.Value)
	}
	return joined.String()
}

func mustGregorianForDateLocale(t *testing.T, tag string) cldrdate.Gregorian {
	t.Helper()

	loc, ok := cldrdate.ResolveLocale(tag)
	if !ok {
		t.Fatalf("cldrdate.ResolveLocale(%q) = false", tag)
	}
	return cldrdate.GregorianFor(loc)
}

func TestDateTimeFormatDefaultResolvedOptions(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{})
	if err != nil {
		t.Fatalf("New(en-US) error = %v", err)
	}
	resolved := format.ResolvedOptions()
	if got, want := resolved.Locale.String(), "en-US"; got != want {
		t.Fatalf("ResolvedOptions().Locale = %q, want %q", got, want)
	}
	if got, want := resolved.Calendar, "gregory"; got != want {
		t.Fatalf("ResolvedOptions().Calendar = %q, want %q", got, want)
	}
	if got, want := resolved.NumberingSystem, "latn"; got != want {
		t.Fatalf("ResolvedOptions().NumberingSystem = %q, want %q", got, want)
	}
	if resolved.Year != "numeric" || resolved.Month != "numeric" || resolved.Day != "numeric" {
		t.Fatalf("ResolvedOptions() date fields = year:%v month:%v day:%v, want numeric/numeric/numeric", resolved.Year, resolved.Month, resolved.Day)
	}
	if resolved.HourCycle != "" || resolved.Hour12 != nil {
		t.Fatalf("ResolvedOptions() hour-cycle fields = hourCycle:%q hour12:%v, want empty/nil", resolved.HourCycle, resolved.Hour12)
	}
	if resolved.FractionalSecondDigits != 0 {
		t.Fatalf("ResolvedOptions().FractionalSecondDigits = %d, want 0", resolved.FractionalSecondDigits)
	}
}

func TestDateTimeFormatDefaultFormatUsesDateFields(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{})
	if err != nil {
		t.Fatalf("New(en-US) error = %v", err)
	}
	date := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	if got, want := mustDateFormat(t, format, date), "5/8/2026"; got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
	wantParts := []Part{
		{Type: PartMonth, Value: "5"},
		{Type: PartLiteral, Value: "/"},
		{Type: PartDay, Value: "8"},
		{Type: PartLiteral, Value: "/"},
		{Type: PartYear, Value: "2026"},
	}
	if got := mustDateFormatToParts(t, format, date); !reflect.DeepEqual(got, wantParts) {
		t.Fatalf("FormatToParts() = %#v, want %#v", got, wantParts)
	}
}

func TestDateTimeFormatEraDefaultDateFields(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name         string
		opts         Options
		year         int
		wantYear     string
		wantEra      string
		wantMonthDay bool
	}{
		{"era only", Options{Era: ShortFieldStyle}, 2026, "2026", "AD", true},
		{"era and time zone name", Options{Era: ShortFieldStyle, TimeZoneName: ShortTimeZoneName}, 2026, "2026", "AD", true},
		{"explicit year", Options{Era: ShortFieldStyle, Year: NumericFieldStyle}, 2026, "2026", "AD", false},
		{"empty options", Options{}, 2026, "2026", "", true},
		{"BCE era only", Options{Era: ShortFieldStyle}, 0, "1", "BC", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			opts := tc.opts
			opts.TimeZone = "UTC"
			format, err := NewForLocales(intltest.LocaleList(t, "en"), opts)
			if err != nil {
				t.Fatal(err)
			}
			resolved := format.ResolvedOptions()
			if resolved.Year == "" || (resolved.Month != "") != tc.wantMonthDay || (resolved.Day != "") != tc.wantMonthDay {
				t.Errorf("resolved date fields = year:%q month:%q day:%q, want month/day present: %t", resolved.Year, resolved.Month, resolved.Day, tc.wantMonthDay)
			}
			instant := time.Date(tc.year, time.May, 8, 0, 0, 0, 0, time.UTC)
			parts := format.FormatToParts(instant)
			fields := make(map[PartType]string)
			for _, part := range parts {
				if part.Type != PartLiteral {
					fields[part.Type] = part.Value
				}
			}
			wantMonth, wantDay := "", ""
			if tc.wantMonthDay {
				wantMonth, wantDay = "5", "8"
			}
			if fields[PartYear] != tc.wantYear || fields[PartMonth] != wantMonth || fields[PartDay] != wantDay || fields[PartEra] != tc.wantEra {
				t.Errorf("parts = %#v, want year %s, month %q, day %q, era %q", parts, tc.wantYear, wantMonth, wantDay, tc.wantEra)
			}
			text := format.Format(instant)
			if text != joinPartValues(parts) {
				t.Errorf("Format() = %q, parts = %#v", text, parts)
			}
		})
	}
}

func TestDateTimeFormatDefaultFormatUsesCLDRDateOrder(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "zh-Hans-CN")}, Options{})
	if err != nil {
		t.Fatalf("New(zh-Hans-CN) error = %v", err)
	}
	date := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	gregorian := mustGregorianForDateLocale(t, "zh-Hans-CN")
	if got, want := gregorian.AvailableFormats["yMd"], "y/M/d"; got != want {
		t.Fatalf("CLDR yMd pattern = %q, want %q", got, want)
	}
	if got, want := mustDateFormat(t, format, date), "2026/5/8"; got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
	wantParts := []Part{
		{Type: PartYear, Value: "2026"},
		{Type: PartLiteral, Value: "/"},
		{Type: PartMonth, Value: "5"},
		{Type: PartLiteral, Value: "/"},
		{Type: PartDay, Value: "8"},
	}
	if got := mustDateFormatToParts(t, format, date); !reflect.DeepEqual(got, wantParts) {
		t.Fatalf("FormatToParts() = %#v, want %#v", got, wantParts)
	}
}

func TestDateTimeFormatResolvedOptionsNumberingSystem(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US-u-nu-latn")}, Options{})
	if err != nil {
		t.Fatalf("New(en-US-u-nu-latn) error = %v", err)
	}
	if got, want := format.ResolvedOptions().NumberingSystem, "latn"; got != want {
		t.Fatalf("ResolvedOptions().NumberingSystem = %q, want %q", got, want)
	}
}

func TestDateTimeFormatFallsBackToDateDataLocale(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "zh-Hans-CN")}, Options{Hour: NumericFieldStyle, DayPeriod: LongFieldStyle})
	if err != nil {
		t.Fatalf("New(zh-Hans-CN) error = %v", err)
	}
	parts := mustDateFormatToParts(t, format, time.Date(2026, 5, 10, 8, 0, 0, 0, time.UTC))
	if len(parts) == 0 || parts[0].Value == "" || parts[0].Value == "in the morning" {
		t.Fatalf("FormatToParts() = %#v, want zh-Hans day-period data", parts)
	}
}

func TestDateTimeFormatUsesSafeNumberingFallback(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "fr-FR")}, Options{})
	if err != nil {
		t.Fatalf("New(fr-FR) error = %v", err)
	}
	if got, want := format.ResolvedOptions().NumberingSystem, "latn"; got != want {
		t.Fatalf("ResolvedOptions().NumberingSystem = %q, want %q", got, want)
	}
}

func TestDateTimeFormatFallsBackForUnsupportedCalendarOption(t *testing.T) {
	t.Parallel()

	loc := intltest.Locale(t, "en-US")
	format, err := NewForLocales(locale.List{loc}, Options{Calendar: "buddhist"})
	if err != nil {
		t.Fatalf("New(calendar=buddhist) error = %v", err)
	}
	if got := format.ResolvedOptions().Calendar; got != "gregory" {
		t.Fatalf("ResolvedOptions().Calendar = %q, want gregory fallback", got)
	}
}

func TestDateTimeFormatFallsBackForUnsupportedLocaleCalendar(t *testing.T) {
	t.Parallel()

	loc := intltest.Locale(t, "en-US-u-ca-buddhist")
	format, err := NewForLocales(locale.List{loc}, Options{})
	if err != nil {
		t.Fatalf("New(en-US-u-ca-buddhist) error = %v", err)
	}
	if got := format.ResolvedOptions().Calendar; got != "gregory" {
		t.Fatalf("ResolvedOptions().Calendar = %q, want gregory fallback", got)
	}
}

func TestDateTimeFormatSupportsISO8601Calendar(t *testing.T) {
	t.Parallel()

	start := time.Date(2020, time.January, 2, 3, 4, 0, 0, time.UTC)
	for _, tc := range []struct {
		tag      string
		options  Options
		calendar string
		want     string
	}{
		{"en-US", Options{Calendar: "iso8601"}, "iso8601", "2020-01-02"},
		{"en-US-u-ca-iso8601", Options{Calendar: "gregory"}, "gregory", "1/2/2020"},
		{"en-US-u-ca-gregory", Options{Calendar: "iso8601", DateStyle: ShortStyle, NumberingSystem: "arab"}, "iso8601", "٢٠٢٠-٠١-٠٢"},
		{"fr-u-ca-iso8601", Options{DateStyle: LongStyle}, "iso8601", "2020 janvier 2"},
		{"en-u-ca-iso8601", Options{DateStyle: FullStyle}, "iso8601", "2020 January 2, Thursday"},
		{"en-u-ca-iso8601", Options{DateStyle: ShortStyle, TimeStyle: ShortStyle, HourCycle: H23HourCycle}, "iso8601", "2020-01-02 03:04"},
		{"en-US", Options{DateStyle: ShortStyle}, "gregory", "1/2/20"},
	} {
		tc.options.TimeZone = "UTC"
		f, err := New(tc.tag, tc.options)
		if err != nil {
			t.Fatal(err)
		}
		if got := f.ResolvedOptions().Calendar; got != tc.calendar {
			t.Errorf("%s calendar = %q, want %q", tc.tag, got, tc.calendar)
		}
		text, parts := f.Format(start), f.FormatToParts(start)
		appended := string(f.AppendFormat([]byte("on "), start))
		if text != tc.want || joinPartValues(parts) != tc.want || appended != "on "+tc.want {
			t.Errorf("%s %s = %q, parts %v, appended %q, want %q", tc.tag, tc.calendar, text, parts, appended, tc.want)
		}
	}
}

func TestISO8601DateIntervals(t *testing.T) {
	t.Parallel()

	start := time.Date(2020, time.January, 2, 3, 4, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 1)
	f, err := New("en-u-ca-iso8601", Options{
		TimeZone: "UTC", Year: NumericFieldStyle, Month: TwoDigitMonthStyle, Day: TwoDigitFieldStyle,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.Format(start); got != "2020-01-02" {
		t.Fatalf("ISO date = %q", got)
	}
	for _, pair := range [][2]time.Time{{start, end}, {end, start}} {
		a, b := pair[0], pair[1]
		want := a.Format(time.DateOnly) + " – " + b.Format(time.DateOnly)
		parts := f.FormatRangeToParts(a, b)
		if got := f.FormatRange(a, b); got != want || joinRangePartValues(parts) != want ||
			string(f.AppendFormatRange([]byte("on "), a, b)) != "on "+want {
			t.Errorf("ISO interval = %q, want %q", got, want)
		}
		if len(parts) != 11 || parts[0].Type != PartYear || parts[0].Source != intl.StartRange ||
			parts[5].Source != intl.Shared || parts[6].Type != PartYear || parts[6].Source != intl.EndRange {
			t.Errorf("ISO interval parts = %+v", parts)
		}
	}

	zh, err := New("zh-Hans-u-ca-iso8601", Options{TimeZone: "UTC", DateStyle: MediumStyle})
	if err != nil {
		t.Fatal(err)
	}
	if got := zh.FormatRange(start, end); got != "2020年1月2–3日" {
		t.Errorf("Chinese ISO interval = %q", got)
	}
}

func TestSupportedLocalesOfPreservesCalendarExtensions(t *testing.T) {
	t.Parallel()

	requested := locale.List{
		intltest.Locale(t, "en-u-ca-gregory"),
		intltest.Locale(t, "en-u-ca-buddhist"),
		intltest.Locale(t, "en-u-ca-iso8601"),
	}
	got, err := SupportedLocalesOf(requested, "")
	if err != nil {
		t.Fatal(err)
	}
	testcontract.AssertLocaleListStrings(t, "SupportedLocalesOf", got, []string{"en-u-ca-gregory", "en-u-ca-buddhist", "en-u-ca-iso8601"})
}

func TestDateTimeFormatNumberingSystemOptionLocalizesDigits(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{NumberingSystem: "arab"})
	if err != nil {
		t.Fatalf("New(numberingSystem=arab) error = %v", err)
	}
	if got := format.ResolvedOptions().NumberingSystem; got != "arab" {
		t.Fatalf("ResolvedOptions().NumberingSystem = %q, want arab", got)
	}
	if got := mustDateFormat(t, format, time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)); got != "٥/٨/٢٠٢٦" {
		t.Fatalf("Format() = %q, want Arabic-Indic digits", got)
	}
}

func TestDateTimeFormatRejectsInvalidStringOptions(t *testing.T) {
	t.Parallel()

	loc := intltest.Locale(t, "en-US")
	for _, tt := range []struct {
		name       string
		optionName string
		value      string
		opt        Options
	}{
		{name: "month", optionName: "month", value: "wide", opt: Options{Month: "wide"}},
		{name: "era", optionName: "era", value: "numeric", opt: Options{Era: "numeric"}},
		{name: "localeMatcher", optionName: "localeMatcher", value: "fast", opt: Options{LocaleMatcher: "fast"}},
		{name: "formatMatcher", optionName: "formatMatcher", value: "fast", opt: Options{FormatMatcher: "fast"}},
		{name: "dateStyle", optionName: "dateStyle", value: "tiny", opt: Options{DateStyle: "tiny"}},
		{name: "timeStyle", optionName: "timeStyle", value: "tiny", opt: Options{TimeStyle: "tiny"}},
		{name: "weekday", optionName: "weekday", value: "numeric", opt: Options{Weekday: "numeric"}},
		{name: "dayPeriod", optionName: "dayPeriod", value: "numeric", opt: Options{DayPeriod: "numeric"}},
		{name: "year", optionName: "year", value: "long", opt: Options{Year: "long"}},
		{name: "day", optionName: "day", value: "long", opt: Options{Day: "long"}},
		{name: "hour", optionName: "hour", value: "long", opt: Options{Hour: "long"}},
		{name: "minute", optionName: "minute", value: "long", opt: Options{Minute: "long"}},
		{name: "second", optionName: "second", value: "long", opt: Options{Second: "long"}},
		{name: "hourCycle", optionName: "hourCycle", value: "h99", opt: Options{HourCycle: "h99"}},
		{name: "timeZoneName", optionName: "timeZoneName", value: "city", opt: Options{TimeZoneName: "city"}},
		{name: "calendar", optionName: "calendar", value: "bad!", opt: Options{Calendar: "bad!"}},
		{name: "numberingSystem", optionName: "numberingSystem", value: "bad!", opt: Options{NumberingSystem: "bad!"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := NewForLocales(locale.List{loc}, tt.opt)
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("New(%s=%q) error = %v, want intl.ErrInvalidOption", tt.name, tt.value, err)
			}
			testcontract.AssertOptionError(t, err, "datetimeformat", intl.InvalidOption, tt.optionName, tt.value, loc.String())
		})
	}
}

// ECMA-402 CreateDateTimeFormat reads resolution options, the zone, then
// components in table order before formatMatcher and styles.
func TestDateTimeFormatOptionEvaluationOrder(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		opts Options
		want string
	}{
		{"locale before matcher", Options{LocaleMatcher: "bad", FormatMatcher: "bad"}, "localeMatcher"},
		{"calendar before numbering", Options{Calendar: "!", NumberingSystem: "!", HourCycle: "bad"}, "calendar"},
		{"numbering before cycle", Options{Calendar: "gregory", NumberingSystem: "!", HourCycle: "bad"}, "numberingSystem"},
		{"cycle despite hour12", Options{Hour12: new(true), HourCycle: "bad", TimeZone: "Bad/Zone"}, "hourCycle"},
		{"zone before components", Options{TimeZone: "Bad/Zone", Hour: "bad"}, "timeZone"},
		{"weekday before era", Options{Weekday: "bad", Era: "bad", FormatMatcher: "bad"}, "weekday"},
		{"era before year", Options{Era: "bad", Year: "bad"}, "era"},
		{"year before month", Options{Year: "bad", Month: "bad"}, "year"},
		{"month before day", Options{Month: "bad", Day: "bad"}, "month"},
		{"day before period", Options{Day: "bad", DayPeriod: "bad"}, "day"},
		{"period before hour", Options{DayPeriod: "bad", Hour: "bad"}, "dayPeriod"},
		{"hour before minute", Options{Hour: "bad", Minute: "bad"}, "hour"},
		{"minute before second", Options{Minute: "bad", Second: "bad"}, "minute"},
		{"second before fraction", Options{Second: "bad", FractionalSecondDigits: 4}, "second"},
		{"fraction before zone name", Options{FractionalSecondDigits: 4, TimeZoneName: "bad"}, "fractionalSecondDigits"},
		{"fraction before style", Options{FractionalSecondDigits: 4, DateStyle: "bad"}, "fractionalSecondDigits"},
		{"zone name before matcher", Options{FractionalSecondDigits: 3, TimeZoneName: "bad", FormatMatcher: "bad"}, "timeZoneName"},
		{"matcher before styles", Options{FormatMatcher: "bad", DateStyle: "bad"}, "formatMatcher"},
		{"date style before time style", Options{DateStyle: "bad", TimeStyle: "bad"}, "dateStyle"},
		{"style grammar before conflict", Options{Year: "numeric", DateStyle: "short", TimeStyle: "bad"}, "timeStyle"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, tc.opts)
			detail, ok := errors.AsType[*intl.Error](err)
			if !ok || detail.Name != tc.want {
				t.Fatalf("New() error = %v, want %s", err, tc.want)
			}
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("error = %v, want %v", err, intl.ErrInvalidOption)
			}
		})
	}
}

func TestDateTimeFormatRejectsInvalidFractionalSecondDigits(t *testing.T) {
	t.Parallel()

	loc := intltest.Locale(t, "en-US")
	for _, digits := range []int{-1, 4} {
		t.Run(fmt.Sprint(digits), func(t *testing.T) {
			t.Parallel()

			_, err := NewForLocales(locale.List{loc}, Options{FractionalSecondDigits: digits})
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("New(fractionalSecondDigits=%d) error = %v, want intl.ErrInvalidOption", digits, err)
			}
			testcontract.AssertOptionError(t, err, "datetimeformat", intl.InvalidOption, "fractionalSecondDigits", fmt.Sprint(digits), loc.String())
		})
	}
}

func TestDateTimeFormatRejectsDateStyleWithGranularField(t *testing.T) {
	t.Parallel()

	_, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{DateStyle: MediumStyle, Year: NumericFieldStyle})
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("New(dateStyle+year) error = %v, want intl.ErrInvalidOption", err)
	}
	testcontract.AssertOptionError(t, err, "datetimeformat", intl.InvalidOption, "dateStyle/timeStyle", "year", "en-US")
	testcontract.AssertOptionExpected(t, err, "no explicit component options when dateStyle or timeStyle is set")
}

func TestDateTimeFormatRejectsStyleWithAnyGranularField(t *testing.T) {
	t.Parallel()

	loc := intltest.Locale(t, "en-US")
	tests := []struct {
		name string
		opts Options
		want string
	}{
		{name: "dateStyle era", opts: Options{DateStyle: MediumStyle, Era: ShortFieldStyle}, want: "era"},
		{name: "timeStyle hour", opts: Options{TimeStyle: ShortStyle, Hour: NumericFieldStyle}, want: "hour"},
		{name: "dateStyle timezone name", opts: Options{DateStyle: FullStyle, TimeZoneName: LongTimeZoneName}, want: "timeZoneName"},
		{name: "timeStyle fractional second", opts: Options{TimeStyle: ShortStyle, FractionalSecondDigits: 3}, want: "fractionalSecondDigits"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := NewForLocales(locale.List{loc}, tc.opts)
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("New() error = %v, want intl.ErrInvalidOption", err)
			}
			testcontract.AssertOptionError(t, err, "datetimeformat", intl.InvalidOption, "dateStyle/timeStyle", tc.want, loc.String())
		})
	}
}

func TestDateTimeFormatResolvedOptionsReturnsStableSnapshots(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Year: NumericFieldStyle, Month: ShortMonthStyle})
	if err != nil {
		t.Fatalf("New(en-US) error = %v", err)
	}
	first := format.ResolvedOptions()
	second := format.ResolvedOptions()
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("ResolvedOptions() changed between calls: first = %#v, second = %#v", first, second)
	}
	if got, want := second.Year, NumericStyle("numeric"); got != want {
		t.Fatalf("ResolvedOptions().Year = %q, want %q", got, want)
	}
	if got, want := second.Month, MonthStyle("short"); got != want {
		t.Fatalf("ResolvedOptions().Month = %q, want %q", got, want)
	}
	if first.Year == "" || first.Month == "" {
		t.Fatal("ResolvedOptions() omitted Year/Month, want snapshot scalars")
	}
	first.Year = TwoDigitFieldStyle
	first.Month = LongMonthStyle
	third := format.ResolvedOptions()
	if reflect.DeepEqual(first, third) {
		t.Fatalf("ResolvedOptions() returned mutable internal state: got %#v", third)
	}
	if !reflect.DeepEqual(second, third) {
		t.Fatalf("ResolvedOptions() changed after mutating prior snapshot: second = %#v, third = %#v", second, third)
	}
}

func TestCanonicalizeTimeZone(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ zone, want string }{
		{"us/eastern", "America/New_York"},
		{"Etc/UTC", "UTC"},
		{"+0530", "+05:30"},
		{"-00", "+00:00"},
	} {
		if got, err := CanonicalizeTimeZone(tc.zone); err != nil || got != tc.want {
			t.Errorf("CanonicalizeTimeZone(%q) = %q, %v, want %q", tc.zone, got, err, tc.want)
		}
	}
	for _, zone := range []string{"", "Not/AZone", "+24:00"} {
		got, err := CanonicalizeTimeZone(zone)
		if got != "" || !errors.Is(err, intl.ErrInvalidOption) {
			t.Fatalf("CanonicalizeTimeZone(%q) = %q, %v, want invalid option", zone, got, err)
		}
		testcontract.AssertOptionError(t, err, "datetimeformat", intl.InvalidOption, "timeZone", zone, "")
	}
}

func TestDateTimeFormatCanonicalizesTimeZoneLink(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "legacy iana", in: "US/Eastern", want: "America/New_York"},
		{name: "cldr alias", in: "America/Montreal", want: "America/Toronto"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{TimeZone: tc.in})
			if err != nil {
				t.Fatalf("New(Options{TimeZone: %s}) error = %v", tc.in, err)
			}
			if got := format.ResolvedOptions().TimeZone; got != tc.want {
				t.Fatalf("ResolvedOptions().TimeZone = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDateTimeFormatPreservesFixedOffsetTimeZone(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		in   string
		want string
	}{
		{in: "+05:30", want: "+05:30"},
		{in: "+0530", want: "+05:30"},
		{in: "+05", want: "+05:00"},
		{in: "+14:00", want: "+14:00"},
	} {
		t.Run(tc.in, func(t *testing.T) {
			t.Parallel()

			format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{TimeZone: tc.in})
			if err != nil {
				t.Fatalf("New(Options{TimeZone: %s}) error = %v", tc.in, err)
			}
			if got := format.ResolvedOptions().TimeZone; got != tc.want {
				t.Fatalf("ResolvedOptions().TimeZone = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDateTimeFormatRejectsInvalidTimeZone(t *testing.T) {
	t.Parallel()

	loc := intltest.Locale(t, "en-US")
	for _, timeZone := range []string{"Mars/Olympus", "+24:00"} {
		t.Run(timeZone, func(t *testing.T) {
			t.Parallel()

			_, err := NewForLocales(locale.List{loc}, Options{TimeZone: timeZone})
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("New(Options{TimeZone: %s}) error = %v, want intl.ErrInvalidOption", timeZone, err)
			}
			if !errors.Is(err, tz.ErrInvalidTimeZone) {
				t.Fatalf("New(Options{TimeZone: %s}) error = %v, want internal time-zone cause", timeZone, err)
			}
			testcontract.AssertOptionError(t, err, "datetimeformat", intl.InvalidOption, "timeZone", timeZone, loc.String())
			testcontract.AssertOptionExpected(t, err, timeZoneExpected)
		})
	}
}

func TestDateTimeFormatSnapshotsDefaultTimeZone(t *testing.T) {
	makeFormat := func(zone string) *DateTimeFormat {
		t.Helper()
		restore, err := tz.OverrideDefaultForTest(zone)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(restore)
		f, err := New("en-US", Options{})
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	east := makeFormat("+0530")
	west := makeFormat("-08")
	instant := time.Date(2026, time.May, 7, 20, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		f          *DateTimeFormat
		zone, date string
	}{{east, "+05:30", "5/8/2026"}, {west, "-08:00", "5/7/2026"}} {
		if got := tc.f.ResolvedOptions().TimeZone; got != tc.zone {
			t.Errorf("TimeZone = %q, want %q", got, tc.zone)
		}
		if got := tc.f.Format(instant); got != tc.date {
			t.Errorf("%s date = %q, want %q", tc.zone, got, tc.date)
		}
	}
}

func TestDateTimeFormatUsesDefaultTimeZoneWhenOmitted(t *testing.T) {
	for _, tc := range []struct {
		name            string
		defaultTimeZone string
		wantTimeZone    string
		instant         time.Time
		wantFormat      string
	}{
		{
			name:            "iana",
			defaultTimeZone: "America/New_York",
			wantTimeZone:    "America/New_York",
			instant:         time.Date(2026, time.May, 8, 1, 30, 0, 0, time.FixedZone("input", 9*3600)),
			wantFormat:      "5/7/2026",
		},
		{
			name:            "fixed offset",
			defaultTimeZone: "+0530",
			wantTimeZone:    "+05:30",
			instant:         time.Date(2026, time.May, 7, 20, 0, 0, 0, time.UTC),
			wantFormat:      "5/8/2026",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			restore, err := tz.OverrideDefaultForTest(tc.defaultTimeZone)
			if err != nil {
				t.Fatalf("OverrideDefaultForTest() error = %v", err)
			}
			t.Cleanup(restore)

			format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{})
			if err != nil {
				t.Fatalf("New(Options{}) error = %v", err)
			}
			if got := format.ResolvedOptions().TimeZone; got != tc.wantTimeZone {
				t.Fatalf("ResolvedOptions().TimeZone = %q, want %q", got, tc.wantTimeZone)
			}
			if got := mustDateFormat(t, format, tc.instant); got != tc.wantFormat {
				t.Fatalf("Format() = %q, want %q", got, tc.wantFormat)
			}
		})
	}
}

func TestDateTimeFormatUsesDefaultTimeZoneWhenEmpty(t *testing.T) {
	t.Parallel()

	loc := intltest.Locale(t, "en-US")
	format, err := NewForLocales(locale.List{loc}, Options{TimeZone: ""})
	if err != nil {
		t.Fatalf("New(Options{TimeZone: empty}) error = %v", err)
	}
	if format.ResolvedOptions().TimeZone == "" {
		t.Fatal("ResolvedOptions().TimeZone is empty, want default time zone")
	}
}

func TestDateTimeFormatHour12FalseResolvesHourCycle(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Hour: NumericFieldStyle, Hour12: new(false)})
	if err != nil {
		t.Fatalf("New(WithHour+Options{Hour12: boolPtr(false)}) error = %v", err)
	}
	resolved := format.ResolvedOptions()
	if got, want := resolved.Hour, NumericStyle("2-digit"); got != want {
		t.Fatalf("ResolvedOptions().Hour = %q, want %q", got, want)
	}
	if got, want := resolved.HourCycle, HourCycle("h23"); got != want {
		t.Fatalf("ResolvedOptions().HourCycle = %q, want %q", got, want)
	}
	if resolved.Hour12 == nil || *resolved.Hour12 {
		t.Fatalf("ResolvedOptions().Hour12 = %v, want pointer to false", resolved.Hour12)
	}
}

func TestDateTimeFormatHour12OverridesHourCycle(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Hour: NumericFieldStyle, HourCycle: H11HourCycle, Hour12: new(true)})
	if err != nil {
		t.Fatalf("New(WithHourCycle+Options{Hour12: boolPtr(true)}) error = %v", err)
	}
	resolved := format.ResolvedOptions()
	if got, want := resolved.HourCycle, HourCycle("h12"); got != want {
		t.Fatalf("ResolvedOptions().HourCycle = %q, want %q", got, want)
	}
	if resolved.Hour12 == nil || !*resolved.Hour12 {
		t.Fatalf("ResolvedOptions().Hour12 = %v, want pointer to true", resolved.Hour12)
	}
}

func TestDateTimeFormatUsesLocaleHourCycleExtension(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US-u-hc-h23")}, Options{Hour: NumericFieldStyle})
	if err != nil {
		t.Fatalf("New(en-US-u-hc-h23, WithHour) error = %v", err)
	}
	if got, want := format.ResolvedOptions().HourCycle, HourCycle("h23"); got != want {
		t.Fatalf("ResolvedOptions().HourCycle = %q, want %q", got, want)
	}
	if got := format.ResolvedOptions().Hour12; got == nil || *got {
		t.Fatalf("ResolvedOptions().Hour12 = %v, want pointer to false", got)
	}
}

func TestDateTimeFormatHourPatternValuesAtMidnight(t *testing.T) {
	t.Parallel()

	midnight := gregoryLocalTime(time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC))
	tests := []struct {
		name       string
		uses24Hour bool
		field      rune
		want       int
	}{
		{name: "h11 starts at zero", uses24Hour: false, field: 'K', want: 0},
		{name: "h12 starts at twelve", uses24Hour: false, field: 'h', want: 12},
		{name: "h23 starts at zero", uses24Hour: true, field: 'H', want: 0},
		{name: "h24 starts at twenty four", uses24Hour: true, field: 'k', want: 24},
	}
	for _, tc := range tests {
		if got := hourPatternValue(tc.field, midnight, tc.uses24Hour); got != tc.want {
			t.Fatalf("%s hourPatternValue(%q, midnight) = %d, want %d", tc.name, tc.field, got, tc.want)
		}
	}
}

func TestDateTimeFormatFormatDateOnly(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle})
	if err != nil {
		t.Fatalf("New(date fields) error = %v", err)
	}
	got := mustDateFormat(t, format, time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC))
	if want := "May 8, 2026"; got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
}

func TestDateTimeFormatShortMonthDateUsesCLDRPattern(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "zh-Hans-CN")}, Options{Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle})
	if err != nil {
		t.Fatalf("New(zh-Hans short date fields) error = %v", err)
	}
	date := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	gregorian := mustGregorianForDateLocale(t, "zh-Hans-CN")
	if got, want := gregorian.AvailableFormats["yMMMd"], "y年M月d日"; got != want {
		t.Fatalf("CLDR yMMMd pattern = %q, want %q", got, want)
	}
	if got, want := mustDateFormat(t, format, date), "2026年5月8日"; got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
	wantParts := []Part{
		{Type: PartYear, Value: "2026"},
		{Type: PartLiteral, Value: "年"},
		{Type: PartMonth, Value: "5"},
		{Type: PartLiteral, Value: "月"},
		{Type: PartDay, Value: "8"},
		{Type: PartLiteral, Value: "日"},
	}
	if parts := mustDateFormatToParts(t, format, date); !reflect.DeepEqual(parts, wantParts) {
		t.Fatalf("FormatToParts() = %#v, want %#v", parts, wantParts)
	}
}

func TestDateTimeFormatFormatEqualsFormatToPartsJoin(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		locale string
		opts   Options
		date   time.Time
	}{
		{
			name:   "date",
			locale: "en-US",
			opts:   Options{Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle},
			date:   time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC),
		},
		{
			name:   "date time connector",
			locale: "en-US",
			opts:   Options{Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle, Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle},
			date:   time.Date(2026, time.May, 8, 9, 7, 0, 0, time.UTC),
		},
		{
			name:   "quoted style connector",
			locale: "en-US",
			opts:   Options{DateStyle: LongStyle, TimeStyle: ShortStyle, TimeZone: "UTC"},
			date:   time.Date(2026, time.May, 8, 9, 7, 0, 0, time.UTC),
		},
		{
			name:   "non ASCII literals",
			locale: "zh-CN",
			opts:   Options{Year: NumericFieldStyle, Month: NumericMonthStyle, Day: NumericFieldStyle},
			date:   time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC),
		},
		{
			name:   "fractional second",
			locale: "en-US",
			opts:   Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Second: TwoDigitFieldStyle, FractionalSecondDigits: 3, TimeZone: "UTC"},
			date:   time.Date(2026, time.May, 8, 9, 7, 6, 123_000_000, time.UTC),
		},
		{
			name:   "short timezone name",
			locale: "en-US",
			opts:   Options{Hour: NumericFieldStyle, TimeZoneName: ShortTimeZoneName, TimeZone: "America/Los_Angeles"},
			date:   time.Date(2026, time.May, 8, 9, 0, 0, 0, time.UTC),
		},
		{
			name:   "long timezone name",
			locale: "en-US",
			opts:   Options{Hour: NumericFieldStyle, TimeZoneName: LongTimeZoneName, TimeZone: "America/Los_Angeles"},
			date:   time.Date(2026, time.May, 8, 9, 0, 0, 0, time.UTC),
		},
		{
			name:   "24 hour skips day period",
			locale: "en-US",
			opts:   Options{Hour: NumericFieldStyle, DayPeriod: ShortFieldStyle, Hour12: new(false)},
			date:   time.Date(2026, time.May, 8, 9, 0, 0, 0, time.UTC),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := NewForLocales(locale.List{intltest.Locale(t, tc.locale)}, tc.opts)
			if err != nil {
				t.Fatalf("New(%s) error = %v", tc.name, err)
			}
			var joined strings.Builder
			for _, part := range mustDateFormatToParts(t, format, tc.date) {
				joined.WriteString(part.Value)
			}
			if got, want := mustDateFormat(t, format, tc.date), joined.String(); got != want {
				t.Fatalf("Format() = %q, want joined FormatToParts %q", got, want)
			}
		})
	}
}

func TestDateTimeFormatFormatToPartsDateFields(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Weekday: LongFieldStyle, Month: LongMonthStyle, Day: NumericFieldStyle, Year: NumericFieldStyle})
	if err != nil {
		t.Fatalf("New(long date fields) error = %v", err)
	}
	parts := mustDateFormatToParts(t, format, time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC))
	want := []Part{
		{Type: PartWeekday, Value: "Friday"},
		{Type: PartLiteral, Value: ", "},
		{Type: PartMonth, Value: "May"},
		{Type: PartLiteral, Value: " "},
		{Type: PartDay, Value: "8"},
		{Type: PartLiteral, Value: ", "},
		{Type: PartYear, Value: "2026"},
	}
	if !reflect.DeepEqual(parts, want) {
		t.Fatalf("FormatToParts() = %#v, want %#v", parts, want)
	}
}

func TestDateTimeFormatFormatToPartsEra(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Era: ShortFieldStyle, Year: NumericFieldStyle})
	if err != nil {
		t.Fatalf("New(era+year) error = %v", err)
	}
	resolved := format.ResolvedOptions()
	if got, want := resolved.Era, ShortFieldStyle; got != want {
		t.Fatalf("ResolvedOptions().Era = %q, want %q", got, want)
	}
	parts := mustDateFormatToParts(t, format, time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC))
	want := []Part{
		{Type: PartYear, Value: "2026"},
		{Type: PartLiteral, Value: " "},
		{Type: PartEra, Value: "AD"},
	}
	if !reflect.DeepEqual(parts, want) {
		t.Fatalf("FormatToParts() = %#v, want %#v", parts, want)
	}
}

func TestDateTimeFormatFormatToPartsBCEWideEra(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Era: LongFieldStyle, Year: NumericFieldStyle})
	if err != nil {
		t.Fatalf("New(wide era+year) error = %v", err)
	}
	parts := mustDateFormatToParts(t, format, time.Date(0, time.January, 1, 0, 0, 0, 0, time.UTC))
	var era, year string
	for _, part := range parts {
		switch part.Type {
		case PartEra:
			era = part.Value
		case PartYear:
			year = part.Value
		case PartLiteral, PartMonth, PartDay, PartHour, PartMinute, PartSecond, PartDayPeriod, PartTimeZoneName, PartWeekday, PartFractionalSecond, PartRelatedYear, PartYearName, PartUnknown:
		}
	}
	if era == "" || era == "Anno Domini" {
		t.Fatalf("FormatToParts(BCE).era = %q, want BC era name in %#v", era, parts)
	}
	if year != "1" {
		t.Fatalf("FormatToParts(BCE).year = %q, want 1 in %#v", year, parts)
	}
}

func TestDateTimeFormatFormatsNarrowDateFieldNames(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Weekday: NarrowFieldStyle, Month: NarrowMonthStyle, Day: NumericFieldStyle, Year: NumericFieldStyle, Era: NarrowFieldStyle})
	if err != nil {
		t.Fatalf("New(narrow date fields) error = %v", err)
	}
	if got, want := mustDateFormat(t, format, time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)), "F, M 8, 2026 A"; got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
}

func TestDateTimeFormatUsesCLDRDateFieldNames(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "zh-Hans-CN")}, Options{Weekday: LongFieldStyle, Month: LongMonthStyle, Day: NumericFieldStyle, Year: NumericFieldStyle})
	if err != nil {
		t.Fatalf("New(zh-Hans date fields) error = %v", err)
	}
	date := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	gregorian := mustGregorianForDateLocale(t, "zh-Hans-CN")
	wantWeekday := gregorian.Weekdays.Wide[int(date.Weekday())]
	if wantWeekday == "" || wantWeekday == "Friday" {
		t.Fatalf("generated CLDR weekday=%q, want non-English value", wantWeekday)
	}

	parts := mustDateFormatToParts(t, format, date)
	var gotWeekday, gotMonth string
	for _, part := range parts {
		switch part.Type {
		case PartWeekday:
			gotWeekday = part.Value
		case PartMonth:
			gotMonth = part.Value
		case PartYear, PartDay, PartHour, PartMinute, PartSecond, PartEra, PartDayPeriod, PartTimeZoneName, PartLiteral, PartFractionalSecond, PartRelatedYear, PartYearName, PartUnknown:
		}
	}
	if gotWeekday != wantWeekday || gotMonth != "5" {
		t.Fatalf("FormatToParts() weekday/month = %q/%q, want CLDR weekday %q and pattern month 5 in %#v", gotWeekday, gotMonth, wantWeekday, parts)
	}
}

func TestDateTimeFormatExplicitTimeComponentsUseCLDRPattern(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		locale string
		opts   Options
		want   string
		parts  []Part
	}{
		{
			name:   "en 12 hour",
			locale: "en-US",
			opts:   Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Hour12: new(true)},
			want:   "9:07 AM",
			parts: []Part{
				{Type: PartHour, Value: "9"},
				{Type: PartLiteral, Value: ":"},
				{Type: PartMinute, Value: "07"},
				{Type: PartLiteral, Value: " "},
				{Type: PartDayPeriod, Value: "AM"},
			},
		},
		{
			name:   "zh 24 hour with seconds",
			locale: "zh-Hans-CN",
			opts:   Options{Hour: TwoDigitFieldStyle, Minute: TwoDigitFieldStyle, Second: TwoDigitFieldStyle, Hour12: new(false)},
			want:   "09:07:06",
			parts: []Part{
				{Type: PartHour, Value: "09"},
				{Type: PartLiteral, Value: ":"},
				{Type: PartMinute, Value: "07"},
				{Type: PartLiteral, Value: ":"},
				{Type: PartSecond, Value: "06"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			format, err := NewForLocales(locale.List{intltest.Locale(t, tt.locale)}, tt.opts)
			if err != nil {
				t.Fatalf("New(%s) error = %v", tt.locale, err)
			}
			date := time.Date(2026, time.May, 8, 9, 7, 6, 0, time.UTC)
			if got := mustDateFormat(t, format, date); got != tt.want {
				t.Fatalf("Format() = %q, want %q", got, tt.want)
			}
			if parts := mustDateFormatToParts(t, format, date); !reflect.DeepEqual(parts, tt.parts) {
				t.Fatalf("FormatToParts() = %#v, want %#v", parts, tt.parts)
			}
		})
	}
}

func TestDateTimeFormatFormatToPartsTimeFieldsWithFractionalSeconds(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Hour: TwoDigitFieldStyle, Minute: TwoDigitFieldStyle, Second: TwoDigitFieldStyle, FractionalSecondDigits: 3, Hour12: new(false)})
	if err != nil {
		t.Fatalf("New(time fields) error = %v", err)
	}
	if got := format.ResolvedOptions().FractionalSecondDigits; got != 3 {
		t.Fatalf("ResolvedOptions().FractionalSecondDigits = %d, want 3", got)
	}
	parts := mustDateFormatToParts(t, format, time.Date(2026, time.May, 8, 9, 7, 6, 123_000_000, time.UTC))
	want := []Part{
		{Type: PartHour, Value: "09"},
		{Type: PartLiteral, Value: ":"},
		{Type: PartMinute, Value: "07"},
		{Type: PartLiteral, Value: ":"},
		{Type: PartSecond, Value: "06"},
		{Type: PartLiteral, Value: "."},
		{Type: PartFractionalSecond, Value: "123"},
	}
	if !reflect.DeepEqual(parts, want) {
		t.Fatalf("FormatToParts() = %#v, want %#v", parts, want)
	}
}

func TestDateTimeFormatFractionalSecondPartUsesECMA402Type(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{
		Second:                 TwoDigitFieldStyle,
		FractionalSecondDigits: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	parts := mustDateFormatToParts(t, format, time.Date(2026, time.May, 8, 9, 7, 6, 123_000_000, time.UTC))
	for _, part := range parts {
		if part.Value == "1" {
			if got, want := part.Type, PartType("fractionalSecond"); got != want {
				t.Fatalf("fractional-second part type = %q, want %q", got, want)
			}
			return
		}
	}
	t.Fatalf("FormatToParts() = %#v, want fractional-second part", parts)
}

func TestDateTimeFormatFractionalSecondPartWidthsAndNumberingSystem(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		digits          int
		numberingSystem string
		want            string
	}{
		{name: "one digit", digits: 1, want: "1"},
		{name: "two digits", digits: 2, want: "12"},
		{name: "three digits", digits: 3, want: "123"},
		{name: "arab digits", digits: 3, numberingSystem: "arab", want: "١٢٣"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			options := Options{
				Hour:                   TwoDigitFieldStyle,
				Minute:                 TwoDigitFieldStyle,
				Second:                 TwoDigitFieldStyle,
				FractionalSecondDigits: tc.digits,
				Hour12:                 new(false),
				TimeZone:               "UTC",
			}
			if tc.numberingSystem != "" {
				options.NumberingSystem = tc.numberingSystem
			}
			format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, options)
			if err != nil {
				t.Fatal(err)
			}
			input := time.Date(2026, time.May, 8, 9, 7, 6, 123_000_000, time.UTC)
			parts := mustDateFormatToParts(t, format, input)
			var fractional Part
			for _, part := range parts {
				if part.Type == PartFractionalSecond {
					fractional = part
				}
				if part.Type == PartType("fractionalSecondDigits") {
					t.Fatalf("FormatToParts() emitted obsolete type in %#v", parts)
				}
			}
			if fractional.Value != tc.want {
				t.Fatalf("fractional-second part = %#v, want value %q", fractional, tc.want)
			}
			if got, want := mustDateFormat(t, format, input), joinPartValues(parts); got != want {
				t.Fatalf("Format() = %q, want joined parts %q", got, want)
			}
			record, err := json.Marshal(fractional)
			if err != nil {
				t.Fatal(err)
			}
			if got, want := string(record), `{"type":"fractionalSecond","value":"`+tc.want+`"}`; got != want {
				t.Fatalf("fractional-second JSON = %s, want %s", got, want)
			}
		})
	}
}

func TestStandaloneFractionalSecond(t *testing.T) {
	t.Parallel()

	for _, matcher := range []string{"basic", "best fit"} {
		for _, tc := range []struct {
			tag    string
			digits int
			millis int64
			want   string
		}{
			{"en-US", 1, 123, "1"},
			{"en-US", 2, 123, "12"},
			{"en-US", 3, 123, "123"},
			{"en-u-nu-arab", 3, 56, "٠٥٦"},
		} {
			t.Run(matcher+"/"+tc.want, func(t *testing.T) {
				t.Parallel()
				f, err := NewForLocales(intltest.LocaleList(t, tc.tag), Options{
					FormatMatcher: FormatMatcher(matcher), TimeZone: "UTC", FractionalSecondDigits: tc.digits,
				})
				if err != nil {
					t.Fatal(err)
				}
				instant := time.UnixMilli(tc.millis)
				if got := mustDateFormat(t, f, instant); got != tc.want {
					t.Errorf("Format() = %q, want %q", got, tc.want)
				}
				if got := f.ResolvedOptions().FractionalSecondDigits; got != tc.digits {
					t.Errorf("fractionalSecondDigits = %d, want %d", got, tc.digits)
				}
				want := []Part{{Type: PartFractionalSecond, Value: tc.want}}
				if got := mustDateFormatToParts(t, f, instant); !reflect.DeepEqual(got, want) {
					t.Errorf("FormatToParts() = %v, want %v", got, want)
				}
			})
		}
	}
}

func TestStandaloneFractionalSecondRange(t *testing.T) {
	t.Parallel()
	f, err := NewForLocales(intltest.LocaleList(t, "en-US"), Options{
		FormatMatcher: FormatMatcher("basic"), TimeZone: "UTC", FractionalSecondDigits: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	start, end := time.UnixMilli(123), time.UnixMilli(124)
	parts := mustDateFormatRangeToParts(t, f, start, end)
	want := []RangePart{
		{Type: PartFractionalSecond, Value: "123", Source: intl.StartRange},
		{Type: PartLiteral, Value: "\u2009–\u2009", Source: intl.Shared},
		{Type: PartFractionalSecond, Value: "124", Source: intl.EndRange},
	}
	if !reflect.DeepEqual(parts, want) {
		t.Fatalf("FormatRangeToParts() = %v, want %v", parts, want)
	}
	if got := mustDateFormatRange(t, f, start, end); got != joinRangePartValues(parts) {
		t.Fatalf("FormatRange() = %q, parts = %v", got, parts)
	}
}

func TestDateTimeFormatRangeFractionalSecondPartUsesECMA402Type(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{
		Hour:                   TwoDigitFieldStyle,
		Minute:                 TwoDigitFieldStyle,
		Second:                 TwoDigitFieldStyle,
		FractionalSecondDigits: 3,
		Hour12:                 new(false),
		TimeZone:               "UTC",
	})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, time.May, 8, 9, 7, 6, 123_000_000, time.UTC)
	end := time.Date(2026, time.May, 8, 9, 7, 6, 456_000_000, time.UTC)
	parts := mustFormatRangeToParts(t, format, start, end)
	var fractional []RangePart
	for _, part := range parts {
		if part.Type == PartFractionalSecond {
			fractional = append(fractional, part)
		}
		if part.Type == PartType("fractionalSecondDigits") {
			t.Fatalf("FormatRangeToParts() emitted obsolete type in %#v", parts)
		}
	}
	want := []RangePart{
		{Type: PartFractionalSecond, Value: "123", Source: intl.StartRange},
		{Type: PartFractionalSecond, Value: "456", Source: intl.EndRange},
	}
	if !reflect.DeepEqual(fractional, want) {
		t.Fatalf("fractional-second range parts = %#v, want %#v", fractional, want)
	}
	if got, want := mustFormatRange(t, format, start, end), joinRangePartValues(parts); got != want {
		t.Fatalf("FormatRange() = %q, want joined parts %q", got, want)
	}
}

func TestDateTimeFormatFormatFlexibleDayPeriod(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "zh")}, Options{Hour: NumericFieldStyle, DayPeriod: LongFieldStyle, Hour12: new(true)})
	if err != nil {
		t.Fatalf("New(day period fields) error = %v", err)
	}
	parts := mustDateFormatToParts(t, format, time.Date(2026, time.May, 8, 15, 0, 0, 0, time.UTC))
	want := []Part{
		{Type: PartDayPeriod, Value: "下午"},
		{Type: PartHour, Value: "3"},
		{Type: PartLiteral, Value: "时"},
	}
	if !reflect.DeepEqual(parts, want) {
		t.Fatalf("FormatToParts() = %#v, want %#v", parts, want)
	}
}

func TestDateTimeFormatFormatsTimeZoneName(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{TimeZone: "America/New_York", Hour: NumericFieldStyle, TimeZoneName: LongGenericTimeZoneName})
	if err != nil {
		t.Fatalf("New(timezone name fields) error = %v", err)
	}
	parts := mustDateFormatToParts(t, format, time.Date(2026, time.January, 8, 12, 0, 0, 0, time.UTC))
	want := []Part{
		{Type: PartHour, Value: "7"},
		{Type: PartLiteral, Value: " "},
		{Type: PartDayPeriod, Value: "AM"},
		{Type: PartLiteral, Value: " "},
		{Type: PartTimeZoneName, Value: "Eastern Time"},
	}
	if !reflect.DeepEqual(parts, want) {
		t.Fatalf("FormatToParts() = %#v, want %#v", parts, want)
	}
}

func TestDateTimeFormatUsesLocalizedRegionFormatForLocationTimeZoneName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		locale string
		want   string
	}{
		{locale: "en", want: "Dumont d’Urville Station Time"},
		{locale: "fr", want: "heure : Dumont-d’Urville"},
		{locale: "zh", want: "迪蒙·迪维尔时间"},
	}
	for _, tc := range tests {
		t.Run(tc.locale, func(t *testing.T) {
			t.Parallel()

			format, err := NewForLocales(locale.List{intltest.Locale(t, tc.locale)}, Options{
				TimeZone:     "Antarctica/DumontDUrville",
				Hour:         NumericFieldStyle,
				TimeZoneName: ShortGenericTimeZoneName,
			})
			if err != nil {
				t.Fatalf("New(location timezone name) error = %v", err)
			}
			parts := mustDateFormatToParts(t, format, time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC))
			for _, part := range parts {
				if part.Type == PartTimeZoneName {
					if part.Value != tc.want {
						t.Fatalf("timeZoneName part = %q, want %q", part.Value, tc.want)
					}
					return
				}
			}
			t.Fatal("FormatToParts() did not return a timeZoneName part")
		})
	}
}

func TestDateTimeFormatGenericTimeZoneStandardName(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		zone, style, want string
	}{
		{"Asia/Tokyo", "longGeneric", "Japan Standard Time"},
		{"America/Phoenix", "shortGeneric", "MST"},
		{"America/Phoenix", "longGeneric", "Mountain Standard Time"},
		{"America/Los_Angeles", "longGeneric", "Pacific Time"},
	} {
		t.Run(tc.zone+"/"+tc.style, func(t *testing.T) {
			t.Parallel()
			format, err := NewForLocales(intltest.LocaleList(t, "en-US"), Options{
				TimeZone: tc.zone, Hour: NumericFieldStyle,
				TimeZoneName: TimeZoneName(tc.style),
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, month := range []time.Month{time.January, time.July} {
				parts := mustDateFormatToParts(t, format, time.Date(2026, month, 15, 12, 0, 0, 0, time.UTC))
				found := false
				for _, part := range parts {
					if part.Type == PartTimeZoneName {
						found = true
						if part.Value != tc.want {
							t.Errorf("%s timeZoneName = %q, want %q", month, part.Value, tc.want)
						}
					}
				}
				if !found {
					t.Fatal("missing timeZoneName part")
				}
			}
		})
	}
}

func TestDateTimeFormatSpecificTimeZoneNameFallback(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		locale, zone, style, want string
	}{
		{"en-US", "Antarctica/DumontDUrville", "short", "GMT+10"},
		{"fr", "Antarctica/DumontDUrville", "short", "UTC+10"},
		{"zh", "Antarctica/DumontDUrville", "short", "GMT+10"},
		{"en-US", "Africa/Casablanca", "long", "GMT+01:00"},
		{"fr", "Africa/Casablanca", "long", "UTC+01:00"},
		{"zh", "Africa/Casablanca", "long", "GMT+01:00"},
	} {
		t.Run(tc.locale+"/"+tc.zone+"/"+tc.style, func(t *testing.T) {
			t.Parallel()
			format, err := NewForLocales(intltest.LocaleList(t, tc.locale), Options{
				TimeZone: tc.zone, Hour: NumericFieldStyle,
				TimeZoneName: TimeZoneName(tc.style),
			})
			if err != nil {
				t.Fatal(err)
			}
			instant := time.Date(2026, time.January, 15, 12, 0, 0, 0, time.UTC)
			parts := mustDateFormatToParts(t, format, instant)
			var joined strings.Builder
			found := false
			for _, part := range parts {
				joined.WriteString(part.Value)
				if part.Type == PartTimeZoneName {
					found = true
					if part.Value != tc.want {
						t.Errorf("timeZoneName = %q, want %q", part.Value, tc.want)
					}
				}
			}
			if !found {
				t.Fatal("missing timeZoneName part")
			}
			if got := mustDateFormat(t, format, instant); got != joined.String() {
				t.Errorf("Format() = %q, parts = %q", got, joined.String())
			}
		})
	}
}

func TestDateTimeFormatFormatsLocalizedTimeZoneNameForms(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		style TimeZoneName
		want  string
	}{
		{name: "short specific", style: ShortTimeZoneName, want: "7 AM EST"},
		{name: "long specific", style: LongTimeZoneName, want: "7 AM Eastern Standard Time"},
		{name: "default utc", style: ShortTimeZoneName, want: "12 PM UTC"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var timeZone string
			date := time.Date(2026, time.January, 8, 12, 0, 0, 0, time.UTC)
			if tc.name != "default utc" {
				timeZone = "America/New_York"
			}
			format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{TimeZone: timeZone, Hour: NumericFieldStyle, TimeZoneName: tc.style})
			if err != nil {
				t.Fatalf("New(timezone name fields) error = %v", err)
			}
			if got := mustDateFormat(t, format, date); got != tc.want {
				t.Fatalf("Format() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDateTimeFormatUsesHistoricalTransitionDSTFlagForSpecificName(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-GB")}, Options{
		TimeZone:     "Europe/London",
		Hour:         NumericFieldStyle,
		TimeZoneName: LongTimeZoneName,
	})
	if err != nil {
		t.Fatalf("New(historical timezone name) error = %v", err)
	}
	parts := mustDateFormatToParts(t, format, time.Date(1941, time.January, 15, 12, 0, 0, 0, time.UTC))
	for _, part := range parts {
		if part.Type == PartTimeZoneName {
			if got, want := part.Value, "British Summer Time"; got != want {
				t.Fatalf("timeZoneName part = %q, want %q", got, want)
			}
			return
		}
	}
	t.Fatal("FormatToParts() did not return a timeZoneName part")
}

func TestDateTimeFormatFormatsOffsetTimeZoneName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		locale   string
		timeZone string
		style    TimeZoneName
		want     string
	}{
		{name: "en short whole hour", locale: "en-US", timeZone: "+02:00", style: ShortOffsetTimeZoneName, want: "2 AM GMT+2"},
		{name: "en long whole hour", locale: "en-US", timeZone: "+02:00", style: LongOffsetTimeZoneName, want: "2 AM GMT+02:00"},
		{name: "en short zero", locale: "en-US", timeZone: "+00:00", style: ShortOffsetTimeZoneName, want: "12 AM GMT+0"},
		{name: "en long zero", locale: "en-US", timeZone: "+00:00", style: LongOffsetTimeZoneName, want: "12 AM GMT+00:00"},
		{name: "en half hour", locale: "en-US", timeZone: "-03:30", style: ShortOffsetTimeZoneName, want: "8 PM GMT-3:30"},
		{name: "en quarter hour", locale: "en-US", timeZone: "+05:45", style: ShortOffsetTimeZoneName, want: "5 AM GMT+5:45"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := NewForLocales(locale.List{intltest.Locale(t, tc.locale)}, Options{TimeZone: tc.timeZone, Hour: NumericFieldStyle, TimeZoneName: tc.style})
			if err != nil {
				t.Fatalf("New(offset timezone name) error = %v", err)
			}
			if got := mustDateFormat(t, format, time.Date(1970, time.January, 1, 0, 0, 0, 0, time.UTC)); got != tc.want {
				t.Fatalf("Format() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDateTimeFormatFormatsDifferentTimeZones(t *testing.T) {
	t.Parallel()

	newYork, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{TimeZone: "America/New_York", Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle, Hour: TwoDigitFieldStyle, Hour12: new(false)})
	if err != nil {
		t.Fatalf("New(New_York) error = %v", err)
	}
	shanghai, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{TimeZone: "Asia/Shanghai", Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle, Hour: TwoDigitFieldStyle, Hour12: new(false)})
	if err != nil {
		t.Fatalf("New(Shanghai) error = %v", err)
	}
	instant := time.Date(2026, time.May, 8, 2, 0, 0, 0, time.UTC)
	if got, want := mustDateFormat(t, newYork, instant), "May 7, 2026, 22"; got != want {
		t.Fatalf("New_York Format() = %q, want %q", got, want)
	}
	if got, want := mustDateFormat(t, shanghai, instant), "May 8, 2026, 10"; got != want {
		t.Fatalf("Shanghai Format() = %q, want %q", got, want)
	}
}

func TestDateTimeFormatIgnoresMonotonicClock(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Hour: TwoDigitFieldStyle, Minute: TwoDigitFieldStyle, Second: TwoDigitFieldStyle, FractionalSecondDigits: 3, Hour12: new(false)})
	if err != nil {
		t.Fatalf("New(time fields) error = %v", err)
	}
	withMonotonic := time.Now()
	withoutMonotonic := withMonotonic.Round(0)
	if got, want := mustDateFormat(t, format, withMonotonic), mustDateFormat(t, format, withoutMonotonic); got != want {
		t.Fatalf("Format(monotonic) = %q, want Format(Round(0)) %q", got, want)
	}
}

func TestDateTimeFormatConcurrentFormatCalls(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle})
	if err != nil {
		t.Fatalf("New(date fields) error = %v", err)
	}
	date := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	want := "May 8, 2026"
	errCh := make(chan string, 16)
	for range 16 {
		go func() {
			if got := mustDateFormat(t, format, date); got != want {
				errCh <- got
				return
			}
			parts := mustDateFormatToParts(t, format, date)
			if len(parts) == 0 {
				errCh <- "empty parts"
				return
			}
			errCh <- ""
		}()
	}
	for range 16 {
		if got := <-errCh; got != "" {
			t.Fatalf("concurrent format result = %q, want %q", got, want)
		}
	}
}

func TestDateTimeFormatDateStyleFull(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{DateStyle: FullStyle})
	if err != nil {
		t.Fatalf("New(DateStyle=full) error = %v", err)
	}
	got := mustDateFormat(t, format, time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC))
	if want := "Friday, May 8, 2026"; got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
}

func TestDateTimeFormatDateStyleUsesCLDRPattern(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "zh-Hans-CN")}, Options{DateStyle: FullStyle})
	if err != nil {
		t.Fatalf("New(zh-Hans-CN dateStyle full) error = %v", err)
	}
	date := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	gregorian := mustGregorianForDateLocale(t, "zh-Hans-CN")
	if got, want := mustDateFormat(t, format, date), "2026年5月8日星期五"; got != want {
		t.Fatalf("Format() = %q, want %q from CLDR pattern %q", got, want, gregorian.DateFormats[0])
	}
	parts := mustDateFormatToParts(t, format, date)
	wantParts := []Part{
		{Type: PartYear, Value: "2026"},
		{Type: PartLiteral, Value: "年"},
		{Type: PartMonth, Value: "5"},
		{Type: PartLiteral, Value: "月"},
		{Type: PartDay, Value: "8"},
		{Type: PartLiteral, Value: "日"},
		{Type: PartWeekday, Value: gregorian.Weekdays.Wide[int(date.Weekday())]},
	}
	if !reflect.DeepEqual(parts, wantParts) {
		t.Fatalf("FormatToParts() = %#v, want %#v", parts, wantParts)
	}
}

func TestDateTimeFormatDateStyleShortUsesCLDRPattern(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{DateStyle: ShortStyle})
	if err != nil {
		t.Fatalf("New(en-US dateStyle short) error = %v", err)
	}
	date := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	if got, want := mustDateFormat(t, format, date), "5/8/26"; got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
	wantParts := []Part{
		{Type: PartMonth, Value: "5"},
		{Type: PartLiteral, Value: "/"},
		{Type: PartDay, Value: "8"},
		{Type: PartLiteral, Value: "/"},
		{Type: PartYear, Value: "26"},
	}
	if got := mustDateFormatToParts(t, format, date); !reflect.DeepEqual(got, wantParts) {
		t.Fatalf("FormatToParts() = %#v, want %#v", got, wantParts)
	}
}

func TestDateTimeFormatTimeStyleShort(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{TimeStyle: ShortStyle, Hour12: new(false)})
	if err != nil {
		t.Fatalf("New(TimeStyle=short) error = %v", err)
	}
	got := mustDateFormat(t, format, time.Date(2026, time.May, 8, 9, 7, 0, 0, time.UTC))
	if want := "09:07"; got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
}

func TestDateTimeFormatTimeStyleMediumUsesCLDRPattern(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "zh-Hans-CN")}, Options{TimeStyle: MediumStyle, Hour12: new(false)})
	if err != nil {
		t.Fatalf("New(zh-Hans timeStyle medium) error = %v", err)
	}
	date := time.Date(2026, time.May, 8, 9, 7, 6, 0, time.UTC)
	gregorian := mustGregorianForDateLocale(t, "zh-Hans-CN")
	if got, want := gregorian.TimeFormats[2], "HH:mm:ss"; got != want {
		t.Fatalf("CLDR medium time pattern = %q, want %q", got, want)
	}
	if got, want := mustDateFormat(t, format, date), "09:07:06"; got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
	wantParts := []Part{
		{Type: PartHour, Value: "09"},
		{Type: PartLiteral, Value: ":"},
		{Type: PartMinute, Value: "07"},
		{Type: PartLiteral, Value: ":"},
		{Type: PartSecond, Value: "06"},
	}
	if parts := mustDateFormatToParts(t, format, date); !reflect.DeepEqual(parts, wantParts) {
		t.Fatalf("FormatToParts() = %#v, want %#v", parts, wantParts)
	}
}

func TestDateTimeFormatTimeStyleLongUsesCLDRTimeZonePattern(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{TimeStyle: LongStyle, TimeZone: "America/New_York", Hour12: new(false)})
	if err != nil {
		t.Fatalf("New(en-US timeStyle long) error = %v", err)
	}
	date := time.Date(2026, time.January, 8, 12, 7, 6, 0, time.UTC)
	if got, want := mustDateFormat(t, format, date), "07:07:06 EST"; got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
	wantParts := []Part{
		{Type: PartHour, Value: "07"},
		{Type: PartLiteral, Value: ":"},
		{Type: PartMinute, Value: "07"},
		{Type: PartLiteral, Value: ":"},
		{Type: PartSecond, Value: "06"},
		{Type: PartLiteral, Value: " "},
		{Type: PartTimeZoneName, Value: "EST"},
	}
	if parts := mustDateFormatToParts(t, format, date); !reflect.DeepEqual(parts, wantParts) {
		t.Fatalf("FormatToParts() = %#v, want %#v", parts, wantParts)
	}
}

func TestDateTimeFormatLongDateAndFullTimeStyles(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{DateStyle: LongStyle, TimeStyle: FullStyle, TimeZone: "America/New_York", Hour12: new(false)})
	if err != nil {
		t.Fatalf("New(long dateStyle+full timeStyle) error = %v", err)
	}
	date := time.Date(2026, time.January, 8, 12, 7, 6, 0, time.UTC)
	if got, want := mustDateFormat(t, format, date), "January 8, 2026 at 07:07:06 Eastern Standard Time"; got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
}

func TestDateTimeFormatCombinesDateAndTimeStyles(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{DateStyle: MediumStyle, TimeStyle: ShortStyle, Hour12: new(false)})
	if err != nil {
		t.Fatalf("New(dateStyle+timeStyle) error = %v", err)
	}
	got := mustDateFormat(t, format, time.Date(2026, time.May, 8, 9, 7, 0, 0, time.UTC))
	if want := "May 8, 2026, 09:07"; got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
}

func TestDateTimeFormatCombinesFullDateAndTimeStylesWithAtConnector(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{DateStyle: FullStyle, TimeStyle: ShortStyle, Hour12: new(true)})
	if err != nil {
		t.Fatalf("New(full dateStyle+short timeStyle) error = %v", err)
	}
	got := mustDateFormat(t, format, time.Date(2026, time.May, 8, 9, 7, 0, 0, time.UTC))
	if want := "Friday, May 8, 2026 at 9:07 AM"; got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
}

func TestDateTimeFormatCombinesComponentsWithCLDRConnector(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Year: NumericFieldStyle, Month: LongMonthStyle, Day: NumericFieldStyle, Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Hour12: new(true)})
	if err != nil {
		t.Fatalf("New(long month date+time fields) error = %v", err)
	}
	got := mustDateFormat(t, format, time.Date(2026, time.May, 8, 9, 7, 0, 0, time.UTC))
	if want := "May 8, 2026 at 9:07 AM"; got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
}

func TestDateTimeFormatCombinesDateAndTimeStylesWithCLDRConnector(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "zh-Hans-CN")}, Options{DateStyle: MediumStyle, TimeStyle: ShortStyle, Hour12: new(false)})
	if err != nil {
		t.Fatalf("New(zh-Hans dateStyle+timeStyle) error = %v", err)
	}
	date := time.Date(2026, time.May, 8, 9, 7, 0, 0, time.UTC)
	gregorian := mustGregorianForDateLocale(t, "zh-Hans-CN")
	pattern := gregorian.DateTimeAtFormats[2]
	if pattern == "" || !strings.Contains(pattern, "{1}") || !strings.Contains(pattern, "{0}") {
		t.Fatalf("CLDR medium dateTime at pattern = %q, want date/time connector", pattern)
	}

	got := mustDateFormat(t, format, date)
	if strings.Contains(got, ",") {
		t.Fatalf("Format() = %q, want CLDR connector %q without hard-coded comma", got, pattern)
	}
	if want := "2026年5月8日 09:07"; got != want {
		t.Fatalf("Format() = %q, want %q from CLDR connector %q", got, want, pattern)
	}
	wantParts := []Part{
		{Type: PartYear, Value: "2026"},
		{Type: PartLiteral, Value: "年"},
		{Type: PartMonth, Value: "5"},
		{Type: PartLiteral, Value: "月"},
		{Type: PartDay, Value: "8"},
		{Type: PartLiteral, Value: "日 "},
		{Type: PartHour, Value: "09"},
		{Type: PartLiteral, Value: ":"},
		{Type: PartMinute, Value: "07"},
	}
	if parts := mustDateFormatToParts(t, format, date); !reflect.DeepEqual(parts, wantParts) {
		t.Fatalf("FormatToParts() = %#v, want %#v", parts, wantParts)
	}
}

func TestDateTimeFormatBasicMatcherWithComponents(t *testing.T) {
	t.Parallel()
	instant := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		tag                 string
		matcher             FormatMatcher
		requested, resolved MonthStyle
		want                string
	}{
		{"en-US", BasicFormatMatcher, ShortMonthStyle, ShortMonthStyle, "May 8, 2026"},
		// Czech yMMMd renders a numeric month. In Basic, long is closer to short.
		{"cs", BasicFormatMatcher, ShortMonthStyle, LongMonthStyle, "8. května 2026"},
		{"cs", BasicFormatMatcher, NumericMonthStyle, NumericMonthStyle, "8. 5. 2026"},
		{"cs", BestFitFormatMatcher, ShortMonthStyle, NumericMonthStyle, "8. 5. 2026"},
		{"ja", BasicFormatMatcher, ShortMonthStyle, NumericMonthStyle, "2026年5月8日"},
	} {
		f, err := NewForLocales(locale.List{intltest.Locale(t, tc.tag)}, Options{
			TimeZone: "UTC", FormatMatcher: tc.matcher,
			Year: NumericFieldStyle, Month: tc.requested, Day: NumericFieldStyle,
		})
		if err != nil {
			t.Fatal(err)
		}
		if got := f.ResolvedOptions().Month; got != tc.resolved {
			t.Errorf("%s %s %s: resolved month = %q, want %q", tc.tag, tc.matcher, tc.requested, got, tc.resolved)
		}
		text, parts := f.Format(instant), f.FormatToParts(instant)
		if text != tc.want || joinPartValues(parts) != tc.want {
			t.Errorf("%s %s %s: format = %q, parts = %v, want %q", tc.tag, tc.matcher, tc.requested, text, parts, tc.want)
		}
	}
}

func TestDateTimeFormatBasicMatcherNumericWidths(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ matcher, want, day string }{
		{"basic", "3\u200f/1", "numeric"},
		{"best fit", "03\u200f/1", "2-digit"},
	} {
		t.Run(tc.matcher, func(t *testing.T) {
			t.Parallel()
			f, err := NewForLocales(locale.List{intltest.Locale(t, "ar")}, Options{
				Month: MonthStyle("numeric"), Day: NumericStyle("2-digit"), FormatMatcher: FormatMatcher(tc.matcher), TimeZone: "UTC",
			})
			if err != nil {
				t.Fatal(err)
			}
			instant := time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)
			if got := mustDateFormat(t, f, instant); got != tc.want {
				t.Fatalf("Format = %q, want %q", got, tc.want)
			}
			resolved := f.ResolvedOptions()
			if resolved.Month != "numeric" || string(resolved.Day) != tc.day {
				t.Fatalf("resolved components = %+v", resolved)
			}
			if got := joinPartValues(mustDateFormatToParts(t, f, instant)); got != tc.want {
				t.Fatalf("parts = %q, want %q", got, tc.want)
			}
			end := instant.AddDate(0, 0, 1)
			if got, want := joinRangePartValues(mustFormatRangeToParts(t, f, instant, end)), mustFormatRange(t, f, instant, end); got != want {
				t.Fatalf("range parts = %q, text = %q", got, want)
			}
		})
	}
}

func TestDateTimeFormatResolvedComponentsFollowSelectedPattern(t *testing.T) {
	t.Parallel()

	for _, matcher := range []FormatMatcher{BasicFormatMatcher, BestFitFormatMatcher} {
		t.Run(string(matcher), func(t *testing.T) {
			t.Parallel()

			format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{
				FormatMatcher: matcher,
				Hour:          NumericFieldStyle,
				Minute:        NumericFieldStyle,
				TimeZone:      "UTC",
			})
			if err != nil {
				t.Fatal(err)
			}
			resolved := format.ResolvedOptions()
			if got, want := resolved.Hour, NumericFieldStyle; got != want {
				t.Fatalf("ResolvedOptions().Hour = %q, want %q", got, want)
			}
			if got, want := resolved.Minute, TwoDigitFieldStyle; got != want {
				t.Fatalf("ResolvedOptions().Minute = %q, want selected pattern width %q", got, want)
			}
			if got, want := mustDateFormat(t, format, time.Date(2026, time.January, 1, 9, 5, 0, 0, time.UTC)), "9:05 AM"; got != want {
				t.Fatalf("Format() = %q, want %q", got, want)
			}
		})
	}
}

func TestDateTimeFormatStyleResolvedOptionsSuppressGranularFields(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{DateStyle: MediumStyle, TimeStyle: ShortStyle})
	if err != nil {
		t.Fatalf("New(dateStyle+timeStyle) error = %v", err)
	}
	resolved := format.ResolvedOptions()
	if got, want := resolved.DateStyle, Style("medium"); got != want {
		t.Fatalf("ResolvedOptions().DateStyle = %q, want %q", got, want)
	}
	if got, want := resolved.TimeStyle, Style("short"); got != want {
		t.Fatalf("ResolvedOptions().TimeStyle = %q, want %q", got, want)
	}
	if resolved.Year != "" || resolved.Month != "" || resolved.Day != "" || resolved.Hour != "" || resolved.Minute != "" {
		t.Fatalf("ResolvedOptions() granular fields = year:%q month:%q day:%q hour:%q minute:%q, want suppressed", resolved.Year, resolved.Month, resolved.Day, resolved.Hour, resolved.Minute)
	}
}

func TestDateTimeFormatRangeEqualInstantsUsesSingleFormat(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle})
	if err != nil {
		t.Fatalf("New(date fields) error = %v", err)
	}
	date := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	if got, want := mustFormatRange(t, format, date, date), mustDateFormat(t, format, date); got != want {
		t.Fatalf("FormatRange(equal) = %q, want %q", got, want)
	}
}

func TestDateTimeFormatRangeToPartsEqualInstantsAreShared(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle})
	if err != nil {
		t.Fatalf("New(date fields) error = %v", err)
	}
	date := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	parts := mustFormatRangeToParts(t, format, date, date)
	want := []RangePart{
		{Type: PartMonth, Value: "May", Source: intl.Shared},
		{Type: PartLiteral, Value: " ", Source: intl.Shared},
		{Type: PartDay, Value: "8", Source: intl.Shared},
		{Type: PartLiteral, Value: ", ", Source: intl.Shared},
		{Type: PartYear, Value: "2026", Source: intl.Shared},
	}
	if !reflect.DeepEqual(parts, want) {
		t.Fatalf("FormatRangeToParts(equal) = %#v, want %#v", parts, want)
	}
}

func TestDateTimeFormatRangeUsesIntervalPatternForDifferentDays(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle})
	if err != nil {
		t.Fatalf("New(date fields) error = %v", err)
	}
	start := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC)
	if got, want := mustFormatRange(t, format, start, end), "May 8\u2009–\u200910, 2026"; got != want {
		t.Fatalf("FormatRange() = %q, want %q", got, want)
	}
	wantParts := []RangePart{
		{Type: PartMonth, Value: "May", Source: intl.Shared},
		{Type: PartLiteral, Value: " ", Source: intl.Shared},
		{Type: PartDay, Value: "8", Source: intl.StartRange},
		{Type: PartLiteral, Value: "\u2009–\u2009", Source: intl.Shared},
		{Type: PartDay, Value: "10", Source: intl.EndRange},
		{Type: PartLiteral, Value: ", ", Source: intl.Shared},
		{Type: PartYear, Value: "2026", Source: intl.Shared},
	}
	if got := mustFormatRangeToParts(t, format, start, end); !reflect.DeepEqual(got, wantParts) {
		t.Fatalf("FormatRangeToParts() = %#v, want %#v", got, wantParts)
	}
}

func TestDateTimeFormatRangeUsesIntervalPatternForDifferentMonths(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle})
	if err != nil {
		t.Fatalf("New(date fields) error = %v", err)
	}
	start := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.June, 10, 0, 0, 0, 0, time.UTC)
	if got, want := mustFormatRange(t, format, start, end), "May 8\u2009–\u2009Jun 10, 2026"; got != want {
		t.Fatalf("FormatRange() = %q, want %q", got, want)
	}
}

func TestDateTimeFormatRangeUsesIntervalPatternForDifferentYears(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle})
	if err != nil {
		t.Fatalf("New(date fields) error = %v", err)
	}
	start := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	end := time.Date(2027, time.June, 10, 0, 0, 0, 0, time.UTC)
	if got, want := mustFormatRange(t, format, start, end), "May 8, 2026\u2009–\u2009Jun 10, 2027"; got != want {
		t.Fatalf("FormatRange() = %q, want %q", got, want)
	}
}

func TestDateTimeFormatRangeUsesTimeIntervalPattern(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Hour12: new(true)})
	if err != nil {
		t.Fatalf("New(time fields) error = %v", err)
	}
	start := time.Date(2026, time.May, 8, 9, 7, 0, 0, time.UTC)
	end := time.Date(2026, time.May, 8, 10, 7, 0, 0, time.UTC)
	if got, want := mustFormatRange(t, format, start, end), "9:07\u2009–\u200910:07 AM"; got != want {
		t.Fatalf("FormatRange() = %q, want %q", got, want)
	}
	wantParts := []RangePart{
		{Type: PartHour, Value: "9", Source: intl.StartRange},
		{Type: PartLiteral, Value: ":", Source: intl.StartRange},
		{Type: PartMinute, Value: "07", Source: intl.StartRange},
		{Type: PartLiteral, Value: "\u2009–\u2009", Source: intl.Shared},
		{Type: PartHour, Value: "10", Source: intl.EndRange},
		{Type: PartLiteral, Value: ":", Source: intl.EndRange},
		{Type: PartMinute, Value: "07", Source: intl.EndRange},
		{Type: PartLiteral, Value: " ", Source: intl.Shared},
		{Type: PartDayPeriod, Value: "AM", Source: intl.Shared},
	}
	if got := mustFormatRangeToParts(t, format, start, end); !reflect.DeepEqual(got, wantParts) {
		t.Fatalf("FormatRangeToParts() = %#v, want %#v", got, wantParts)
	}
}

func TestDateTimeFormatRangeUsesLowerTimeDiffFields(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		opts  Options
		start time.Time
		end   time.Time
		want  string
	}{
		{
			name:  "minute",
			opts:  Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Hour12: new(true)},
			start: time.Date(2026, time.May, 8, 9, 7, 0, 0, time.UTC),
			end:   time.Date(2026, time.May, 8, 9, 8, 0, 0, time.UTC),
			want:  "9:07\u2009–\u20099:08 AM",
		},
		{
			name:  "second",
			opts:  Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Second: TwoDigitFieldStyle, Hour12: new(true)},
			start: time.Date(2026, time.May, 8, 9, 7, 6, 0, time.UTC),
			end:   time.Date(2026, time.May, 8, 9, 7, 8, 0, time.UTC),
			want:  "9:07:06 AM\u2009–\u20099:07:08 AM",
		},
		{
			name:  "fractional second",
			opts:  Options{Hour: TwoDigitFieldStyle, Minute: TwoDigitFieldStyle, Second: TwoDigitFieldStyle, FractionalSecondDigits: 3, Hour12: new(false)},
			start: time.Date(2026, time.May, 8, 9, 7, 6, 123_000_000, time.UTC),
			end:   time.Date(2026, time.May, 8, 9, 7, 6, 456_000_000, time.UTC),
			want:  "09:07:06.123\u2009–\u200909:07:06.456",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, tc.opts)
			if err != nil {
				t.Fatalf("New(time fields) error = %v", err)
			}
			if got := mustFormatRange(t, format, tc.start, tc.end); got != tc.want {
				t.Fatalf("FormatRange() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDateTimeFormatRangeUsesFlexibleDayPeriodIntervalPattern(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Hour: NumericFieldStyle, DayPeriod: LongFieldStyle, Hour12: new(true)})
	if err != nil {
		t.Fatalf("New(dayPeriod fields) error = %v", err)
	}
	start := time.Date(2026, time.May, 8, 8, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.May, 8, 15, 0, 0, 0, time.UTC)
	if got, want := mustFormatRange(t, format, start, end), "8 in the morning\u2009–\u20093 in the afternoon"; got != want {
		t.Fatalf("FormatRange() = %q, want %q", got, want)
	}
}

func TestDateTimeFormatRangeCombinesSharedDateWithTimeIntervalPattern(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle, Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Hour12: new(true)})
	if err != nil {
		t.Fatalf("New(date+time fields) error = %v", err)
	}
	start := time.Date(2026, time.May, 8, 9, 7, 0, 0, time.UTC)
	end := time.Date(2026, time.May, 8, 10, 7, 0, 0, time.UTC)
	if got, want := mustFormatRange(t, format, start, end), "May 8, 2026, 9:07\u2009–\u200910:07 AM"; got != want {
		t.Fatalf("FormatRange() = %q, want %q", got, want)
	}
}

func TestDateTimeFormatRangeDateTimeStyleUsesTimeIntervalPattern(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{DateStyle: MediumStyle, TimeStyle: ShortStyle, Hour12: new(true)})
	if err != nil {
		t.Fatalf("New(dateStyle+timeStyle) error = %v", err)
	}
	start := time.Date(2026, time.May, 8, 9, 7, 0, 0, time.UTC)
	end := time.Date(2026, time.May, 8, 10, 7, 0, 0, time.UTC)
	if got, want := mustFormatRange(t, format, start, end), "May 8, 2026, 9:07\u2009–\u200910:07 AM"; got != want {
		t.Fatalf("FormatRange() = %q, want %q", got, want)
	}
}

func TestDateTimeFormatRangeDateStyleUsesIntervalPattern(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{DateStyle: FullStyle})
	if err != nil {
		t.Fatalf("New(dateStyle) error = %v", err)
	}
	start := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.June, 10, 0, 0, 0, 0, time.UTC)
	want := "Friday, May 8\u2009–\u2009Wednesday, June 10, 2026"
	if got := mustFormatRange(t, format, start, end); got != want {
		t.Fatalf("FormatRange() = %q, want %q", got, want)
	}
	wantParts := []RangePart{
		{Type: PartWeekday, Value: "Friday", Source: intl.StartRange},
		{Type: PartLiteral, Value: ", ", Source: intl.StartRange},
		{Type: PartMonth, Value: "May", Source: intl.StartRange},
		{Type: PartLiteral, Value: " ", Source: intl.StartRange},
		{Type: PartDay, Value: "8", Source: intl.StartRange},
		{Type: PartLiteral, Value: "\u2009–\u2009", Source: intl.Shared},
		{Type: PartWeekday, Value: "Wednesday", Source: intl.EndRange},
		{Type: PartLiteral, Value: ", ", Source: intl.EndRange},
		{Type: PartMonth, Value: "June", Source: intl.EndRange},
		{Type: PartLiteral, Value: " ", Source: intl.EndRange},
		{Type: PartDay, Value: "10", Source: intl.EndRange},
		{Type: PartLiteral, Value: ", ", Source: intl.Shared},
		{Type: PartYear, Value: "2026", Source: intl.Shared},
	}
	if got := mustFormatRangeToParts(t, format, start, end); !reflect.DeepEqual(got, wantParts) {
		t.Fatalf("FormatRangeToParts() = %#v, want %#v", got, wantParts)
	}
}

func TestDateTimeFormatRangeFallbackPartsRemainJoined(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{DateStyle: FullStyle, TimeStyle: ShortStyle, Hour12: new(true)})
	if err != nil {
		t.Fatalf("New(dateStyle+timeStyle) error = %v", err)
	}
	start := time.Date(2026, time.May, 8, 9, 7, 0, 0, time.UTC)
	end := time.Date(2026, time.June, 10, 10, 7, 0, 0, time.UTC)
	want := "Friday, May 8, 2026 at 9:07 AM\u2009–\u2009Wednesday, June 10, 2026 at 10:07 AM"
	if got := mustFormatRange(t, format, start, end); got != want {
		t.Fatalf("FormatRange() = %q, want %q", got, want)
	}
	wantParts := []RangePart{
		{Type: PartWeekday, Value: "Friday", Source: intl.StartRange},
		{Type: PartLiteral, Value: ", ", Source: intl.StartRange},
		{Type: PartMonth, Value: "May", Source: intl.StartRange},
		{Type: PartLiteral, Value: " ", Source: intl.StartRange},
		{Type: PartDay, Value: "8", Source: intl.StartRange},
		{Type: PartLiteral, Value: ", ", Source: intl.StartRange},
		{Type: PartYear, Value: "2026", Source: intl.StartRange},
		{Type: PartLiteral, Value: " at ", Source: intl.StartRange},
		{Type: PartHour, Value: "9", Source: intl.StartRange},
		{Type: PartLiteral, Value: ":", Source: intl.StartRange},
		{Type: PartMinute, Value: "07", Source: intl.StartRange},
		{Type: PartLiteral, Value: " ", Source: intl.StartRange},
		{Type: PartDayPeriod, Value: "AM", Source: intl.StartRange},
		{Type: PartLiteral, Value: "\u2009–\u2009", Source: intl.Shared},
		{Type: PartWeekday, Value: "Wednesday", Source: intl.EndRange},
		{Type: PartLiteral, Value: ", ", Source: intl.EndRange},
		{Type: PartMonth, Value: "June", Source: intl.EndRange},
		{Type: PartLiteral, Value: " ", Source: intl.EndRange},
		{Type: PartDay, Value: "10", Source: intl.EndRange},
		{Type: PartLiteral, Value: ", ", Source: intl.EndRange},
		{Type: PartYear, Value: "2026", Source: intl.EndRange},
		{Type: PartLiteral, Value: " at ", Source: intl.EndRange},
		{Type: PartHour, Value: "10", Source: intl.EndRange},
		{Type: PartLiteral, Value: ":", Source: intl.EndRange},
		{Type: PartMinute, Value: "07", Source: intl.EndRange},
		{Type: PartLiteral, Value: " ", Source: intl.EndRange},
		{Type: PartDayPeriod, Value: "AM", Source: intl.EndRange},
	}
	if got := mustFormatRangeToParts(t, format, start, end); !reflect.DeepEqual(got, wantParts) {
		t.Fatalf("FormatRangeToParts() = %#v, want %#v", got, wantParts)
	}
}

func TestDateTimeFormatRangePreservesReversedInputOrder(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle})
	if err != nil {
		t.Fatalf("New(date fields) error = %v", err)
	}
	start := time.Date(2027, time.June, 10, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	got := mustDateFormatRange(t, format, start, end)
	if want := "Jun 10, 2027\u2009–\u2009May 8, 2026"; got != want {
		t.Fatalf("FormatRange(reversed) = %q, want %q", got, want)
	}
	parts := mustDateFormatRangeToParts(t, format, start, end)
	if joined := joinRangePartValues(parts); joined != got {
		t.Fatalf("joined FormatRangeToParts(reversed) = %q, want %q", joined, got)
	}
	var startValues, endValues strings.Builder
	for _, part := range parts {
		switch part.Source {
		case intl.StartRange:
			startValues.WriteString(part.Value)
		case intl.EndRange:
			endValues.WriteString(part.Value)
		case intl.Shared:
		}
	}
	if got, want := startValues.String(), "Jun 10, 2027"; got != want {
		t.Fatalf("startRange values = %q, want first argument %q", got, want)
	}
	if got, want := endValues.String(), "May 8, 2026"; got != want {
		t.Fatalf("endRange values = %q, want second argument %q", got, want)
	}
}

func TestDateTimeFormatRangePreservesReversedTimeAndFallbackOrder(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		opts      Options
		start     time.Time
		end       time.Time
		want      string
		wantStart string
		wantEnd   string
	}{
		{
			name:      "same-day time interval",
			opts:      Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Hour12: new(true)},
			start:     time.Date(2026, time.May, 8, 10, 7, 0, 0, time.UTC),
			end:       time.Date(2026, time.May, 8, 9, 7, 0, 0, time.UTC),
			want:      "10:07\u2009–\u20099:07 AM",
			wantStart: "10:07",
			wantEnd:   "9:07",
		},
		{
			name:      "date-time fallback",
			opts:      Options{DateStyle: FullStyle, TimeStyle: ShortStyle, Hour12: new(true)},
			start:     time.Date(2026, time.June, 10, 10, 7, 0, 0, time.UTC),
			end:       time.Date(2026, time.May, 8, 9, 7, 0, 0, time.UTC),
			want:      "Wednesday, June 10, 2026 at 10:07 AM\u2009–\u2009Friday, May 8, 2026 at 9:07 AM",
			wantStart: "Wednesday, June 10, 2026 at 10:07 AM",
			wantEnd:   "Friday, May 8, 2026 at 9:07 AM",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			got := mustDateFormatRange(t, format, tc.start, tc.end)
			if got != tc.want {
				t.Fatalf("FormatRange(reversed) = %q, want %q", got, tc.want)
			}
			parts := mustDateFormatRangeToParts(t, format, tc.start, tc.end)
			if joined := joinRangePartValues(parts); joined != got {
				t.Fatalf("joined FormatRangeToParts(reversed) = %q, want %q", joined, got)
			}
			var startValues, endValues strings.Builder
			for _, part := range parts {
				switch part.Source {
				case intl.StartRange:
					startValues.WriteString(part.Value)
				case intl.EndRange:
					endValues.WriteString(part.Value)
				case intl.Shared:
				}
			}
			if got := startValues.String(); got != tc.wantStart {
				t.Fatalf("startRange values = %q, want first argument %q", got, tc.wantStart)
			}
			if got := endValues.String(); got != tc.wantEnd {
				t.Fatalf("endRange values = %q, want second argument %q", got, tc.wantEnd)
			}
		})
	}
}

func TestDateTimeFormatRangeEqualsJoinedRangeParts(t *testing.T) {
	t.Parallel()

	format, err := NewForLocales(locale.List{intltest.Locale(t, "en-US")}, Options{Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle})
	if err != nil {
		t.Fatalf("New(date fields) error = %v", err)
	}
	start := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC)
	parts := mustFormatRangeToParts(t, format, start, end)
	var joined strings.Builder
	var hasStart, hasShared, hasEnd bool
	for _, part := range parts {
		joined.WriteString(part.Value)
		hasStart = hasStart || part.Source == intl.StartRange
		hasShared = hasShared || part.Source == intl.Shared
		hasEnd = hasEnd || part.Source == intl.EndRange
	}
	if got, want := joined.String(), mustFormatRange(t, format, start, end); got != want {
		t.Fatalf("joined FormatRangeToParts values = %q, want FormatRange() %q", got, want)
	}
	if !hasStart || !hasShared || !hasEnd {
		t.Fatalf("FormatRangeToParts sources start=%v shared=%v end=%v, want all present in %#v", hasStart, hasShared, hasEnd, parts)
	}
}

func ExampleDateTimeFormat_Format() {
	format, err := New("en-US", Options{Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle})
	if err != nil {
		panic(err)
	}

	fmt.Println(format.Format(time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)))

	// Output:
	// May 8, 2026
}

func ExampleDateTimeFormat_Format_timezone() {
	format, err := New("en-US", Options{TimeZone: "America/New_York", Hour: NumericFieldStyle, TimeZoneName: LongGenericTimeZoneName})
	if err != nil {
		panic(err)
	}

	fmt.Println(format.Format(time.Date(2026, time.January, 8, 12, 0, 0, 0, time.UTC)))

	// Output:
	// 7 AM Eastern Time
}

func ExampleDateTimeFormat_FormatToParts() {
	format, err := New("en-US", Options{Weekday: LongFieldStyle, Month: LongMonthStyle, Day: NumericFieldStyle, Year: NumericFieldStyle})
	if err != nil {
		panic(err)
	}

	for _, part := range format.FormatToParts(time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)) {
		fmt.Printf("%s=%q\n", part.Type, part.Value)
	}

	// Output:
	// weekday="Friday"
	// literal=", "
	// month="May"
	// literal=" "
	// day="8"
	// literal=", "
	// year="2026"
}

func TestSupportedLocalesOf(t *testing.T) {
	t.Parallel()

	requested := locale.List{intltest.Locale(t, "fr-FR"), intltest.Locale(t, "en-US-u-hc-h23"), intltest.Locale(t, "ban")}
	got, err := SupportedLocalesOf(requested, intl.Lookup)
	if err != nil {
		t.Fatalf("SupportedLocalesOf() error = %v", err)
	}
	testcontract.AssertLocaleListStrings(t, "SupportedLocalesOf()", got, []string{"fr-FR", "en-US-u-hc-h23"})
}

func TestSupportedLocalesOfPreservesUnsupportedLocaleCalendars(t *testing.T) {
	t.Parallel()

	requested := intltest.LocaleList(t, "en-US-u-ca-buddhist", "en-US-u-ca-iso8601", "en-US")
	got, err := SupportedLocalesOf(requested, "")
	if err != nil {
		t.Fatalf("SupportedLocalesOf() error = %v", err)
	}
	testcontract.AssertLocaleListStrings(t, "SupportedLocalesOf()", got, []string{"en-US-u-ca-buddhist", "en-US-u-ca-iso8601", "en-US"})
}

func TestSupportedLocalesOfErrors(t *testing.T) {
	t.Parallel()

	_, err := SupportedLocalesOf(nil, intl.LocaleMatcher("fast"))
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("SupportedLocalesOf(invalid matcher) error = %v, want intl.ErrInvalidOption", err)
	}
	testcontract.AssertOptionError(t, err, "datetimeformat", intl.InvalidOption, "localeMatcher", "fast", "en")
	testcontract.AssertOptionExpected(t, err, `one of "lookup", "best fit"`)
}

func TestDateTimeFormatSparseDateFieldsAreExecutable(t *testing.T) {
	t.Parallel()
	for _, matcher := range []string{"basic", "best fit"} {
		for _, field := range []string{"year", "month"} {
			t.Run(matcher+"/"+field, func(t *testing.T) {
				t.Parallel()
				opts := Options{FormatMatcher: FormatMatcher(matcher), Weekday: FieldStyle("long"), TimeZone: "UTC"}
				if field == "year" {
					opts.Year = NumericFieldStyle
				} else {
					opts.Month = LongMonthStyle
				}
				f, err := NewForLocales(locale.List{intltest.Locale(t, "en")}, opts)
				if err != nil {
					t.Fatal(err)
				}
				start := time.Date(2020, 1, 3, 15, 4, 5, 123000000, time.UTC)
				end := start.AddDate(1, 1, 0)
				for _, instant := range []time.Time{start, end} {
					parts := mustDateFormatToParts(t, f, instant)
					values := make(map[PartType]string)
					for _, p := range parts {
						values[p.Type] += p.Value
					}
					resolved := f.ResolvedOptions()
					if resolved.Year != "" && values[PartYear] == "" || resolved.Month != "" && values[PartMonth] == "" || resolved.Weekday != "" && values[PartWeekday] == "" {
						t.Fatalf("resolved date fields missing in parts: %+v, %#v", resolved, parts)
					}
					if field == "year" && values[PartYear] != fmt.Sprint(instant.Year()) {
						t.Fatalf("year part = %q", values[PartYear])
					}
					text := mustDateFormat(t, f, instant)
					if text != joinPartValues(parts) || strings.Contains(text, "week") {
						t.Fatalf("invalid date output %q, parts %#v", text, parts)
					}
				}
				if mustDateFormat(t, f, start) == mustDateFormat(t, f, end) {
					t.Fatal("different date fields produced identical output")
				}
				parts := mustFormatRangeToParts(t, f, start, end)
				if joinRangePartValues(parts) != mustFormatRange(t, f, start, end) {
					t.Fatal("range text differs from parts")
				}
				wantType := PartYear
				if field == "month" {
					wantType = PartMonth
				}
				seen := map[intl.RangeSource]bool{}
				for _, p := range parts {
					if p.Type == wantType {
						seen[p.Source] = true
					}
				}
				if !seen[intl.StartRange] || !seen[intl.EndRange] {
					t.Fatalf("missing endpoint fields in range: %#v", parts)
				}
			})
		}
	}
}

func TestSkeletonTieBreakAndConnectors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		tag     string
		opts    Options
		instant time.Time
		want    string
	}{
		{
			name:    "pt-PT yMMMMEEEEd keeps long month",
			tag:     "pt-PT",
			opts:    Options{Year: NumericStyle("numeric"), Month: MonthStyle("long"), Day: NumericStyle("numeric"), Weekday: FieldStyle("long"), TimeZone: "UTC"},
			instant: time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC),
			want:    "sábado, 15 de junho de 2024",
		},
		{
			name:    "fr date+tzShort uses short connector without comma",
			tag:     "fr",
			opts:    Options{TimeZone: "UTC", TimeZoneName: TimeZoneName("short")},
			instant: time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC),
			want:    "15/01/2026 UTC",
		},
		{
			name:    "en-GB date+tzShort preserves leading zeros",
			tag:     "en-GB",
			opts:    Options{TimeZone: "UTC", TimeZoneName: TimeZoneName("short")},
			instant: time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC),
			want:    "15/01/2026, UTC",
		},
		{
			name:    "en-US full date components + time uses at connector",
			tag:     "en-US",
			opts:    Options{Year: NumericStyle("numeric"), Month: MonthStyle("long"), Day: NumericStyle("numeric"), Weekday: FieldStyle("long"), Hour: NumericStyle("numeric"), Minute: NumericStyle("numeric"), TimeZone: "UTC"},
			instant: time.Date(2023, 7, 4, 0, 0, 0, 0, time.UTC),
			want:    "Tuesday, July 4, 2023 at 12:00 AM",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f, err := NewForLocales(intltest.LocaleList(t, tc.tag), tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			got := mustDateFormat(t, f, tc.instant)
			if got != tc.want {
				t.Errorf("Format = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRangeSuperFieldDisambiguation(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		opts       Options
		start, end time.Time
		want       string
	}{
		{
			name:  "yMMMMd across era adds era",
			opts:  Options{Year: NumericStyle("numeric"), Month: MonthStyle("long"), Day: NumericStyle("numeric"), TimeZone: "UTC"},
			start: time.Date(-199, 6, 1, 12, 0, 0, 0, time.UTC),
			end:   time.Date(200, 6, 1, 12, 0, 0, 0, time.UTC),
			want:  "June 1, 200 BC\u2009–\u2009June 1, 200 AD",
		},
		{
			name:  "y across era adds era without month or day",
			opts:  Options{Year: NumericStyle("numeric"), TimeZone: "UTC"},
			start: time.Date(-199, 6, 1, 12, 0, 0, 0, time.UTC),
			end:   time.Date(200, 6, 1, 12, 0, 0, 0, time.UTC),
			want:  "200 BC\u2009–\u2009200 AD",
		},
		{
			name:  "Md across year adds year",
			opts:  Options{Month: MonthStyle("numeric"), Day: NumericStyle("numeric"), TimeZone: "UTC"},
			start: time.Date(2024, 12, 31, 12, 0, 0, 0, time.UTC),
			end:   time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC),
			want:  "12/31/2024\u2009–\u20091/1/2025",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f, err := NewForLocales(intltest.LocaleList(t, "en-US"), tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			got := mustFormatRange(t, f, tc.start, tc.end)
			if got != tc.want {
				t.Errorf("FormatRange = %q, want %q", got, tc.want)
			}
			parts := mustFormatRangeToParts(t, f, tc.start, tc.end)
			if joined := joinRangePartValues(parts); joined != got {
				t.Errorf("parts join = %q, FormatRange = %q", joined, got)
			}
		})
	}
}

func TestTimeZoneUnicodeMinusShortOffsetZeroAndErrorKind(t *testing.T) {
	t.Parallel()
	t.Run("Unicode minus offset U+2212", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct{ in, want string }{
			{"\u221205:00", "-05:00"},
			{"\u22120530", "-05:30"},
			{"\u221205", "-05:00"},
			{"\u221200:00", "+00:00"},
		} {
			f, err := NewForLocales(intltest.LocaleList(t, "en-US"), Options{TimeZone: tc.in})
			if err != nil {
				t.Fatalf("New(TimeZone=%q) error = %v", tc.in, err)
			}
			if got := f.ResolvedOptions().TimeZone; got != tc.want {
				t.Errorf("TimeZone(%q) = %q, want %q", tc.in, got, tc.want)
			}
		}
	})

	t.Run("shortOffset zero emits GMT+0 while short emits GMT", func(t *testing.T) {
		t.Parallel()
		instant := time.Unix(0, 0).UTC()
		fShortOff, err := NewForLocales(intltest.LocaleList(t, "en-US"), Options{TimeZone: "UTC", TimeZoneName: TimeZoneName("shortOffset")})
		if err != nil {
			t.Fatal(err)
		}
		if got := mustDateFormat(t, fShortOff, instant); got != "1/1/1970, GMT+0" {
			t.Errorf("shortOffset UTC = %q, want %q", got, "1/1/1970, GMT+0")
		}
		fShort, err := NewForLocales(intltest.LocaleList(t, "en-US"), Options{TimeZone: "+00:00", TimeZoneName: TimeZoneName("short")})
		if err != nil {
			t.Fatal(err)
		}
		if got := mustDateFormat(t, fShort, instant); got != "1/1/1970, GMT" {
			t.Errorf("short +00:00 = %q, want %q", got, "1/1/1970, GMT")
		}
	})

	t.Run("invalid time zones return ErrInvalidOption", func(t *testing.T) {
		t.Parallel()
		for _, bad := range []string{"+25:00", "Mars/Olympus"} {
			_, err := NewForLocales(intltest.LocaleList(t, "en-US"), Options{TimeZone: bad})
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Errorf("New(TimeZone=%q) err = %v, want ErrInvalidOption", bad, err)
			}
			if errors.Is(err, errors.ErrUnsupported) {
				t.Errorf("New(TimeZone=%q) err = %v, should not match errors.ErrUnsupported", bad, err)
			}
		}
	})
}
