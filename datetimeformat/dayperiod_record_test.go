package datetimeformat

import (
	"encoding/json/v2"
	"slices"
	"testing"
	"time"

	intl "github.com/agentable/go-intl"
)

func TestDayPeriodWithZone(t *testing.T) {
	t.Parallel()
	noon := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	for _, matcher := range []FormatMatcher{BestFitFormatMatcher, BasicFormatMatcher} {
		for _, tag := range []string{"en", "zh-Hant"} {
			for _, width := range []FieldStyle{LongFieldStyle, ShortFieldStyle, NarrowFieldStyle} {
				f, err := New(tag, Options{TimeZone: "UTC", FormatMatcher: matcher, DayPeriod: width, TimeZoneName: ShortGenericTimeZoneName})
				if err != nil {
					t.Fatal(err)
				}
				r := f.ResolvedOptions()
				if r.DayPeriod == "" || r.TimeZoneName == "" || r.Hour != "" || r.Minute != "" {
					t.Errorf("%s %s %s: %q, resolved %+v", tag, matcher, width, f.Format(noon), r)
				}
				evening := noon.Add(7 * time.Hour)
				parts := f.FormatRangeToParts(noon, evening)
				assertRangePartsHaveEndpoints(t, parts)
				if f.Format(noon) == f.Format(evening) || joinPartValues(f.FormatToParts(noon)) != f.Format(noon) ||
					string(f.AppendFormatRange([]byte("!"), noon, evening)) != "!"+joinRangePartValues(parts) {
					t.Errorf("%s %s %s lost period: %v", tag, matcher, width, f.FormatToParts(noon))
				}
			}
		}
	}
}

func TestDayPeriodRecordAndParts(t *testing.T) {
	t.Parallel()

	morning := time.Date(2020, 1, 1, 1, 0, 0, 0, time.UTC)
	afternoon := morning.Add(12 * time.Hour)
	tests := []struct {
		name  string
		opts  Options
		width FieldStyle
		parts []Part
	}{
		{"automatic hour", Options{Hour: NumericFieldStyle}, "", []Part{{Type: PartHour, Value: "1"}, {Type: PartLiteral, Value: " "}, {Type: PartDayPeriod, Value: "AM"}}},
		{"automatic style", Options{TimeStyle: ShortStyle}, "", []Part{{Type: PartHour, Value: "1"}, {Type: PartLiteral, Value: ":"}, {Type: PartMinute, Value: "00"}, {Type: PartLiteral, Value: " "}, {Type: PartDayPeriod, Value: "AM"}}},
		{"flexible long", Options{Hour: NumericFieldStyle, DayPeriod: LongFieldStyle}, LongFieldStyle, []Part{{Type: PartHour, Value: "1"}, {Type: PartLiteral, Value: " "}, {Type: PartDayPeriod, Value: "in the morning"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			opts := tc.opts
			opts.TimeZone = "UTC"
			f, err := New("en-US", opts)
			if err != nil {
				t.Fatal(err)
			}
			data, err := json.Marshal(f.ResolvedOptions())
			if err != nil {
				t.Fatal(err)
			}
			var record map[string]any
			if err := json.Unmarshal(data, &record); err != nil {
				t.Fatal(err)
			}
			gotWidth, present := record["dayPeriod"]
			if tc.width == "" && present {
				t.Fatalf("automatic AM/PM leaked into resolved dayPeriod: %s", data)
			}
			if tc.width != "" && (!present || gotWidth != string(tc.width)) {
				t.Fatalf("dayPeriod = %v, present=%v, want %q", gotWidth, present, tc.width)
			}
			parts := f.FormatToParts(morning)
			if !slices.Equal(parts, tc.parts) {
				t.Fatalf("FormatToParts = %#v, want %#v", parts, tc.parts)
			}
			var joined string
			for _, part := range parts {
				joined += part.Value
			}
			if got := f.Format(morning); got != joined {
				t.Fatalf("Format = %q, parts join = %q", got, joined)
			}
			rangeParts := f.FormatRangeToParts(morning, afternoon)
			var rangeText string
			var periods []RangePart
			for _, part := range rangeParts {
				rangeText += part.Value
				if part.Type == PartDayPeriod {
					periods = append(periods, part)
				}
			}
			wantPeriods := []RangePart{{Type: PartDayPeriod, Value: "AM", Source: intl.StartRange}, {Type: PartDayPeriod, Value: "PM", Source: intl.EndRange}}
			if tc.width != "" {
				wantPeriods[0].Value = "in the morning"
				wantPeriods[1].Value = "in the afternoon"
			}
			if !slices.Equal(periods, wantPeriods) {
				t.Fatalf("range dayPeriod parts = %#v, want %#v", periods, wantPeriods)
			}
			if got := f.FormatRange(morning, afternoon); got != rangeText {
				t.Fatalf("FormatRange = %q, parts join = %q", got, rangeText)
			}
		})
	}
}

func TestDayPeriodInheritance(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		tag  string
		hour int
		want string
	}{
		{"en-GB", 0, "midnight"},
		{"en-GB", 12, "noon"},
		{"en-GB", 19, "in the evening"},
		{"fr-CA", 12, "midi"},
		{"fr-CA", 19, "du soir"},
		{"zh-Hant", 12, "中午"},
		{"zh-Hant", 19, "晚上"},
	} {
		f, err := New(tc.tag, Options{TimeZone: "UTC", DayPeriod: LongFieldStyle})
		if err != nil {
			t.Fatal(err)
		}
		at := time.Date(2026, 5, 8, tc.hour, 0, 0, 0, time.UTC)
		if got := f.Format(at); got != tc.want {
			t.Errorf("%s at %d:00 = %q, want %q", tc.tag, tc.hour, got, tc.want)
		}
		if got := f.FormatToParts(at); !slices.Equal(got, []Part{{Type: PartDayPeriod, Value: tc.want}}) {
			t.Errorf("%s at %d:00 parts = %v", tc.tag, tc.hour, got)
		}
	}
}

