package datetimeformat

import (
	"slices"
	"strconv"
	"testing"
	"time"

	intl "github.com/agentable/go-intl"
)

func TestDateRangeMonthAndHourIncludeBothDays(t *testing.T) {
	t.Parallel()

	march := time.Date(2026, time.March, 8, 3, 5, 0, 0, time.UTC)
	may := march.AddDate(0, 2, 3)
	for _, tc := range []struct {
		month      MonthStyle
		start, end time.Time
		want       string
	}{
		{NarrowMonthStyle, march, may, "M 8, 3 AM – M 11, 3 AM"},
		{NarrowMonthStyle, may, march, "M 11, 3 AM – M 8, 3 AM"},
		{NarrowMonthStyle, march, march.AddDate(0, 2, 0), "M 8, 3 AM – M 8, 3 AM"},
		{LongMonthStyle, march, may, "March 8 at 3 AM – May 11 at 3 AM"},
	} {
		f, err := New("en-US", Options{Month: tc.month, Hour: NumericFieldStyle, TimeZone: "UTC"})
		if err != nil {
			t.Fatal(err)
		}
		parts := f.FormatRangeToParts(tc.start, tc.end)
		if got := f.FormatRange(tc.start, tc.end); got != tc.want || joinRangePartValues(parts) != tc.want {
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
