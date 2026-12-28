package datetimeformat

import (
	"slices"
	"testing"
	"time"

	intl "github.com/agentable/go-intl"
)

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
