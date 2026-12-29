package datetimeformat

import (
	"testing"
	"time"

	cldrdate "github.com/agentable/go-intl/internal/cldr/date"
)

// Measure first use of the pattern cache independently of CLDR decoding.
func BenchmarkDateTimeFormat_ColdPatterns(b *testing.B) {
	loc, ok := cldrdate.ResolveLocale("en-US")
	if !ok {
		b.Fatal("missing en-US calendar")
	}
	formats := &cldrdate.GregorianView(loc).Patterns
	b.Run("date", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = buildPatternData(formats)
		}
	})
	b.Run("all-precisions", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			data := buildPatternData(formats)
			for digits := 1; digits <= 3; digits++ {
				_ = data.timePatternCandidates(digits)
			}
		}
	})
}

func BenchmarkDateTimeFormat_DateStyleShort_PerCall(b *testing.B) {
	date := benchmarkDate()

	b.ReportAllocs()
	for b.Loop() {
		format, err := New("en-US", benchmarkDateOptions())
		if err != nil {
			b.Fatal(err)
		}
		_ = format.Format(date)
	}
}

func BenchmarkDateTimeFormat_DateStyleShort_Cached(b *testing.B) {
	format := benchmarkDateTimeFormat(b)
	date := benchmarkDate()

	b.ReportAllocs()
	for b.Loop() {
		_ = format.Format(date)
	}
}

func BenchmarkDateTimeFormat_DateTimeRange_Cached(b *testing.B) {
	format := benchmarkDateTimeFormat(b)
	start := benchmarkDate()
	end := start.AddDate(0, 0, 2)

	b.ReportAllocs()
	for b.Loop() {
		_ = format.FormatRange(start, end)
	}
}

func BenchmarkDateTimeFormat_FormatToParts_Cached(b *testing.B) {
	format := benchmarkDateTimeFormat(b)
	date := benchmarkDate()

	b.ReportAllocs()
	for b.Loop() {
		_ = format.FormatToParts(date)
	}
}

func BenchmarkDateTimeFormat_New(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		format, err := New("en-US", benchmarkDateOptions())
		if err != nil {
			b.Fatal(err)
		}
		_ = format
	}
}

func BenchmarkDateTimeFormat_Options(b *testing.B) {
	hour := Options{Hour: NumericFieldStyle, TimeZone: "UTC"}
	for _, tc := range []struct {
		name string
		tag  string
		opts Options
	}{
		{"day-only", "en-US", Options{Day: NumericFieldStyle, TimeZone: "UTC"}},
		{"styles", "en-US", Options{DateStyle: ShortStyle, TimeStyle: LongStyle, TimeZone: "America/New_York"}},
		{"hour", "en", hour},
		{"hour-extensions", "en-u-ca-gregory-hc-h23-nu-arab", hour},
	} {
		b.Run(tc.name, func(b *testing.B) {
			format, err := New(tc.tag, tc.opts)
			if err != nil {
				b.Fatal(err)
			}
			b.Run("New", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if _, err := New(tc.tag, tc.opts); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("FormatRange", func(b *testing.B) {
				start := benchmarkDate()
				end := start.AddDate(0, 1, 0)
				_ = format.FormatRange(start, end)
				b.ReportAllocs()
				for b.Loop() {
					_ = format.FormatRange(start, end)
				}
			})
		})
	}
}

func benchmarkDateTimeFormat(b *testing.B) *DateTimeFormat {
	b.Helper()

	format, err := New("en-US", benchmarkDateOptions())
	if err != nil {
		b.Fatal(err)
	}
	return format
}

func benchmarkDateOptions() Options {
	return Options{Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle}
}

func benchmarkDate() time.Time {
	return time.Date(2026, time.May, 8, 12, 0, 0, 0, time.UTC)
}