func TestDayPeriodWithMinute(t *testing.T) {
	t.Parallel()
	for _, matcher := range []FormatMatcher{BasicFormatMatcher, BestFitFormatMatcher} {
		for _, tc := range []struct {
			cycle   HourCycle
			weekday FieldStyle
			second  NumericStyle
			hour    string
		}{
			{H23HourCycle, "", "", "0"},
			{H24HourCycle, ShortFieldStyle, TwoDigitFieldStyle, "24"},
		} {
			t.Run(string(matcher)+"/"+string(tc.cycle), func(t *testing.T) {
				t.Parallel()
				f, err := New("en-US", Options{
					TimeZone: "UTC", FormatMatcher: matcher, HourCycle: tc.cycle,
					DayPeriod: ShortFieldStyle, Minute: TwoDigitFieldStyle,
					Weekday: tc.weekday, Second: tc.second,
				})
				if err != nil {
					t.Fatal(err)
				}
				r := f.ResolvedOptions()
				if r.Minute != TwoDigitFieldStyle || r.DayPeriod != ShortFieldStyle ||
					r.HourCycle != tc.cycle || r.Second != tc.second || r.Weekday != tc.weekday {
					t.Errorf("resolved = %+v", r)
				}
				for _, minute := range []int{7, 8} {
					at := time.Date(2026, 5, 8, 0, minute, 8, 0, time.UTC)
					parts := f.FormatToParts(at)
					for _, want := range []Part{
						{Type: PartDayPeriod, Value: "in the morning"},
						{Type: PartMinute, Value: at.Format("04")},
						{Type: PartHour, Value: tc.hour},
					} {
						if !slices.Contains(parts, want) {
							t.Errorf("parts = %v, missing %v", parts, want)
						}
					}
					if text := f.Format(at); text != joinPartValues(parts) {
						t.Errorf("text = %q, parts = %v", text, parts)
					}
				}
			})
		}
	}
}

