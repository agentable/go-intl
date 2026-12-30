package displaynames_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/agentable/go-intl/displaynames"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/locale"
)

func BenchmarkDisplayNames_NewForLocales(b *testing.B) {
	locales := locale.List{intltest.Locale(b, "en")}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := displaynames.NewForLocales(locales, displaynames.Language, displaynames.Options{}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDisplayNames_OfLanguage_Cached(b *testing.B) {
	dn := benchmarkDisplayNames(b, displaynames.Language, displaynames.Options{})

	b.ReportAllocs()
	for b.Loop() {
		got, ok, err := dn.Of("fr")
		if err != nil || !ok || got != "French" {
			b.Fatalf("Of(fr) = %q, %v, %v; want French, true, nil", got, ok, err)
		}
	}
}

func BenchmarkDisplayNames_OfCompoundLanguage_Cached(b *testing.B) {
	for _, tc := range []struct {
		display displaynames.LanguageDisplay
		code    string
		want    string
	}{
		{displaynames.StandardLanguageDisplay, "sl-Latn-SI-rozaj", "Slovenian (Latin, Slovenia, Resian)"},
		{displaynames.DialectLanguageDisplay, "zh-Hans-CN", "Simplified Chinese (China)"},
	} {
		b.Run(string(tc.display), func(b *testing.B) {
			dn := benchmarkDisplayNames(b, displaynames.Language, displaynames.Options{
				LanguageDisplay: tc.display,
			})
			b.ReportAllocs()
			for b.Loop() {
				if got, ok, err := dn.Of(tc.code); err != nil || !ok || got != tc.want {
					b.Fatalf("Of(%s) = %q, %v, %v; want %q, true, nil", tc.code, got, ok, err, tc.want)
				}
			}
		})
	}
}

func BenchmarkDisplayNames_OfFallback_Cached(b *testing.B) {
	dn := benchmarkDisplayNames(b, displaynames.Region, displaynames.Options{})

	b.ReportAllocs()
	for b.Loop() {
		got, ok, err := dn.Of("qq")
		if err != nil || !ok || got != "QQ" {
			b.Fatalf("Of(qq) = %q, %v, %v; want QQ, true, nil", got, ok, err)
		}
	}
}

func benchmarkDisplayNames(b *testing.B, typ displaynames.Type, opts displaynames.Options) *displaynames.DisplayNames {
	b.Helper()

	dn, err := displaynames.New("en", typ, opts)
	if err != nil {
		b.Fatal(err)
	}
	return dn
}

func BenchmarkLanguageVariants(b *testing.B) {
	dn := benchmarkDisplayNames(b, displaynames.Language, displaynames.Options{})
	for _, count := range []int{1024, 2048, 4096} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			ids := make([]string, count)
			for i := range ids {
				ids[i] = fmt.Sprintf("%05d", i)
			}
			code := "en-" + strings.Join(ids, "-")
			want := "English (" + strings.Join(ids, ", ") + ")"
			if got, ok, err := dn.Of(code); err != nil || !ok || got != want {
				b.Fatalf("Of lost variants: ok=%v, error=%v", ok, err)
			}
			b.ReportAllocs()
			for b.Loop() {
				if _, ok, err := dn.Of(code); err != nil || !ok {
					b.Fatalf("Of failed: ok=%v, error=%v", ok, err)
				}
			}
		})
	}
}
