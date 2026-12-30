package datetimeformat

import (
	"slices"
	"testing"
	"time"

	intl "github.com/agentable/go-intl"
)

func TestChineseRangeMonth(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		month    time.Month
		day, end int
		style    MonthStyle
		want     string
	}{
		{1, 12, 13, LongMonthStyle, "2024年1月12日\u2009–\u200913日"},
		{11, 2, 13, LongMonthStyle, "2024年11月2日\u2009–\u200913日"},
		{2, 28, 29, NarrowMonthStyle, "2024年2月28日\u2009–\u200929日"},
	} {
		f, err := New("zh", Options{TimeZone: "UTC", Year: NumericFieldStyle, Month: tc.style, Day: NumericFieldStyle})
		if err != nil {
			t.Fatal(err)
		}
		a := time.Date(2024, tc.month, tc.day, 12, 0, 0, 0, time.UTC)
		b := time.Date(2024, tc.month, tc.end, 12, 0, 0, 0, time.UTC)
		if got := f.FormatRange(a, b); got != tc.want {
			t.Errorf("range = %q, want %q", got, tc.want)
		}
		if got := string(f.AppendFormatRange([]byte(">"), a, b)); got != ">"+tc.want {
			t.Errorf("append = %q", got)
		}
		for _, pair := range [][2]time.Time{{a, b}, {b, a}} {
			parts := f.FormatRangeToParts(pair[0], pair[1])
			fields := slices.DeleteFunc(parts, func(p RangePart) bool { return p.Type != PartMonth && p.Type != PartDay })
			want := []RangePart{
				{Type: PartMonth, Value: a.Format("1月"), Source: intl.Shared},
				{Type: PartDay, Value: pair[0].Format("2"), Source: intl.StartRange},
				{Type: PartDay, Value: pair[1].Format("2"), Source: intl.EndRange},
			}
			if !slices.Equal(fields, want) {
				t.Errorf("fields = %v, want %v", fields, want)
			}
		}
	}
}

func TestChineseRangeWithAdditionalFields(t *testing.T) {
	t.Parallel()
	start := time.Date(2024, 2, 28, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		opts Options
		days int
		want string
	}{
		{Options{FormatMatcher: BasicFormatMatcher}, 2, "2024年2月28日\u2009–\u20093月1日"},
		{Options{Weekday: ShortFieldStyle}, 1, "2024年2月28日周三\u2009–\u20092月29日周四"},
		{Options{NumberingSystem: "hanidec"}, 1, "二〇二四年二月二八日\u2009–\u2009二九日"},
		{Options{NumberingSystem: "arab"}, 1, "٢٠٢٤年٢月٢٨日\u2009–\u2009٢٩日"},
		{Options{Era: ShortFieldStyle}, 1, "公元2024年2月28–29日"},
	} {
		tc.opts.TimeZone = "UTC"
		tc.opts.Year, tc.opts.Month, tc.opts.Day = NumericFieldStyle, LongMonthStyle, NumericFieldStyle
		f, err := New("zh", tc.opts)
		if err != nil {
			t.Fatal(err)
		}
		end := start.AddDate(0, 0, tc.days)
		parts := f.FormatRangeToParts(start, end)
		if got := f.FormatRange(start, end); got != tc.want || joinRangePartValues(parts) != tc.want {
			t.Errorf("range = %q, parts %v, want %q", got, parts, tc.want)
		}
		if got := string(f.AppendFormatRange([]byte(">"), start, end)); got != ">"+tc.want {
			t.Errorf("append = %q, want %q", got, ">"+tc.want)
		}
	}
}

func TestDateRangeUnitSource(t *testing.T) {
	t.Parallel()
	a := time.Date(2024, 2, 28, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		tag    string
		opt    Options
		end    time.Time
		suffix string
		source intl.RangeSource
	}{
		{"zh", Options{Day: NumericFieldStyle}, a.AddDate(0, 0, 1), "日", intl.Shared},
		{"zh", Options{Month: NumericMonthStyle}, a.AddDate(0, 1, 0), "月", intl.Shared},
		{"zh-Hant", Options{Month: NumericMonthStyle}, a.AddDate(0, 1, 0), "月", intl.EndRange},
		{"zh", Options{Year: NumericFieldStyle}, a.AddDate(1, 0, 0), "年", intl.Shared},
		{"zh-Hans-u-ca-iso8601", Options{DateStyle: MediumStyle}, a.AddDate(0, 0, 1), "日", intl.Shared},
		{"ja", Options{Day: NumericFieldStyle}, a.AddDate(0, 0, 1), "日", intl.EndRange},
	} {
		tc.opt.TimeZone = "UTC"
		f, err := New(tc.tag, tc.opt)
		if err != nil {
			t.Fatal(err)
		}
		for _, pair := range [][2]time.Time{{a, tc.end}, {tc.end, a}} {
			parts := f.FormatRangeToParts(pair[0], pair[1])
			want := RangePart{Type: PartLiteral, Value: tc.suffix, Source: tc.source}
			if len(parts) == 0 || parts[len(parts)-1] != want {
				t.Errorf("%s: %v, want suffix %v", tc.tag, parts, want)
			}
		}
	}
}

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
