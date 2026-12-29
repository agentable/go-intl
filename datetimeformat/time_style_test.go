package datetimeformat

import (
	"reflect"
	"slices"
	"testing"
	"time"

	intl "github.com/agentable/go-intl"
)

func TestStyleMatcherIndependence(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, time.May, 8, 1, 3, 4, 0, time.UTC)
	for _, tc := range []struct {
		tag  string
		opts Options
	}{
		{"zh", Options{TimeStyle: ShortStyle, HourCycle: H12HourCycle}},
		{"ko", Options{TimeStyle: MediumStyle, HourCycle: H23HourCycle}},
		{"de", Options{DateStyle: FullStyle, TimeStyle: LongStyle, HourCycle: H11HourCycle}},
		{"en", Options{TimeStyle: FullStyle, HourCycle: H24HourCycle}},
		{"af", Options{DateStyle: MediumStyle}},
	} {
		t.Run(tc.tag, func(t *testing.T) {
			opts := tc.opts
			opts.TimeZone = "UTC"
			want, err := New(tc.tag, opts)
			if err != nil {
				t.Fatal(err)
			}
			opts.FormatMatcher = BasicFormatMatcher
			got, err := New(tc.tag, opts)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.ResolvedOptions(), want.ResolvedOptions()) {
				t.Errorf("resolved = %+v, want %+v", got.ResolvedOptions(), want.ResolvedOptions())
			}
			text := want.Format(start)
			if got.Format(start) != text || string(got.AppendFormat(nil, start)) != text ||
				!slices.Equal(got.FormatToParts(start), want.FormatToParts(start)) {
				t.Errorf("basic = %q, default = %q", got.Format(start), text)
			}
			for _, end := range []time.Time{start.Add(time.Hour), start.AddDate(0, 0, 2)} {
				rangeText := want.FormatRange(start, end)
				if got.FormatRange(start, end) != rangeText || string(got.AppendFormatRange(nil, start, end)) != rangeText ||
					!slices.Equal(got.FormatRangeToParts(start, end), want.FormatRangeToParts(start, end)) {
					t.Errorf("basic range = %q, default = %q", got.FormatRange(start, end), rangeText)
				}
			}
		})
	}
}

func TestTimeStyleRangePrecision(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 5, 8, 11, 59, 58, 432000000, time.UTC)
	end := start.Add(time.Second)
	for _, style := range []Style{ShortStyle, LongStyle, FullStyle} {
		for _, date := range []Style{"", FullStyle} {
			t.Run(string(style)+"/"+string(date), func(t *testing.T) {
				t.Parallel()
				f, err := New("fa", Options{TimeZone: "UTC", NumberingSystem: "latn", TimeStyle: style, DateStyle: date})
				if err != nil {
					t.Fatal(err)
				}
				if r := f.ResolvedOptions(); r.TimeStyle != style || r.Second != "" {
					t.Errorf("resolved options = %+v", r)
				}
				if style == ShortStyle {
					assertRangePartsShared(t, f.FormatRangeToParts(start, end))
					return
				}
				assertRangePartsShared(t, f.FormatRangeToParts(start, start.Add(time.Millisecond)))
				for _, pair := range [][2]time.Time{{start, end}, {end, start}} {
					a, b := pair[0], pair[1]
					parts := f.FormatRangeToParts(a, b)
					var seconds []RangePart
					for _, p := range parts {
						if p.Type == PartSecond {
							seconds = append(seconds, p)
						}
					}
					want := []RangePart{
						{Type: PartSecond, Value: a.Format("05"), Source: intl.StartRange},
						{Type: PartSecond, Value: b.Format("05"), Source: intl.EndRange},
					}
					if !slices.Equal(seconds, want) {
						t.Errorf("seconds = %v, want %v", seconds, want)
					}
					if text := f.FormatRange(a, b); text != joinRangePartValues(parts) || string(f.AppendFormatRange([]byte("at "), a, b)) != "at "+text {
						t.Errorf("range methods disagree for %q, parts %v", text, parts)
					}
				}
			})
		}
	}
}
