package pluralrules

import (
	"math/big"
	"strconv"
	"strings"
	"testing"

	pubdecimal "github.com/agentable/go-intl/decimal"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/locale"
)

func BenchmarkPluralRules_NewForLocales(b *testing.B) {
	locales := locale.List{intltest.Locale(b, "en-US")}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := NewForLocales(locales, Options{}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPluralRules_Cardinal_Cached(b *testing.B) {
	rules := benchmarkPluralRules(b, Options{})

	b.ReportAllocs()
	for b.Loop() {
		_ = rules.SelectInt(2)
	}
}

func BenchmarkPluralRules_Ordinal_Cached(b *testing.B) {
	rules := benchmarkPluralRules(b, Options{Type: Ordinal})

	b.ReportAllocs()
	for b.Loop() {
		_ = rules.SelectInt(2)
	}
}

func BenchmarkPluralRules_Ordinal_BigInt(b *testing.B) {
	rules, err := New("az", Options{Type: Ordinal})
	if err != nil {
		b.Fatal(err)
	}
	for _, digits := range []int{19, 21, 1000, 10000} {
		b.Run(strconv.Itoa(digits), func(b *testing.B) {
			n, ok := new(big.Int).SetString(strings.Repeat("9", digits), 10)
			if !ok {
				b.Fatal("invalid benchmark integer")
			}
			v := pubdecimal.BigInt(n)
			b.ReportAllocs()
			for b.Loop() {
				_ = rules.Select(v)
			}
		})
	}
}

func BenchmarkPluralRules_Cardinal_BigInt(b *testing.B) {
	n, ok := new(big.Int).SetString(strings.Repeat("9", 9998)+"23", 10)
	if !ok {
		b.Fatal("invalid benchmark integer")
	}
	v := pubdecimal.BigInt(n)
	for _, digits := range []int{0, 1} {
		b.Run("minimumFractionDigits="+strconv.Itoa(digits), func(b *testing.B) {
			rules, err := New("ar", Options{MinimumFractionDigits: new(digits)})
			if err != nil {
				b.Fatal(err)
			}
			if got := rules.Select(v); got != Many {
				b.Fatalf("Select(BigInt) = %s, want many", got)
			}
			b.ReportAllocs()
			for b.Loop() {
				_ = rules.Select(v)
			}
		})
	}
}

func BenchmarkPluralRules_SelectRange_Cached(b *testing.B) {
	rules := benchmarkPluralRules(b, Options{})

	b.ReportAllocs()
	for b.Loop() {
		_ = mustRangeCategory(rules.SelectRange(pubdecimal.Int(1), pubdecimal.Int(2)))
	}
}

func benchmarkPluralRules(b *testing.B, opts Options) *PluralRules {
	b.Helper()

	rules, err := New("en-US", opts)
	if err != nil {
		b.Fatal(err)
	}
	return rules
}
