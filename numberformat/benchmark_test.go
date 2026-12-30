package numberformat

import (
	"strconv"
	"strings"
	"testing"

	intl "github.com/agentable/go-intl"
	pubdecimal "github.com/agentable/go-intl/decimal"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/locale"
)

func BenchmarkParseValue(b *testing.B) {
	for _, input := range []string{"1234.567", "1.7976931348623157e308", "2.4703282292062328e-324"} {
		b.Run(input, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := pubdecimal.Parse(input); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkNumberFormat_Decimal_PerCall(b *testing.B) {
	loc := intltest.Locale(b, "en-US")

	b.ReportAllocs()
	for b.Loop() {
		format, err := NewForLocales(locale.List{loc}, Options{})
		if err != nil {
			b.Fatal(err)
		}
		_ = format.FormatInt(1234567)
	}
}

func BenchmarkNumberFormat_Decimal_Cached(b *testing.B) {
	format, err := New("en-US", Options{})
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	for b.Loop() {
		_ = format.FormatInt(1234567)
	}
}

func BenchmarkNumberFormat_AppendFormat_Cached(b *testing.B) {
	format, err := New("en-US", Options{})
	if err != nil {
		b.Fatal(err)
	}
	v := pubdecimal.Int(1234567)
	buf := make([]byte, 0, 64)

	b.ReportAllocs()
	for b.Loop() {
		buf = format.AppendFormat(buf[:0], v)
	}
}

func BenchmarkNumberFormat_LocalizedDigits(b *testing.B) {
	f, err := New("en", Options{NumberingSystem: "mathbold"})
	if err != nil {
		b.Fatal(err)
	}
	for _, digits := range []int{7, 4096} {
		var v pubdecimal.Value
		if err := v.UnmarshalText([]byte(strings.Repeat("1", digits))); err != nil {
			b.Fatal(err)
		}
		b.Run("append/"+strconv.Itoa(digits), func(b *testing.B) {
			dst := make([]byte, 0, len(f.Format(v)))
			b.ReportAllocs()
			for b.Loop() {
				dst = f.AppendFormat(dst[:0], v)
			}
		})
		b.Run("parts/"+strconv.Itoa(digits), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = f.FormatToParts(v)
			}
		})
	}
}

func BenchmarkNumberFormat_AppendFormat_Currency(b *testing.B) {
	for _, display := range []CurrencyDisplay{CurrencyDisplayCode, CurrencyDisplaySymbol} {
		f, err := New("en-US", Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: display})
		if err != nil {
			b.Fatal(err)
		}
		for _, digits := range []int{7, 4096} {
			b.Run(string(display)+"/"+strconv.Itoa(digits), func(b *testing.B) {
				var v pubdecimal.Value
				if err := v.UnmarshalText([]byte(strings.Repeat("1", digits))); err != nil {
					b.Fatal(err)
				}
				benchmarkAppendCurrency(b, f, v)
			})
		}
	}
}

func BenchmarkNumberFormat_AppendFormat_CompactCurrency(b *testing.B) {
	for _, tag := range []string{"en", "he"} {
		f, err := New(tag, Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayCode, Notation: CompactNotation})
		if err != nil {
			b.Fatal(err)
		}
		for _, n := range []int64{19, -1000, 1234567} {
			b.Run(tag+"/"+strconv.FormatInt(n, 10), func(b *testing.B) {
				benchmarkAppendCurrency(b, f, pubdecimal.Int(n))
			})
		}
	}
}

func benchmarkAppendCurrency(b *testing.B, f *NumberFormat, v pubdecimal.Value) {
	want := partsText(f.FormatToParts(v))
	dst := make([]byte, 0, len(want))
	b.ReportAllocs()
	for b.Loop() {
		dst = f.AppendFormat(dst[:0], v)
	}
	if string(dst) != want {
		b.Fatal("AppendFormat differs from parts")
	}
}

func BenchmarkNumberFormat_Percent_Cached(b *testing.B) {
	format, err := New("en-US", Options{Style: PercentStyle})
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	for b.Loop() {
		_ = format.FormatFloat(0.5)
	}
}

func BenchmarkNumberFormat_Currency_Cached(b *testing.B) {
	format, err := New("en-US", Options{Style: CurrencyStyle, Currency: "USD"})
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	for b.Loop() {
		_ = format.FormatFloat(1234.5)
	}
}

