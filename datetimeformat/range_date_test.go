package datetimeformat

import (
	"slices"
	"strconv"
	"testing"
	"time"

	intl "github.com/agentable/go-intl"
)

// Node v26.15.0 (ICU 78.3) repeats "M 2026, 3 AM" for March 8 to May 11.
// Recheck when refreshing interval data. Keep both days even with a year.
func TestDateRangeMonthAndClockIncludeBothDays(t *testing.T) {
	t.Parallel()

	march := time.Date(2026, time.March, 8, 3, 5, 0, 0, time.UTC)
	may := march.AddDate(0, 2, 3)
	narrow := Options{Month: NarrowMonthStyle, Hour: NumericFieldStyle}
	withYear := narrow
	withYear.Year = NumericFieldStyle
	for _, tc := range []struct {
		opts       Options
		start, end time.Time
		want       string
	}{
		{narrow, march, may, "M 8, 3 AM – M 11, 3 AM"},
		{narrow, may, march, "M 11, 3 AM – M 8, 3 AM"},
		{narrow, march, march.AddDate(0, 2, 0), "M 8, 3 AM – M 8, 3 AM"},
		{withYear, march, may, "M 8, 2026, 3 AM – M 11, 2026, 3 AM"},
		{withYear, may, march, "M 11, 2026, 3 AM – M 8, 2026, 3 AM"},
		{withYear, march, march.AddDate(0, 0, 3), "M 8, 2026, 3 AM – M 11, 2026, 3 AM"},
		{Options{Month: NarrowMonthStyle, Minute: NumericFieldStyle}, march, may, "M 8, 5 – M 11, 5"},
		{Options{Month: NarrowMonthStyle, FractionalSecondDigits: 3}, march, may, "M 8, 000 – M 11, 000"},
		{Options{Month: LongMonthStyle, Hour: NumericFieldStyle}, march, may, "March 8 at 3 AM – May 11 at 3 AM"},
	} {
		opts := tc.opts
		opts.TimeZone = "UTC"
		f, err := New("en-US", opts)
		if err != nil {
			t.Fatal(err)
		}
		parts := f.FormatRangeToParts(tc.start, tc.end)
		if got := f.FormatRange(tc.start, tc.end); got != tc.want || joinRangePartValues(parts) != tc.want ||
			string(f.AppendFormatRange([]byte("at "), tc.start, tc.end)) != "at "+tc.want {
			t.Errorf("range = %q, parts %v, want %q", got, parts, tc.want)
		}
		days := slices.DeleteFunc(parts, func(p RangePart) bool { return p.Type != PartDay })
		want := []RangePart{
			{Type: PartDay, Value: strconv.Itoa(tc.start.Day()), Source: intl.StartRange},
			{Type: PartDay, Value: strconv.Itoa(tc.end.Day()), Source: intl.EndRange},
		}
		if !slices.Equal(days, want) {
			t.Errorf("days = %v, want %v", days, want)
		}
	}
}

func TestDateRangeMonthPrecisionWithoutDay(t *testing.T) {
	t.Parallel()

	march := time.Date(2026, time.March, 8, 3, 5, 0, 0, time.UTC)
	may := march.AddDate(0, 2, 3)
	for _, tc := range []struct {
		opts Options
		end  time.Time
	}{
		{Options{Month: NarrowMonthStyle}, may},
		{Options{Month: NarrowMonthStyle, TimeZoneName: ShortOffsetTimeZoneName}, may},
		{Options{Month: LongMonthStyle, Hour: NumericFieldStyle}, may},
		{Options{Month: NarrowMonthStyle, Hour: NumericFieldStyle}, may.AddDate(1, 0, 0)},
	} {
		opts := tc.opts
		opts.TimeZone, opts.Year = "UTC", NumericFieldStyle
		f, err := New("en-US", opts)
		if err != nil {
			t.Fatal(err)
		}
		parts := f.FormatRangeToParts(march, tc.end)
		assertRangePartsHaveEndpoints(t, parts)
		if slices.ContainsFunc(parts, func(p RangePart) bool { return p.Type == PartDay }) {
			t.Errorf("unexpected day in %v", parts)
		}
	}
}

func TestDateRangePreservesDistinctFields(t *testing.T) {
	t.Parallel()

	may := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	june := time.Date(2026, time.June, 12, 0, 0, 0, 0, time.UTC)
	bce := time.Date(0, time.June, 10, 0, 0, 0, 0, time.UTC)
	withEra := Options{
		Weekday: ShortFieldStyle, Era: ShortFieldStyle, Year: NumericFieldStyle,
		Month: ShortMonthStyle, Day: NumericFieldStyle,
	}
	numeric := withEra
	numeric.Month = NumericMonthStyle

	for _, tc := range []struct {
		locale string
		opts   Options
		end    time.Time
	}{
		{"sw", Options{DateStyle: MediumStyle}, june},
		{"sw", Options{Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle}, june},
		{"az", withEra, bce},
		{"fi", withEra, bce},
		{"it", numeric, bce},
		{"hy", withEra, bce},
	} {
		name := tc.locale
		if tc.opts.DateStyle != "" {
			name += "/" + string(tc.opts.DateStyle)
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			opts := tc.opts
			opts.TimeZone = "UTC"
			opts.Calendar = "gregory"
			f, err := New(tc.locale, opts)
			if err != nil {
				t.Fatal(err)
			}
			for _, pair := range [][2]time.Time{{may, tc.end}, {tc.end, may}} {
				start, end := pair[0], pair[1]
				parts := f.FormatRangeToParts(start, end)
				text := f.FormatRange(start, end)
				if text != joinRangePartValues(parts) || "on "+text != string(f.AppendFormatRange([]byte("on "), start, end)) {
					t.Errorf("inconsistent range %q and parts %v", text, parts)
				}

				var want []RangePart
				for i, source := range []intl.RangeSource{intl.StartRange, intl.EndRange} {
					for _, p := range f.FormatToParts(pair[i]) {
						if p.Type != PartLiteral {
							want = append(want, RangePart{Type: p.Type, Value: p.Value, Source: source})
						}
					}
				}
				got := slices.DeleteFunc(parts, func(p RangePart) bool { return p.Type == PartLiteral })
				if !slices.Equal(got, want) {
					t.Errorf("fields in %q = %v, want %v", text, got, want)
				}
			}
		})
	}
}

