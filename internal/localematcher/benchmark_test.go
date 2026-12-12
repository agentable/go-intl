package localematcher

import (
	"strconv"
	"testing"

	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
)

func BenchmarkMatcherRequests(b *testing.B) {
	for _, mode := range []string{"exact", "repeated", "distinct"} {
		b.Run(mode, func(b *testing.B) {
			m := NewMatcher([]string{"en", "nb", "de"}, cldrlocale.Maximize)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				request := "en"
				if mode == "repeated" {
					request = "nn"
				}
				if mode == "distinct" {
					request = "nn-x-" + strconv.Itoa(i)
					i++
				}
				m.Match([]string{request}, "en", AlgorithmBestFit)
			}
		})
	}
}

func BenchmarkNumberLocaleMatcher(b *testing.B) {
	supported := cldrnumber.SupportedLocales()
	b.Run("new", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			NewMatcher(supported, cldrlocale.Maximize)
		}
	})
	b.Run("best-fit", func(b *testing.B) {
		matcher := NewMatcher(supported, cldrlocale.Maximize)
		requests := [...]string{"gsw-CH", "nn-NO", "yue-HK", "en-IN"}
		i := 0
		b.ReportAllocs()
		for b.Loop() {
			matcher.Match([]string{requests[i%len(requests)]}, "en", AlgorithmBestFit)
			i++
		}
	})
}
