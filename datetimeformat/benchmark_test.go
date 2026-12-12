package datetimeformat

import (
	"testing"
	"time"

	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/locale"
)

func BenchmarkDateTimeFormat_DateStyleShort_PerCall(b *testing.B) {
	loc := intltest.Locale(b, "en-US")
	date := benchmarkDate()

	b.ReportAllocs()
	for b.Loop() {
		format, err := New(locale.List{loc}, benchmarkDateOptions())
		if err != nil {
			b.Fatal(err)
		}
		_, _ = format.Format(date)
	}
}

func BenchmarkDateTimeFormat_DateStyleShort_Cached(b *testing.B) {
	format := benchmarkDateTimeFormat(b)
	date := benchmarkDate()

	b.ReportAllocs()
	for b.Loop() {
		_, _ = format.Format(date)
	}
}

func BenchmarkDateTimeFormat_DateTimeRange_Cached(b *testing.B) {
	format := benchmarkDateTimeFormat(b)
	start := benchmarkDate()
	end := start.AddDate(0, 0, 2)

	b.ReportAllocs()
	for b.Loop() {
		_, _ = format.FormatRange(start, end)
	}
}

func BenchmarkDateTimeFormat_FormatToParts_Cached(b *testing.B) {
	format := benchmarkDateTimeFormat(b)
	date := benchmarkDate()

	b.ReportAllocs()
	for b.Loop() {
		_, _ = format.FormatToParts(date)
	}
}

func BenchmarkDateTimeFormat_New(b *testing.B) {
	loc := intltest.Locale(b, "en-US")

	b.ReportAllocs()
	for b.Loop() {
		format, err := New(locale.List{loc}, benchmarkDateOptions())
		if err != nil {
			b.Fatal(err)
		}
		_ = format
	}
}

func BenchmarkDateTimeFormat_Options(b *testing.B) {
	hour := Options{Hour: new("numeric"), TimeZone: new("UTC")}
	for _, tc := range []struct {
		name string
		tag  string
		opts Options
	}{
		{"day-only", "en-US", Options{Day: new("numeric"), TimeZone: new("UTC")}},
		{"styles", "en-US", Options{DateStyle: new("short"), TimeStyle: new("long"), TimeZone: new("America/New_York")}},
		{"hour", "en", hour},
		{"hour-extensions", "en-u-ca-gregory-hc-h23-nu-arab", hour},
	} {
		b.Run(tc.name, func(b *testing.B) {
			locales := intltest.LocaleList(b, tc.tag)
			format, err := New(locales, tc.opts)
			if err != nil {
				b.Fatal(err)
			}
			b.Run("New", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if _, err := New(locales, tc.opts); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("FormatRange", func(b *testing.B) {
				start := benchmarkDate()
				end := start.AddDate(0, 1, 0)
				if _, err := format.FormatRange(start, end); err != nil {
					b.Fatal(err)
				}
				b.ReportAllocs()
				for b.Loop() {
					if _, err := format.FormatRange(start, end); err != nil {
						b.Fatal(err)
					}
				}
			})
		})
	}
}

func benchmarkDateTimeFormat(b *testing.B) *DateTimeFormat {
	b.Helper()

	format, err := New(locale.List{intltest.Locale(b, "en-US")}, benchmarkDateOptions())
	if err != nil {
		b.Fatal(err)
	}
	return format
}

func benchmarkDateOptions() Options {
	return Options{Year: stringPtr(NumericFieldStyle), Month: stringPtr(ShortMonthStyle), Day: stringPtr(NumericFieldStyle)}
}

func benchmarkDate() time.Time {
	return time.Date(2026, time.May, 8, 12, 0, 0, 0, time.UTC)
}
