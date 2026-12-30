package datetimeformat

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/testprocess"
)

func TestDateTimeFormatRangeCollapsesWhenSelectedYearRecordMakesLowerFieldsIrrelevant(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{
		Year:     NumericFieldStyle,
		TimeZone: "UTC",
	})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, time.March, 8, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC)

	if got, want := format.FormatRange(start, end), "2026"; got != want {
		t.Fatalf("FormatRange() = %q, want %q", got, want)
	}
	wantParts := []RangePart{{Type: PartYear, Value: "2026", Source: intl.Shared}}
	if got := format.FormatRangeToParts(start, end); !reflect.DeepEqual(got, wantParts) {
		t.Fatalf("FormatRangeToParts() = %#v, want %#v", got, wantParts)
	}
}

func TestDateTimeFormatRangeDateRecordUsesPresenceAndSemanticValues(t *testing.T) {
	t.Parallel()

	t.Run("month record stops before day", func(t *testing.T) {
		t.Parallel()

		format, err := New("en-US", Options{
			Month:    ShortMonthStyle,
			TimeZone: "UTC",
		})
		if err != nil {
			t.Fatal(err)
		}
		start := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
		end := time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC)

		if got, want := format.FormatRange(start, end), "May"; got != want {
			t.Fatalf("FormatRange() = %q, want %q", got, want)
		}
		assertRangePartsShared(t, format.FormatRangeToParts(start, end))
	})

	t.Run("narrow month labels do not define equality", func(t *testing.T) {
		t.Parallel()

		format, err := New("en-US", Options{
			Month:    NarrowMonthStyle,
			TimeZone: "UTC",
		})
		if err != nil {
			t.Fatal(err)
		}
		start := time.Date(2026, time.March, 8, 0, 0, 0, 0, time.UTC)
		end := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)

		if got, single := format.FormatRange(start, end), format.Format(start); got == single {
			t.Fatalf("FormatRange() = single endpoint %q for distinct semantic months", got)
		}
		assertRangePartsHaveEndpoints(t, format.FormatRangeToParts(start, end))
	})

	t.Run("era difference remains relevant before year pattern", func(t *testing.T) {
		t.Parallel()

		format, err := New("en-US", Options{
			Era:      ShortFieldStyle,
			Year:     NumericFieldStyle,
			TimeZone: "UTC",
		})
		if err != nil {
			t.Fatal(err)
		}
		start := time.Date(0, time.January, 1, 0, 0, 0, 0, time.UTC)
		end := time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC)

		parts := format.FormatRangeToParts(start, end)
		assertRangePartsHaveEndpoints(t, parts)
		if got, want := joinRangePartValues(parts), format.FormatRange(start, end); got != want {
			t.Fatalf("joined parts = %q, want FormatRange() %q", got, want)
		}
	})

	t.Run("localized year controls equality", func(t *testing.T) {
		t.Parallel()

		format, err := New("en-US", Options{
			Year:     NumericFieldStyle,
			TimeZone: "America/Los_Angeles",
		})
		if err != nil {
			t.Fatal(err)
		}
		start := time.Date(2027, time.January, 1, 0, 30, 0, 0, time.UTC)
		end := time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)

		if got, want := format.FormatRange(start, end), "2026"; got != want {
			t.Fatalf("FormatRange() = %q, want localized year %q", got, want)
		}
		assertRangePartsShared(t, format.FormatRangeToParts(start, end))
	})

	t.Run("reversed equal endpoints remain shared", func(t *testing.T) {
		t.Parallel()

		format, err := New("en-US", Options{
			Year:     NumericFieldStyle,
			TimeZone: "UTC",
		})
		if err != nil {
			t.Fatal(err)
		}
		start := time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC)
		end := time.Date(2026, time.March, 8, 0, 0, 0, 0, time.UTC)

		if got, want := format.FormatRange(start, end), format.Format(start); got != want {
			t.Fatalf("FormatRange() = %q, want first endpoint %q", got, want)
		}
		assertRangePartsShared(t, format.FormatRangeToParts(start, end))
	})
}

func TestDateTimeFormatRangeCollapsesWhenSelectedHourRecordMakesLowerFieldsIrrelevant(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{
		Hour:     NumericFieldStyle,
		Hour12:   new(true),
		TimeZone: "UTC",
	})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, time.May, 8, 9, 5, 0, 0, time.UTC)
	end := time.Date(2026, time.May, 8, 9, 55, 30, 0, time.UTC)

	if got, want := format.FormatRange(start, end), format.Format(start); got != want {
		t.Fatalf("FormatRange() = %q, want first endpoint %q", got, want)
	}
	assertRangePartsShared(t, format.FormatRangeToParts(start, end))
}