func TestDateRangePreservesEra(t *testing.T) {
	t.Parallel()

	for _, matcher := range []FormatMatcher{BasicFormatMatcher, BestFitFormatMatcher} {
		opts := Options{TimeZone: "UTC", FormatMatcher: matcher, Year: NumericFieldStyle, Era: ShortFieldStyle}
		for _, tc := range []struct {
			locale     string
			start, end int
			want       string
		}{
			{"en-u-ca-iso8601", -1, 0, "BC 2 – BC 1"},
			{"en-u-ca-iso8601", 0, -1, "BC 1 – BC 2"},
			{"en-u-ca-iso8601", 1, 2, "AD 1 – AD 2"},
			{"en-u-ca-iso8601", 2, 1, "AD 2 – AD 1"},
			{"en-u-ca-iso8601", 0, 1, "BC 1 – AD 1"},
			{"en-u-ca-iso8601", 1, 0, "AD 1 – BC 1"},
			{"en", -1, 0, "2 – 1 BC"},
		} {
			f, err := New(tc.locale, opts)
			if err != nil {
				t.Fatal(err)
			}
			start := time.Date(tc.start, 1, 1, 0, 0, 0, 0, time.UTC)
			end := time.Date(tc.end, 1, 1, 0, 0, 0, 0, time.UTC)
			parts := f.FormatRangeToParts(start, end)
			if got := f.FormatRange(start, end); got != tc.want || joinRangePartValues(parts) != tc.want ||
				string(f.AppendFormatRange([]byte("in "), start, end)) != "in "+tc.want {
				t.Errorf("%s %s range = %q, parts %v, want %q", tc.locale, matcher, got, parts, tc.want)
			}
			checkRangeEras(t, parts, tc.locale == "en")
		}
	}
}

func checkRangeEras(t *testing.T, parts []RangePart, shared bool) {
	t.Helper()
	eras := slices.DeleteFunc(parts, func(p RangePart) bool { return p.Type != PartEra })
	if shared {
		if len(eras) != 1 || eras[0].Source != intl.Shared {
			t.Errorf("want a shared era, got %v", eras)
		}
	} else if len(eras) != 2 || eras[0].Source != intl.StartRange || eras[1].Source != intl.EndRange {
		t.Errorf("want an era per endpoint, got %v", eras)
	}
}

func TestISODateRangeWithEraAndNumericMonth(t *testing.T) {
	t.Parallel()
	jan := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	feb := jan.AddDate(0, 1, 0)
	for _, tc := range []struct {
		weekday       FieldStyle
		day           NumericStyle
		first, second string
	}{
		{"", "", "2026-01", "2026-02"},
		{ShortFieldStyle, NumericFieldStyle, "2026-01-02, Fri", "2026-02-02, Mon"},
	} {
		f, err := New("en-u-ca-iso8601", Options{
			TimeZone: "UTC", Era: ShortFieldStyle, Year: NumericFieldStyle,
			Month: NumericMonthStyle, Weekday: tc.weekday, Day: tc.day,
		})
		if err != nil {
			t.Fatal(err)
		}
		if got := f.Format(jan); got != "AD "+tc.first || f.ResolvedOptions().Month != TwoDigitMonthStyle {
			t.Errorf("January = %q, resolved to %+v", got, f.ResolvedOptions())
		}
		for _, pair := range []struct {
			a, b time.Time
			want string
		}{
			{jan, feb, "AD " + tc.first + " – " + tc.second},
			{feb, jan, "AD " + tc.second + " – " + tc.first},
		} {
			parts := f.FormatRangeToParts(pair.a, pair.b)
			if got := f.FormatRange(pair.a, pair.b); got != pair.want || joinRangePartValues(parts) != pair.want {
				t.Errorf("range = %q, want %q, parts %v", got, pair.want, parts)
			}
			checkRangeEras(t, parts, true)
		}
		bce := jan.AddDate(-2026, 0, 0)
		checkRangeEras(t, f.FormatRangeToParts(bce, jan), false)
		checkRangeEras(t, f.FormatRangeToParts(jan, bce), false)
	}
}

func TestDateRangeSharesMatchingMonth(t *testing.T) {
	t.Parallel()

	f, err := New("sw", Options{TimeZone: "UTC", DateStyle: MediumStyle})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 4)
	parts := f.FormatRangeToParts(start, end)
	got := slices.DeleteFunc(parts, func(p RangePart) bool { return p.Type == PartLiteral })
	want := []RangePart{
		{Type: PartDay, Value: "8", Source: intl.StartRange},
		{Type: PartDay, Value: "12", Source: intl.EndRange},
		{Type: PartMonth, Value: "Mei", Source: intl.Shared},
		{Type: PartYear, Value: "2026", Source: intl.Shared},
	}
	if !slices.Equal(got, want) {
		t.Errorf("fields in %q = %v, want %v", f.FormatRange(start, end), got, want)
	}
}
