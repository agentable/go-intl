package pluralrules

import (
	"testing"

	pubdecimal "github.com/agentable/go-intl/decimal"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/locale"
)

func BenchmarkPluralRules_New(b *testing.B) {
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
