package datetimeformat

import (
	"slices"
	"testing"
	"time"

	intl "github.com/agentable/go-intl"
)

func TestDateTimeRangeClockLiterals(t *testing.T) {
	t.Parallel()

	a := time.Date(2026, time.March, 8, 3, 5, 0, 0, time.UTC)
	b := a.Add(time.Minute)
	opts := Options{TimeZone: "UTC", Hour: TwoDigitFieldStyle, Minute: TwoDigitFieldStyle, HourCycle: H23HourCycle}
	for _, tc := range []struct {
		tag, inner, separator, suffix string
		suffixSource                  intl.RangeSource
	}{
		{"de", ":", "–", " Uhr", intl.Shared},
		{"ja", "時", "分～", "分", intl.EndRange},
		{"th", ":", " น. – ", " น.", intl.EndRange},
	} {
		want := []RangePart{
			{Type: PartLiteral, Value: tc.inner, Source: intl.StartRange},
			{Type: PartLiteral, Value: tc.separator, Source: intl.Shared},
			{Type: PartLiteral, Value: tc.inner, Source: intl.EndRange},
			{Type: PartLiteral, Value: tc.suffix, Source: tc.suffixSource},
		}
		f, err := New(tc.tag, opts)
		if err != nil {
			t.Fatal(err)
		}
		for _, pair := range [][2]time.Time{{a, b}, {b, a}} {
			parts := f.FormatRangeToParts(pair[0], pair[1])
			got := slices.DeleteFunc(parts, func(p RangePart) bool { return p.Type != PartLiteral })
			if !slices.Equal(got, want) {
				t.Errorf("%s: literals = %v, want %v", tc.tag, got, want)
			}
		}
	}
}

func TestDateTimeRangeHourSuffix(t *testing.T) {
	t.Parallel()

	a := time.Date(2024, time.January, 15, 10, 15, 0, 0, time.UTC)
	b := a.Add(90 * time.Minute)
	for _, tc := range []struct {
		tag                       string
		cycle                     HourCycle
		period                    FieldStyle
		prefix, separator, suffix string
		source                    intl.RangeSource
	}{
		{"ko", H23HourCycle, "", "", " ~ ", "시", intl.Shared},
		{"zh-Hant-HK", H12HourCycle, LongFieldStyle, "上午", "–", "時", intl.Shared},
		{"ja", H23HourCycle, "", "", "時～", "時", intl.EndRange},
		{"hy", H12HourCycle, LongFieldStyle, "առավոտյան ", "–ից ", "-ը", intl.EndRange},
	} {
		f, err := New(tc.tag, Options{
			TimeZone: "UTC", Hour: NumericFieldStyle, HourCycle: tc.cycle, DayPeriod: tc.period,
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, pair := range [][2]time.Time{{a, b}, {b, a}} {
			start, end := pair[0], pair[1]
			want := tc.prefix + start.Format("15") + tc.separator + end.Format("15") + tc.suffix
			parts := f.FormatRangeToParts(start, end)
			if got := f.FormatRange(start, end); got != want || joinRangePartValues(parts) != want {
				t.Errorf("%s: range = %q, parts %v, want %q", tc.tag, got, parts, want)
			}
			suffix := RangePart{Type: PartLiteral, Value: tc.suffix, Source: tc.source}
			if len(parts) == 0 || parts[len(parts)-1] != suffix {
				t.Errorf("%s: parts = %v, want suffix %v", tc.tag, parts, suffix)
			}
		}
	}
}

func TestDateTimeRangeTextAndPartsShareExecutionDecisions(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, time.May, 8, 9, 7, 6, 123_000_000, time.UTC)
	for _, localeName := range []string{"en-US", "fr-FR", "zh-CN"} {
		for _, tc := range []struct {
			name       string
			options    Options
			start, end time.Time
		}{
			{name: "cross-day date interval", options: Options{Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle, TimeZone: "UTC"}, start: base, end: base.AddDate(0, 0, 2)},
			{name: "time interval", options: Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Second: TwoDigitFieldStyle, TimeZone: "UTC"}, start: base, end: base.Add(2*time.Hour + 3*time.Minute)},
			{name: "date-time interval", options: Options{DateStyle: MediumStyle, TimeStyle: ShortStyle, TimeZone: "UTC"}, start: base, end: base.Add(2 * time.Hour)},
			{name: "cross-month fallback", options: Options{DateStyle: FullStyle, TimeStyle: ShortStyle, TimeZone: "UTC"}, start: base, end: base.AddDate(0, 1, 0)},
			{name: "cross-year fallback", options: Options{DateStyle: MediumStyle, TimeStyle: ShortStyle, TimeZone: "UTC"}, start: base, end: base.AddDate(1, 0, 0)},
			{name: "DST boundary", options: Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, TimeZone: "America/New_York"}, start: time.Date(2026, time.March, 8, 6, 30, 0, 0, time.UTC), end: time.Date(2026, time.March, 8, 7, 30, 0, 0, time.UTC)},
			{name: "fixed offset", options: Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, TimeZone: "+05:30"}, start: base, end: base.Add(2 * time.Hour)},
			{name: "reversed", options: Options{Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle, TimeZone: "UTC"}, start: base.AddDate(1, 0, 0), end: base},
			{name: "equal", options: Options{Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle, TimeZone: "UTC"}, start: base, end: base},
		} {
			t.Run(localeName+"/"+tc.name, func(t *testing.T) {
				t.Parallel()

				format, err := New(localeName, tc.options)
				if err != nil {
					t.Fatal(err)
				}
				text := format.FormatRange(tc.start, tc.end)
				parts := format.FormatRangeToParts(tc.start, tc.end)
				if joined := joinRangePartValues(parts); joined != text {
					t.Fatalf("joined range parts = %q, want text %q; parts=%#v", joined, text, parts)
				}
				for _, part := range parts {
					switch part.Source {
					case intl.StartRange, intl.EndRange, intl.Shared:
					default:
						t.Fatalf("range part has invalid source: %#v", part)
					}
				}
			})
		}
	}
}

func TestDateTimeRangeProgramsCompileLazily(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{
		Year:     NumericFieldStyle,
		Month:    ShortMonthStyle,
		Day:      NumericFieldStyle,
		Hour:     NumericFieldStyle,
		Minute:   TwoDigitFieldStyle,
		TimeZone: "UTC",
	})
	if err != nil {
		t.Fatal(err)
	}
	record := format.ensureRangeRecord()
	for field, program := range record.dateFields {
		if program != nil && len(program) == 0 {
			t.Errorf("date interval field %d has no compiled program", field)
		}
	}
	for field, program := range record.timeFields {
		if program != nil && len(program) == 0 {
			t.Errorf("time interval field %d has no compiled program", field)
		}
	}
	if len(record.fallback) == 0 {
		t.Error("range fallback has no compiled program")
	}
}