func TestDayPeriodDisplayPrecision(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name                       string
		opts                       Options
		hour, minute, second, nano int
		want                       string
	}{
		{"hour ignores minute", Options{Hour: NumericFieldStyle}, 12, 1, 0, 0, "12 noon"},
		{"minute ignores second", Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle}, 12, 0, 1, 0, "12:00 noon"},
		{"second before noon", Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Second: TwoDigitFieldStyle}, 11, 59, 59, 0, "11:59:59 in the morning"},
		{"exact noon", Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Second: TwoDigitFieldStyle}, 12, 0, 0, 0, "12:00:00 noon"},
		{"second after noon", Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Second: TwoDigitFieldStyle}, 12, 0, 1, 0, "12:00:01 in the afternoon"},
		{"last second", Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Second: TwoDigitFieldStyle}, 12, 0, 59, 0, "12:00:59 in the afternoon"},
		{"minute after noon", Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Second: TwoDigitFieldStyle}, 12, 1, 0, 0, "12:01:00 in the afternoon"},
		{"only period", Options{}, 12, 1, 1, 0, "noon"},
		{"fraction one", Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Second: TwoDigitFieldStyle, FractionalSecondDigits: 1}, 12, 0, 0, 100000000, "12:00:00.1 noon"},
		{"fraction two", Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Second: TwoDigitFieldStyle, FractionalSecondDigits: 2}, 12, 0, 0, 10000000, "12:00:00.01 noon"},
		{"fraction three", Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Second: TwoDigitFieldStyle, FractionalSecondDigits: 3}, 12, 0, 0, 1000000, "12:00:00.001 noon"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := tc.opts
			opts.TimeZone = "UTC"
			opts.DayPeriod = LongFieldStyle
			f, err := New("en", opts)
			if err != nil {
				t.Fatal(err)
			}
			instant := time.Date(2026, 1, 1, tc.hour, tc.minute, tc.second, tc.nano, time.UTC)
			got := f.Format(instant)
			if got != tc.want {
				t.Errorf("Format = %q, want %q", got, tc.want)
			}
			var joined string
			for _, part := range f.FormatToParts(instant) {
				joined += part.Value
			}
			if joined != tc.want {
				t.Errorf("parts join = %q, want %q", joined, tc.want)
			}
		})
	}
}

func TestDayPeriodPrecisionRanges(t *testing.T) {
	t.Parallel()
	noon := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name       string
		opts       Options
		start, end time.Time
		want       []RangePart
	}{
		{"forward", Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Second: TwoDigitFieldStyle}, noon, noon.Add(time.Second), []RangePart{{Type: PartDayPeriod, Value: "noon", Source: intl.StartRange}, {Type: PartDayPeriod, Value: "in the afternoon", Source: intl.EndRange}}},
		{"reverse", Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Second: TwoDigitFieldStyle}, noon.Add(time.Second), noon, []RangePart{{Type: PartDayPeriod, Value: "in the afternoon", Source: intl.StartRange}, {Type: PartDayPeriod, Value: "noon", Source: intl.EndRange}}},
		{"equal", Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Second: TwoDigitFieldStyle}, noon, noon, []RangePart{{Type: PartDayPeriod, Value: "noon", Source: intl.Shared}}},
		{"hidden minute", Options{Hour: NumericFieldStyle}, noon, noon.Add(time.Minute), []RangePart{{Type: PartDayPeriod, Value: "noon", Source: intl.Shared}}},
		{"shared hour", Options{Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle}, noon.Add(time.Minute), noon.Add(2 * time.Minute), []RangePart{{Type: PartDayPeriod, Value: "in the afternoon", Source: intl.Shared}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := tc.opts
			opts.TimeZone = "UTC"
			opts.DayPeriod = LongFieldStyle
			f, err := New("en", opts)
			if err != nil {
				t.Fatal(err)
			}
			var text string
			var periods []RangePart
			for _, p := range f.FormatRangeToParts(tc.start, tc.end) {
				text += p.Value
				if p.Type == PartDayPeriod {
					periods = append(periods, p)
				}
			}
			if !slices.Equal(periods, tc.want) {
				t.Errorf("periods = %#v, want %#v", periods, tc.want)
			}
			if got := f.FormatRange(tc.start, tc.end); got != text {
				t.Errorf("FormatRange = %q, parts join = %q", got, text)
			}
		})
	}
}