func TestDateTimeFormatRangeTimeRecordUsesLocalizedSemanticValues(t *testing.T) {
	t.Parallel()

	t.Run("standard period reaches hour", func(t *testing.T) {
		t.Parallel()

		format, err := New("en-US", Options{
			Hour:     NumericFieldStyle,
			Hour12:   new(true),
			TimeZone: "UTC",
		})
		if err != nil {
			t.Fatal(err)
		}
		start := time.Date(2026, time.May, 8, 9, 0, 0, 0, time.UTC)
		end := time.Date(2026, time.May, 8, 10, 0, 0, 0, time.UTC)

		assertRangePartsHaveEndpoints(t, format.FormatRangeToParts(start, end))
	})

	t.Run("standard period difference remains relevant", func(t *testing.T) {
		t.Parallel()

		format, err := New("en-US", Options{
			Hour:     NumericFieldStyle,
			Hour12:   new(true),
			TimeZone: "UTC",
		})
		if err != nil {
			t.Fatal(err)
		}
		start := time.Date(2026, time.May, 8, 9, 0, 0, 0, time.UTC)
		end := time.Date(2026, time.May, 8, 15, 0, 0, 0, time.UTC)

		assertRangePartsHaveEndpoints(t, format.FormatRangeToParts(start, end))
	})

	t.Run("flexible period reaches hour", func(t *testing.T) {
		t.Parallel()

		format, err := New("en-US", Options{
			Hour:      NumericFieldStyle,
			DayPeriod: LongFieldStyle,
			Hour12:    new(true),
			TimeZone:  "UTC",
		})
		if err != nil {
			t.Fatal(err)
		}
		start := time.Date(2026, time.May, 8, 8, 0, 0, 0, time.UTC)
		end := time.Date(2026, time.May, 8, 9, 0, 0, 0, time.UTC)

		assertRangePartsHaveEndpoints(t, format.FormatRangeToParts(start, end))
	})

	t.Run("fractional equality uses resolved precision", func(t *testing.T) {
		t.Parallel()

		format, err := New("en-US", Options{
			Second:                 NumericFieldStyle,
			FractionalSecondDigits: 1,
			TimeZone:               "UTC",
		})
		if err != nil {
			t.Fatal(err)
		}
		start := time.Date(2026, time.May, 8, 9, 7, 6, 123_000_000, time.UTC)
		end := time.Date(2026, time.May, 8, 9, 7, 6, 199_000_000, time.UTC)

		if got, want := format.FormatRange(start, end), format.Format(start); got != want {
			t.Fatalf("FormatRange() = %q, want equal-at-precision endpoint %q", got, want)
		}
		assertRangePartsShared(t, format.FormatRangeToParts(start, end))

		different := time.Date(2026, time.May, 8, 9, 7, 6, 223_000_000, time.UTC)
		assertRangePartsHaveEndpoints(t, format.FormatRangeToParts(start, different))
	})

	t.Run("minute-only request follows selected record", func(t *testing.T) {
		t.Parallel()

		format, err := New("en-US", Options{
			Minute:   NumericFieldStyle,
			TimeZone: "UTC",
		})
		if err != nil {
			t.Fatal(err)
		}
		start := time.Date(2026, time.May, 8, 9, 7, 1, 0, time.UTC)
		end := time.Date(2026, time.May, 8, 9, 7, 59, 0, time.UTC)

		if got, want := format.FormatRange(start, end), format.Format(start); got != want {
			t.Fatalf("FormatRange() = %q, want selected-format endpoint %q", got, want)
		}
		assertRangePartsShared(t, format.FormatRangeToParts(start, end))
	})

	t.Run("DST fold compares localized fields", func(t *testing.T) {
		t.Parallel()

		format, err := New("en-US", Options{
			Hour:     NumericFieldStyle,
			Minute:   TwoDigitFieldStyle,
			Hour12:   new(true),
			TimeZone: "America/New_York",
		})
		if err != nil {
			t.Fatal(err)
		}
		start := time.Date(2026, time.November, 1, 5, 30, 0, 0, time.UTC)
		end := time.Date(2026, time.November, 1, 6, 30, 0, 0, time.UTC)

		if got, want := format.FormatRange(start, end), format.Format(start); got != want {
			t.Fatalf("FormatRange() = %q, want repeated local time %q", got, want)
		}
		assertRangePartsShared(t, format.FormatRangeToParts(start, end))
	})

	t.Run("repeated hour keeps the first offset", func(t *testing.T) {
		t.Parallel()

		format, err := New("en-US", Options{
			TimeZone:     "America/New_York",
			TimeZoneName: ShortOffsetTimeZoneName,
			HourCycle:    H23HourCycle,
			Hour:         TwoDigitFieldStyle,
			Minute:       TwoDigitFieldStyle,
		})
		if err != nil {
			t.Fatal(err)
		}
		early := time.Date(2026, time.November, 1, 5, 30, 0, 0, time.UTC)
		late := early.Add(time.Hour)
		for _, tc := range []struct {
			start, end time.Time
			want       string
		}{
			{early, late, "01:30 GMT-4"},
			{late, early, "01:30 GMT-5"},
		} {
			if got := format.FormatRange(tc.start, tc.end); got != tc.want {
				t.Errorf("FormatRange(%v, %v) = %q, want %q", tc.start, tc.end, got, tc.want)
			}
			if got := format.AppendFormatRange([]byte("at "), tc.start, tc.end); string(got) != "at "+tc.want {
				t.Errorf("AppendFormatRange() = %q, want %q", got, "at "+tc.want)
			}
			parts := format.FormatRangeToParts(tc.start, tc.end)
			assertRangePartsShared(t, parts)
			if got := joinRangePartValues(parts); got != tc.want {
				t.Errorf("joined range parts = %q, want %q", got, tc.want)
			}
		}
	})

	t.Run("date-time short record stops before second", func(t *testing.T) {
		t.Parallel()

		format, err := New("en-US", Options{
			DateStyle: MediumStyle,
			TimeStyle: ShortStyle,
			Hour12:    new(true),
			TimeZone:  "UTC",
		})
		if err != nil {
			t.Fatal(err)
		}
		start := time.Date(2026, time.May, 8, 9, 7, 1, 0, time.UTC)
		end := time.Date(2026, time.May, 8, 9, 7, 59, 0, time.UTC)

		if got, want := format.FormatRange(start, end), format.Format(start); got != want {
			t.Fatalf("FormatRange() = %q, want first date-time endpoint %q", got, want)
		}
		assertRangePartsShared(t, format.FormatRangeToParts(start, end))
	})
}

