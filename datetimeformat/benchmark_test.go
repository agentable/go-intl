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

func BenchmarkDateTimeFormat_DateStyleShort(b *testing.B) {
	benchmarkDateRendering(b, Options{DateStyle: ShortStyle, TimeZone: "UTC"}, "5/8/26")
}

func BenchmarkDateTimeFormat_ShortMonthFields(b *testing.B) {
	benchmarkDateRendering(b, benchmarkDateOptions(), "May 8, 2026")
}

func benchmarkDateRendering(b *testing.B, opts Options, want string) {
	b.Helper()
	date := benchmarkDate()
	format, err := New("en-US", opts)
	if err != nil {
		b.Fatal(err)
	}
	if got := format.Format(date); got != want {
		b.Fatalf("Format() = %q, want %q", got, want)
	}
	b.Run("PerCall", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			f, err := New("en-US", opts)
			if err != nil {
				b.Fatal(err)
			}
			_ = f.Format(date)
		}
	})
	b.Run("Cached", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = format.Format(date)
		}
	})
}

func BenchmarkDateTimeFormat_FractionalRange(b *testing.B) {
	f, err := New("en-US", Options{TimeZone: "UTC", Second: NumericFieldStyle, FractionalSecondDigits: 3})
	if err != nil {
		b.Fatal(err)
	}
	start, end := time.UnixMilli(1), time.UnixMilli(2)
	var buf [128]byte
	_ = f.AppendFormatRange(buf[:0], start, end)
	b.ReportAllocs()
	for b.Loop() {
		_ = f.AppendFormatRange(buf[:0], start, end)
	}
}

func BenchmarkDateTimeFormat_DateTimeRange_Cached(b *testing.B) {
	format := benchmarkDateTimeFormat(b)
	start := benchmarkDate()
	end := start.AddDate(0, 0, 2)
	_ = format.FormatRange(start, end)

	b.ReportAllocs()
	for b.Loop() {
		_ = format.FormatRange(start, end)
	}
}

// Warm shared locale data, then measure the first range on each new formatter.
func BenchmarkDateTimeFormat_NewAndRange(b *testing.B) {
	start := benchmarkDate()
	for _, tc := range []struct {
		name      string
		timeStyle Style
		end       time.Time
	}{
		{"equal", ShortStyle, start},
		{"same-minute", ShortStyle, start.Add(time.Second)},
		{"same-day", ShortStyle, start.Add(time.Hour)},
		{"cross-day", ShortStyle, start.AddDate(0, 0, 2)},
		{"date-only", "", start.AddDate(0, 0, 2)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			opts := Options{DateStyle: MediumStyle, TimeStyle: tc.timeStyle, TimeZone: "UTC"}
			warm, err := New("en-US", opts)
			if err != nil {
				b.Fatal(err)
			}
			want := warm.FormatRange(start, tc.end)
			var got string
			b.ReportAllocs()
			for b.Loop() {
				f, err := New("en-US", opts)
				if err != nil {
					b.Fatal(err)
				}
				got = f.FormatRange(start, tc.end)
			}
			if got != want {
				b.Fatalf("first range = %q, want %q", got, want)
			}
		})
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
		{"date-clock", "en", Options{TimeZone: "UTC", HourCycle: H12HourCycle, Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, Year: NumericFieldStyle, Month: NumericMonthStyle, Day: NumericFieldStyle}},
		{"date-fraction-zone", "en-US", withFractionalClockAndZone(Options{Year: NumericFieldStyle, Month: NumericMonthStyle, Day: NumericFieldStyle, HourCycle: H23HourCycle})},
		{"weekday-fraction-zone", "en-US", withFractionalClockAndZone(Options{Weekday: LongFieldStyle, HourCycle: H12HourCycle})},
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
	return Options{TimeZone: "UTC", Year: NumericFieldStyle, Month: ShortMonthStyle, Day: NumericFieldStyle}
}

func benchmarkDate() time.Time {
	return time.Date(2026, time.May, 8, 12, 0, 0, 0, time.UTC)
}

func BenchmarkDateTimeFormat_RangeParts(b *testing.B) {
	f, err := New("en-US", Options{DateStyle: MediumStyle, TimeStyle: ShortStyle, TimeZone: "UTC"})
	if err != nil {
		b.Fatal(err)
	}
	start := benchmarkDate()
	end := start.AddDate(0, 0, 2)
	_ = f.FormatRangeToParts(start, end)
	b.ReportAllocs()
	for b.Loop() {
		_ = f.FormatRangeToParts(start, end)
	}
}