func TestDayPeriodSelectedFieldsAndLocales(t *testing.T) {
	t.Parallel()
	for _, tag := range []string{"en", "fr"} {
		for _, opts := range []Options{
			{}, {Minute: NumericFieldStyle}, {Second: NumericFieldStyle}, {Hour: NumericFieldStyle, Second: NumericFieldStyle},
		} {
			opts.TimeZone = "UTC"
			opts.DayPeriod = LongFieldStyle
			if tag == "fr" {
				opts.Hour = NumericFieldStyle
				opts.Hour12 = new(true)
			}
			f, err := New(tag, opts)
			if err != nil {
				t.Fatal(err)
			}
			for _, clock := range [][3]int{{12, 0, 0}, {12, 1, 1}, {0, 0, 0}, {0, 0, 1}, {23, 59, 59}} {
				instant := time.Date(2026, 1, 1, clock[0], clock[1], clock[2], 0, time.UTC)
				minute, second := clock[1], clock[2]
				// Presence in the selected full program, not in the requested options.
				var hasMinute, hasSecond bool
				for _, token := range f.pattern.timeProgram {
					hasMinute = hasMinute || token.field == 'm'
					hasSecond = hasSecond || token.field == 's'
				}
				if !hasMinute {
					minute = 0
				}
				if !hasSecond {
					second = 0
				}
				want := "in the afternoon"
				if tag == "fr" {
					want = "de l’après-midi"
				}
				if clock[0] == 12 && minute == 0 && second == 0 {
					want = "noon"
					if tag == "fr" {
						want = "midi"
					}
				}
				if clock[0] == 0 {
					want = "in the morning"
					if tag == "fr" {
						want = "du matin"
					}
					if minute == 0 && second == 0 {
						want = "midnight"
						if tag == "fr" {
							want = "minuit"
						}
					}
				}
				if clock[0] == 23 {
					want = "at night"
					if tag == "fr" {
						want = "du soir"
					}
				}
				var got string
				for _, part := range f.FormatToParts(instant) {
					if part.Type == PartDayPeriod {
						got = part.Value
					}
				}
				if got != want {
					t.Errorf("%s %s %v: period = %q, want %q", tag, f.pattern.time, clock, got, want)
				}
			}
		}
	}
}

func TestWeekdayFlexibleDayPeriodRange(t *testing.T) {
	t.Parallel()
	f, err := New("lo", Options{
		TimeZone: "UTC", HourCycle: H23HourCycle, Weekday: ShortFieldStyle,
		Hour: TwoDigitFieldStyle, DayPeriod: ShortFieldStyle,
	})
	if err != nil {
		t.Fatal(err)
	}
	a := time.Date(2026, 5, 8, 15, 0, 0, 0, time.UTC)
	b := a.Add(2 * time.Hour)
	for _, tc := range []struct {
		start, end  time.Time
		first, last string
	}{
		{a, b, "ຕອນບ່າຍ", "ຕອນແລງ"},
		{b, a, "ຕອນແລງ", "ຕອນບ່າຍ"},
	} {
		var got []RangePart
		for _, p := range f.FormatRangeToParts(tc.start, tc.end) {
			if p.Type == PartDayPeriod {
				got = append(got, p)
			}
		}
		want := []RangePart{
			{Type: PartDayPeriod, Value: tc.first, Source: intl.StartRange},
			{Type: PartDayPeriod, Value: tc.last, Source: intl.EndRange},
		}
		if !slices.Equal(got, want) {
			t.Errorf("periods in %q = %v, want %v", f.FormatRange(tc.start, tc.end), got, want)
		}
	}
}

func TestOvernightPeriodStart(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		tag           string
		hour          int
		before, after string
	}{{"ja", 23, "夜", "夜中"}, {"ru", 22, "вечера", "ночи"}} {
		f, err := New(tc.tag, Options{TimeZone: "UTC", HourCycle: "h12", Hour: "numeric", Minute: "2-digit", Second: "2-digit", DayPeriod: "long"})
		if err != nil {
			t.Fatal(err)
		}
		start := time.Date(2026, 5, 8, tc.hour, 0, 0, 0, time.UTC)
		for i, want := range []string{tc.before, tc.after, tc.after} {
			at := start.Add(time.Duration(i-1) * time.Second)
			var periods []string
			for _, p := range f.FormatToParts(at) {
				if p.Type == PartDayPeriod {
					periods = append(periods, p.Value)
				}
			}
			if !slices.Equal(periods, []string{want}) {
				t.Errorf("%s %v: day periods = %q, want %q", tc.tag, at, periods, want)
			}
		}
	}
}