// Node v26.15.0 (ICU 78.3) drops both periods from af Bhm minute ranges.
// Recheck on CLDR updates. A morning and an afternoon booking must stay distinct.
func TestMinuteRangeRetainsFlexiblePeriod(t *testing.T) {
	t.Parallel()

	clock := Options{HourCycle: H12HourCycle, Hour: NumericFieldStyle}
	withYear := Options{HourCycle: H23HourCycle, Year: NumericFieldStyle}
	for _, matcher := range []FormatMatcher{BasicFormatMatcher, BestFitFormatMatcher} {
		for _, tc := range []struct {
			opts   Options
			hour   int
			period string
		}{
			{clock, 3, "die nag"},
			{clock, 15, "die middag"},
			{withYear, 15, "die middag"},
		} {
			opts := tc.opts
			opts.TimeZone, opts.FormatMatcher = "UTC", matcher
			opts.Minute, opts.DayPeriod = TwoDigitFieldStyle, LongFieldStyle
			f, err := New("af", opts)
			if err != nil {
				t.Fatal(err)
			}
			a := time.Date(2026, 3, 8, tc.hour, 5, 0, 0, time.UTC)
			b := a.Add(time.Minute)
			assertRangePartsShared(t, f.FormatRangeToParts(a, a.Add(time.Second)))
			for _, pair := range [][2]time.Time{{a, b}, {b, a}} {
				start, end := pair[0], pair[1]
				parts := f.FormatRangeToParts(start, end)
				text := f.FormatRange(start, end)
				if joinRangePartValues(parts) != text || string(f.AppendFormatRange([]byte("at "), start, end)) != "at "+text {
					t.Errorf("inconsistent range %q and parts %v", text, parts)
				}
				fields := slices.DeleteFunc(parts, func(p RangePart) bool { return p.Type != PartMinute && p.Type != PartDayPeriod })
				want := []RangePart{
					{Type: PartMinute, Value: start.Format("04"), Source: intl.StartRange},
					{Type: PartDayPeriod, Value: tc.period, Source: intl.StartRange},
					{Type: PartMinute, Value: end.Format("04"), Source: intl.EndRange},
					{Type: PartDayPeriod, Value: tc.period, Source: intl.EndRange},
				}
				if !slices.Equal(fields, want) {
					t.Errorf("%s %s: fields of %q = %v, want %v", matcher, opts.HourCycle, text, fields, want)
				}
			}
		}
	}
}

