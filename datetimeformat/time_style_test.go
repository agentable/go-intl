package datetimeformat

import (
	"slices"
	"testing"
	"time"

	intl "github.com/agentable/go-intl"
)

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
