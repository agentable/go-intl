package relativetimeformat

import (
	"testing"

	cldrrelativetime "github.com/agentable/go-intl/internal/cldr/relativetime"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/locale"
)

func BenchmarkCompileFieldsForLocale(b *testing.B) {
	for _, tc := range []struct {
		tag   string
		style Style
	}{{"ru", ShortStyle}, {"en", NarrowStyle}, {"en", LongStyle}} {
		b.Run(tc.tag+"/"+string(tc.style), func(b *testing.B) {
			loc, ok := cldrrelativetime.ResolveLocale(tc.tag)
			if !ok {
				b.Fatal(tc.tag)
			}
			if _, err := compileFieldsForLocale(loc, tc.style); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				if _, err := compileFieldsForLocale(loc, tc.style); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkRelativeTimeFormat_NewForLocales(b *testing.B) {
	locales := locale.List{intltest.Locale(b, "en-US")}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := NewForLocales(locales, Options{}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRelativeTimeFormat_Long_Cached(b *testing.B) {
	format := benchmarkRelativeTimeFormat(b, Options{})

	b.ReportAllocs()
	for b.Loop() {
		if _, err := format.Format(-3, Day); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRelativeTimeFormat_NumericAuto_Cached(b *testing.B) {
	format := benchmarkRelativeTimeFormat(b, Options{Numeric: NumericAuto})

	b.ReportAllocs()
	for b.Loop() {
		if _, err := format.Format(-1, Day); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRelativeTimeFormat_NumericAutoMiss_Cached(b *testing.B) {
	format := benchmarkRelativeTimeFormat(b, Options{Numeric: NumericAuto, NumberingSystem: "arab"})
	b.Run("text", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := format.Format(-1234.5, Day); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("parts", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := format.FormatToParts(-1234.5, Day); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func benchmarkRelativeTimeFormat(b *testing.B, opts Options) *RelativeTimeFormat {
	b.Helper()

	format, err := New("en-US", opts)
	if err != nil {
		b.Fatal(err)
	}
	return format
}