func TestDateTimeFormatRangeSelectsFlexiblePeriodBySemanticIdentity(t *testing.T) {
	t.Parallel()

	format, err := New("fr", Options{
		Hour:      NumericFieldStyle,
		DayPeriod: LongFieldStyle,
		Hour12:    new(true),
		TimeZone:  "UTC",
	})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, time.May, 8, 2, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.May, 8, 8, 0, 0, 0, time.UTC)

	parts := format.FormatRangeToParts(start, end)
	if got, want := joinRangePartValues(parts), "2 du matin\u2009–\u20098 du matin"; got != want {
		t.Fatalf("joined parts = %q, want flexible-period interval %q", got, want)
	}
	var periodSources []intl.RangeSource
	for _, part := range parts {
		if part.Type == PartDayPeriod {
			periodSources = append(periodSources, part.Source)
		}
	}
	wantSources := []intl.RangeSource{intl.StartRange, intl.EndRange}
	if !reflect.DeepEqual(periodSources, wantSources) {
		t.Fatalf("day-period sources = %#v, want semantic period endpoints %#v; parts=%#v", periodSources, wantSources, parts)
	}
	if got, want := joinRangePartValues(parts), format.FormatRange(start, end); got != want {
		t.Fatalf("joined parts = %q, want FormatRange() %q", got, want)
	}
}

func TestDateTimeFormatRangeSelectsStandardPeriodBeforeHour(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{
		Hour:     NumericFieldStyle,
		Hour12:   new(true),
		TimeZone: "UTC",
	})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, time.May, 8, 9, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.May, 8, 15, 0, 0, 0, time.UTC)

	if got, want := format.FormatRange(start, end), "9 AM\u2009–\u20093 PM"; got != want {
		t.Fatalf("FormatRange() = %q, want standard-period interval %q", got, want)
	}
	parts := format.FormatRangeToParts(start, end)
	var periodSources []intl.RangeSource
	for _, part := range parts {
		if part.Type == PartDayPeriod {
			periodSources = append(periodSources, part.Source)
		}
	}
	wantSources := []intl.RangeSource{intl.StartRange, intl.EndRange}
	if !reflect.DeepEqual(periodSources, wantSources) {
		t.Fatalf("day-period sources = %#v, want %#v; parts=%#v", periodSources, wantSources, parts)
	}
}

func TestDateTimeFormatRangeDayOnly(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{Day: NumericFieldStyle, TimeZone: "UTC"})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	beforeEra := time.Date(0, time.May, 8, 0, 0, 0, 0, time.UTC)
	day := []PartType{PartDay}
	withEra := []PartType{PartMonth, PartLiteral, PartDay, PartLiteral, PartYear, PartLiteral, PartEra}
	monthDay, monthDayYear := withEra[:3], withEra[:5]
	separator := RangePart{Type: PartLiteral, Value: "\u2009–\u2009", Source: intl.Shared}
	for _, tc := range []struct {
		start  time.Time
		end    time.Time
		want   string
		fields []PartType
	}{
		{start, start.AddDate(0, 0, 1), "8\u2009–\u20099", day},
		{start, start.AddDate(0, 1, 0), "5/8\u2009–\u20096/8", monthDay},
		{start, start.AddDate(1, 0, 0), "5/8/2026\u2009–\u20095/8/2027", monthDayYear},
		{start, start.AddDate(-1, 0, 0), "5/8/2026\u2009–\u20095/8/2025", monthDayYear},
		{beforeEra, beforeEra.AddDate(1, 0, 0), "5/8/1 BC\u2009–\u20095/8/1 AD", withEra},
	} {
		if got := format.FormatRange(tc.start, tc.end); got != tc.want {
			t.Errorf("FormatRange ending %v = %q, want %q", tc.end, got, tc.want)
		}
		parts := format.FormatRangeToParts(tc.start, tc.end)
		if got := joinRangePartValues(parts); got != tc.want {
			t.Errorf("joined parts ending %v = %q, want %q", tc.end, got, tc.want)
		}
		n := len(tc.fields)
		if len(parts) != 2*n+1 || parts[n] != separator {
			t.Errorf("FormatRangeToParts ending %v = %#v, want %q with a shared separator", tc.end, parts, tc.want)
			continue
		}
		for i, field := range tc.fields {
			first, last := parts[i], parts[n+1+i]
			if first.Type != field || first.Source != intl.StartRange || last.Type != field || last.Source != intl.EndRange {
				t.Errorf("want %s at both endpoints, got %#v and %#v", field, first, last)
			}
		}
	}
}