func BenchmarkNumberFormat_Compact_Cached(b *testing.B) {
	format, err := New("en-US", Options{Notation: CompactNotation})
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	for b.Loop() {
		_ = format.FormatInt(1234567)
	}
}

func BenchmarkNumberFormat_FormatToParts_Cached(b *testing.B) {
	format, err := New("en-US", Options{})
	if err != nil {
		b.Fatal(err)
	}
	for _, value := range []float64{1234567.89, -1234567.89} {
		b.Run(strconv.FormatFloat(value, 'f', -1, 64), func(b *testing.B) {
			v := pubdecimal.Float(value)
			b.ReportAllocs()
			for b.Loop() {
				_ = format.FormatToParts(v)
			}
		})
	}
}

func BenchmarkNumberFormat_PrecisionChoice(b *testing.B) {
	f, err := New("en-US", Options{MaximumSignificantDigits: 3, MaximumFractionDigits: new(2), RoundingPriority: "lessPrecision"})
	if err != nil {
		b.Fatal(err)
	}
	for _, input := range []string{"12345.678", strings.Repeat("1", 100) + ".678"} {
		b.Run(strconv.Itoa(len(input)), func(b *testing.B) {
			v, err := pubdecimal.Parse(input)
			if err != nil {
				b.Fatal(err)
			}
			var buf [256]byte
			b.ReportAllocs()
			for b.Loop() {
				_ = f.AppendFormat(buf[:0], v)
			}
		})
	}
}

func BenchmarkNumberFormat_FormatRange_Cached(b *testing.B) {
	format, err := New("en-US", Options{})
	if err != nil {
		b.Fatal(err)
	}
	s, e := pubdecimal.Int(1234), pubdecimal.Int(5678)

	b.ReportAllocs()
	for b.Loop() {
		if _, err := format.FormatRange(s, e); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNumberFormat_NewForLocales(b *testing.B) {
	loc := intltest.Locale(b, "en-US")

	b.ReportAllocs()
	for b.Loop() {
		format, err := NewForLocales(locale.List{loc}, Options{})
		if err != nil {
			b.Fatal(err)
		}
		_ = format
	}
}

func BenchmarkNumberFormat_SupportedLocalesOf(b *testing.B) {
	run := func(name, tag string, algorithm intl.LocaleMatcher) {
		b.Run(name+"/"+string(algorithm), func(b *testing.B) {
			requested := intltest.LocaleList(b, tag)
			if _, err := SupportedLocalesOf(requested, algorithm); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				if _, err := SupportedLocalesOf(requested, algorithm); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	for _, tag := range []string{"en", "nn"} {
		for _, algorithm := range []intl.LocaleMatcher{intl.Lookup, intl.BestFit} {
			run(tag, tag, algorithm)
		}
	}
	for _, n := range []int{1024, 2048, 4096, 8192} {
		run("private-"+strconv.Itoa(n), "fr-u-nu-thai-x-shop"+strings.Repeat("-aaa", n), intl.Lookup)
	}
}

func BenchmarkNumberFormat_Partition_Cached(b *testing.B) {
	value := pubdecimal.Float(1234567.89)
	end := pubdecimal.Float(2345678.91)
	for _, tt := range []struct {
		name string
		opts Options
	}{
		{"decimal", Options{}},
		{"currency", Options{Style: CurrencyStyle, Currency: "USD"}},
		{"unit", Options{Style: UnitStyle, Unit: "meter-per-second"}},
		{"compact", Options{Notation: CompactNotation}},
		{"scientific", Options{Notation: ScientificNotation}},
		{"arab", Options{NumberingSystem: "arab"}},
		{"precision", Options{MinimumFractionDigits: new(20), MaximumFractionDigits: new(20)}},
	} {
		b.Run(tt.name, func(b *testing.B) {
			f, err := New("en", tt.opts)
			if err != nil {
				b.Fatal(err)
			}
			b.Run("text", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					_ = f.Format(value)
				}
			})
			b.Run("parts", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					_ = f.FormatToParts(value)
				}
			})
			b.Run("range", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if _, err := f.FormatRange(value, end); err != nil {
						b.Fatal(err)
					}
				}
			})
		})
	}
}