func TestDateTimeFormatRangeFallbackAddsOmittedDifferingDateFields(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		options Options
		want    string
	}{
		{
			name: "time only adds short date",
			options: Options{
				Hour:     NumericFieldStyle,
				Hour12:   new(true),
				TimeZone: "UTC",
			},
			want: "5/8/2026, 9 AM\u2009–\u20095/10/2026, 9 AM",
		},
		{
			name: "date time adds missing day",
			options: Options{
				Month:    ShortMonthStyle,
				Hour:     NumericFieldStyle,
				Hour12:   new(true),
				TimeZone: "UTC",
			},
			want: "May 8, 9 AM\u2009–\u2009May 10, 9 AM",
		},
	}
	start := time.Date(2026, time.May, 8, 9, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.May, 10, 9, 0, 0, 0, time.UTC)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := New("en-US", tc.options)
			if err != nil {
				t.Fatal(err)
			}
			parts := format.FormatRangeToParts(start, end)
			if got := joinRangePartValues(parts); got != tc.want {
				t.Fatalf("joined FormatRangeToParts() = %q, want %q; parts=%#v", got, tc.want, parts)
			}
			assertRangePartsHaveEndpoints(t, parts)
			if got := format.FormatRange(start, end); got != tc.want {
				t.Fatalf("FormatRange() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDateTimeFormatRangeFallbackAccumulatesLessSignificantDateFields(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{
		Month:    ShortMonthStyle,
		Hour:     NumericFieldStyle,
		Hour12:   new(true),
		TimeZone: "UTC",
	})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, time.May, 8, 9, 0, 0, 0, time.UTC)
	end := time.Date(2027, time.May, 10, 9, 0, 0, 0, time.UTC)
	const want = "May 8, 2026, 9 AM\u2009–\u2009May 10, 2027, 9 AM"

	parts := format.FormatRangeToParts(start, end)
	if got := joinRangePartValues(parts); got != want {
		t.Fatalf("joined FormatRangeToParts() = %q, want %q; parts=%#v", got, want, parts)
	}
	assertRangePartsHaveEndpoints(t, parts)
	if got := format.FormatRange(start, end); got != want {
		t.Fatalf("FormatRange() = %q, want %q", got, want)
	}
}

func assertRangePartsShared(t *testing.T, parts []RangePart) {
	t.Helper()
	for _, part := range parts {
		if part.Source != intl.Shared {
			t.Fatalf("range part = %#v, want source %q in %#v", part, intl.Shared, parts)
		}
	}
}

func assertRangePartsHaveEndpoints(t *testing.T, parts []RangePart) {
	t.Helper()
	var sources strings.Builder
	for _, part := range parts {
		sources.WriteString(string(part.Source))
	}
	if !strings.Contains(sources.String(), string(intl.StartRange)) || !strings.Contains(sources.String(), string(intl.EndRange)) {
		t.Fatalf("range parts lack both endpoint sources: %#v", parts)
	}
}

func assertRangeField(t *testing.T, parts []RangePart, field PartType, first, last string) {
	t.Helper()
	want := []RangePart{
		{Type: field, Value: first, Source: intl.StartRange},
		{Type: field, Value: last, Source: intl.EndRange},
	}
	var got []RangePart
	for _, p := range parts {
		if p.Type == field {
			got = append(got, p)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("range %s = %v, want %v", field, got, want)
	}
}

func TestRangeMillisecondBoundaries(t *testing.T) {
	t.Parallel()
	f, err := New("en-US", Options{TimeZone: "UTC", Second: NumericFieldStyle, FractionalSecondDigits: 3})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		a, b        int64
		first, last string
	}{{9, 10, "009", "010"}, {100, 99, "100", "099"}, {999, 1000, "999", "000"}} {
		a, b := time.UnixMilli(tc.a), time.UnixMilli(tc.b)
		parts := f.FormatRangeToParts(a, b)
		assertRangeField(t, parts, PartFractionalSecond, tc.first, tc.last)
		if got := f.FormatRange(a, b); joinRangePartValues(parts) != got || string(f.AppendFormatRange([]byte(">"), a, b)) != ">"+got {
			t.Errorf("range = %q, parts %v", got, parts)
		}
	}
}

func TestRangeHundredths(t *testing.T) {
	t.Parallel()
	f, err := New("en-US", Options{TimeZone: "UTC", HourCycle: "h23", Hour: "2-digit", Minute: "2-digit", Second: "2-digit", FractionalSecondDigits: 2})
	if err != nil {
		t.Fatal(err)
	}
	a, b := time.UnixMilli(120), time.UnixMilli(129)
	parts := f.FormatRangeToParts(a, b)
	assertRangePartsShared(t, parts)
	if got := f.FormatRange(a, b); got != "00:00:00.12" || joinRangePartValues(parts) != got {
		t.Errorf("same hundredth = %q, parts %v", got, parts)
	}
	for _, tc := range []struct {
		a, b        int64
		first, last string
	}{{129, 130, "12", "13"}, {130, 129, "13", "12"}, {-1, 0, "99", "00"}} {
		a, b := time.UnixMilli(tc.a), time.UnixMilli(tc.b)
		parts := f.FormatRangeToParts(a, b)
		assertRangeField(t, parts, PartFractionalSecond, tc.first, tc.last)
		if tc.a == -1 {
			assertRangeField(t, parts, PartYear, "1969", "1970")
		}
		if got := f.FormatRange(a, b); joinRangePartValues(parts) != got || string(f.AppendFormatRange([]byte(">"), a, b)) != ">"+got {
			t.Errorf("range = %q, parts %v", got, parts)
		}
	}
}

// The transition instants use IANA 2025b. Both offsets must remain attached
// to their own endpoints when the displayed clocks differ.
func TestDateTimeFormatTransitionWitnesses(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ zone, instant, before, after string }{
		{"America/New_York", "2024-03-10T07:00:00Z", "01:59 GMT-5", "03:00 GMT-4"},
		{"Australia/Lord_Howe", "2024-04-06T15:00:00Z", "01:59 GMT+11", "01:30 GMT+10:30"},
		{"Pacific/Chatham", "2024-09-28T14:00:00Z", "02:44 GMT+12:45", "03:45 GMT+13:45"},
		{"Africa/Casablanca", "2024-03-10T02:00:00Z", "02:59 GMT+1", "02:00 GMT+0"},
	} {
		t.Run(tc.zone, func(t *testing.T) {
			f, err := New("en-US", Options{
				TimeZone: tc.zone, Hour: TwoDigitFieldStyle, Minute: TwoDigitFieldStyle, HourCycle: H23HourCycle, TimeZoneName: ShortOffsetTimeZoneName,
			})
			if err != nil {
				t.Fatal(err)
			}
			at, err := time.Parse(time.RFC3339, tc.instant)
			if err != nil {
				t.Fatal(err)
			}
			for _, sample := range []struct {
				at   time.Time
				want string
			}{{at.Add(-time.Millisecond), tc.before}, {at, tc.after}} {
				if got := f.Format(sample.at); got != sample.want {
					t.Fatalf("Format(%s) = %q, want %q", sample.at, got, sample.want)
				}
			}
			assertTransitionRange(t, f, at, tc.before, tc.after)
		})
	}
}

func assertTransitionRange(t *testing.T, f *DateTimeFormat, at time.Time, first, last string) {
	t.Helper()
	a, b := at.Add(-time.Millisecond), at
	for range 2 {
		parts := f.FormatRangeToParts(a, b)
		startOffset := first[strings.LastIndexByte(first, ' ')+1:]
		endOffset := last[strings.LastIndexByte(last, ' ')+1:]
		assertRangeField(t, parts, PartTimeZoneName, startOffset, endOffset)
		want := first + "\u2009–\u2009" + last
		if got := f.FormatRange(a, b); got != want || joinRangePartValues(parts) != want || string(f.AppendFormatRange([]byte(">"), a, b)) != ">"+want {
			t.Errorf("range = %q, parts %v, want %q", got, parts, want)
		}
		a, b, first, last = b, a, last, first
	}
}

func TestHistoricalRangeTransitions(t *testing.T) {
	// Host data can omit early transitions. Pin both sides of each change.
	if !testprocess.RunInFreshProcess(t, "GO_INTL_TEST_RANGE_ZONEINFO") {
		return
	}
	dir := t.TempDir()
	t.Setenv("ZONEINFO", dir)
	clock := func(zone string, at time.Time, before, after int32) *DateTimeFormat {
		t.Helper()
		writeZoneTransition(t, dir, zone, at, before, after)
		f, err := New("en-US", Options{
			TimeZone: zone, TimeZoneName: LongOffsetTimeZoneName, HourCycle: H23HourCycle,
			Hour: "2-digit", Minute: "2-digit", Second: "2-digit", FractionalSecondDigits: 3,
		})
		if err != nil {
			t.Fatal(err)
		}
		return f
	}

	at := time.Date(1911, time.March, 10, 23, 50, 39, 0, time.UTC)
	f := clock("Europe/Paris", at, 9*60+21, 0)
	const after = "23:50:39.000 GMT+00:00"
	assertTransitionRange(t, f, at, "23:59:59.999 GMT+00:09:21", after)

	// Before the epoch, truncation toward zero moves both samples forward.
	before := at.Add(-time.Nanosecond)
	parts := f.FormatRangeToParts(before, at)
	if got := f.FormatRange(before, at); got != after || joinRangePartValues(parts) != after {
		t.Fatalf("range = %q, parts %v, want %q", got, parts, after)
	}
	assertRangePartsShared(t, parts)
	assertRangeField(t, f.FormatRangeToParts(at.Add(time.Nanosecond), at), PartFractionalSecond, "001", "000")

	at = time.Date(2011, time.December, 30, 10, 0, 0, 0, time.UTC)
	f = clock("Pacific/Apia", at, -10*3600, 14*3600)
	assertTransitionRange(t, f, at, "12/29/2011, 23:59:59.999 GMT-10:00", "12/31/2011, 00:00:00.000 GMT+14:00")
	assertRangeField(t, f.FormatRangeToParts(at.Add(-time.Millisecond), at), PartDay, "29", "31")
	assertRangeField(t, f.FormatRangeToParts(at, at.Add(-time.Millisecond)), PartDay, "31", "29")
}

func TestHistoricalDateTransitions(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ zone, instant, before, after string }{
		{"Pacific/Apia", "2011-12-30T10:00:00Z", "12/29/2011, 23:59:59 GMT-10:00", "12/31/2011, 00:00:00 GMT+14:00"},
		{"Africa/Monrovia", "1972-01-07T00:44:30Z", "01/06/1972, 23:59:59 GMT-00:44:30", "01/07/1972, 00:44:30 GMT+00:00"},
	} {
		f, err := New("en-US", Options{TimeZone: tc.zone, TimeZoneName: LongOffsetTimeZoneName,
			Year: "numeric", Month: "2-digit", Day: "2-digit", HourCycle: "h23", Hour: "2-digit", Minute: "2-digit", Second: "2-digit"})
		if err != nil {
			t.Fatal(err)
		}
		at, err := time.Parse(time.RFC3339, tc.instant)
		if err != nil {
			t.Fatal(err)
		}
		before := at.Add(-time.Millisecond)
		if a, b := f.Format(before), f.Format(at); a != tc.before || b != tc.after {
			t.Errorf("%s transition: %q to %q, want %q to %q", tc.zone, a, b, tc.before, tc.after)
		}
	}
}

func TestWeekdayOnlyRange(t *testing.T) {
	t.Parallel()
	format, err := New("en-US", Options{Weekday: LongFieldStyle, TimeZone: "America/New_York"})
	if err != nil {
		t.Fatal(err)
	}
	friday := time.Date(2026, time.May, 8, 23, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		end  time.Time
		want string
	}{
		{friday.Add(2 * time.Hour), "Friday"},
		{friday.AddDate(0, 0, 1), "Friday – Saturday"},
		{friday.AddDate(0, 0, -1), "Friday – Thursday"},
		{friday.AddDate(0, 0, 7), "Friday – Friday"},
		{friday.AddDate(0, 1, 0), "Friday – Monday"},
		{friday.AddDate(1, 0, 0), "Friday – Saturday"},
	} {
		parts := format.FormatRangeToParts(friday, tc.end)
		got := format.FormatRange(friday, tc.end)
		if got != tc.want || string(format.AppendFormatRange(nil, friday, tc.end)) != tc.want || joinRangePartValues(parts) != tc.want {
			t.Errorf("range to %v = %q, parts %#v, want %q", tc.end, got, parts, tc.want)
		}
		if tc.want == "Friday" {
			assertRangePartsShared(t, parts)
		} else if len(parts) != 3 || parts[0].Type != PartWeekday || parts[2].Type != PartWeekday ||
			parts[0].Source != intl.StartRange || parts[1].Source != intl.Shared || parts[2].Source != intl.EndRange {
			t.Errorf("unexpected weekday range parts %#v", parts)
		}
	}
}

func TestWeekdayRangeWithZone(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 5, 8, 3, 5, 6, 0, time.UTC)
	for _, matcher := range []FormatMatcher{BasicFormatMatcher, BestFitFormatMatcher} {
		f, err := New("en-US", Options{Weekday: LongFieldStyle, TimeZone: "UTC", TimeZoneName: ShortTimeZoneName, FormatMatcher: matcher})
		if err != nil {
			t.Fatal(err)
		}
		assertRangePartsShared(t, f.FormatRangeToParts(start, start.Add(time.Hour)))
		for _, end := range []time.Time{start.AddDate(0, 0, 7), start.AddDate(-1, 0, 0)} {
			want := f.Format(start) + " – " + f.Format(end)
			parts := f.FormatRangeToParts(start, end)
			assertRangePartsHaveEndpoints(t, parts)
			if got := f.FormatRange(start, end); got != want || joinRangePartValues(parts) != want ||
				string(f.AppendFormatRange(nil, start, end)) != want {
				t.Errorf("%s range = %q, parts %v, want %q", matcher, got, parts, want)
			}
		}
	}
}

func TestRangePrecisionWithoutIntervalPattern(t *testing.T) {
	t.Parallel()
	start := time.Date(2024, 3, 4, 0, 0, 0, 0, time.UTC)
	for _, matcher := range []FormatMatcher{BasicFormatMatcher, BestFitFormatMatcher} {
		f, err := New("pl", Options{
			FormatMatcher: matcher, TimeZone: "UTC", Era: ShortFieldStyle,
			Year: NumericFieldStyle, Month: LongMonthStyle,
		})
		if err != nil {
			t.Fatal(err)
		}
		next := start.AddDate(0, 0, 1)
		if got, want := f.FormatRange(start, next), f.Format(start); got != want {
			t.Errorf("%s: range = %q, want %q", matcher, got, want)
		}
		assertRangePartsShared(t, f.FormatRangeToParts(start, next))
		assertRangePartsHaveEndpoints(t, f.FormatRangeToParts(start, start.AddDate(0, 1, 0)))
	}
}

func TestRangeDatePrecisionWithZoneName(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, time.March, 8, 3, 5, 0, 0, time.UTC)
	for _, tc := range []struct {
		options Options
		within  time.Time
		beyond  time.Time
	}{
		{Options{Year: NumericFieldStyle}, start.AddDate(0, 0, 1), start.AddDate(1, 0, 0)},
		{Options{Year: NumericFieldStyle}, start.AddDate(0, 2, 0), start.AddDate(1, 0, 0)},
		{Options{Month: LongMonthStyle}, start.AddDate(0, 0, 1), start.AddDate(0, 1, 0)},
	} {
		opts := tc.options
		opts.TimeZone = "UTC"
		opts.TimeZoneName = ShortOffsetTimeZoneName
		f, err := New("en-US", opts)
		if err != nil {
			t.Fatal(err)
		}
		for _, pair := range [][2]time.Time{{start, tc.within}, {tc.within, start}} {
			a, b := pair[0], pair[1]
			parts := f.FormatRangeToParts(a, b)
			if got, want := f.FormatRange(a, b), f.Format(a); got != want || joinRangePartValues(parts) != want {
				t.Fatalf("range = %q, parts %v, want %q", got, parts, want)
			}
			assertRangePartsShared(t, parts)
		}
		if got, want := f.FormatRange(start, tc.beyond), f.Format(start)+" – "+f.Format(tc.beyond); got != want {
			t.Errorf("range = %q, want %q", got, want)
		}
	}
}

func TestRangeSharesOnlyMatchingZoneNames(t *testing.T) {
	t.Parallel()
	start := time.Date(2024, 3, 10, 6, 30, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	for _, tag := range []string{"fr", "de", "en-US"} {
		t.Run(tag, func(t *testing.T) {
			t.Parallel()
			f, err := New(tag, Options{
				TimeZone: "America/New_York", TimeZoneName: ShortGenericTimeZoneName,
				Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle,
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, pair := range [][2]time.Time{{start, end}, {end, start}} {
				a, b := pair[0], pair[1]
				parts := f.FormatRangeToParts(a, b)
				text := f.FormatRange(a, b)
				if text != joinRangePartValues(parts) || text != string(f.AppendFormatRange(nil, a, b)) {
					t.Fatalf("inconsistent %q and %#v", text, parts)
				}
				var zones []intl.RangeSource
				for _, part := range parts {
					if part.Type == PartTimeZoneName {
						zones = append(zones, part.Source)
					}
				}
				want := []intl.RangeSource{intl.StartRange, intl.EndRange}
				if tag == "en-US" {
					want = []intl.RangeSource{intl.Shared}
				} else if !strings.Contains(text, f.Format(a)) || !strings.Contains(text, f.Format(b)) {
					t.Errorf("missing offset in %q, want %q and %q", text, f.Format(a), f.Format(b))
				}
				if !reflect.DeepEqual(zones, want) {
					t.Errorf("zone sources = %v, want %v for %q", zones, want, text)
				}
			}
		})
	}
}
