package localematcher_test

import (
	"strconv"
	"testing"

	intl "github.com/agentable/go-intl"
	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
	"github.com/agentable/go-intl/locale"
	"github.com/agentable/go-intl/x/localematcher"
)

func BenchmarkMatcherNew(b *testing.B) {
	for _, available := range []locale.List{
		nil,
		locale.MustParseList("en", "fr"),
		locale.MustParseList(cldrnumber.SupportedLocales()...),
	} {
		for _, algorithm := range []intl.LocaleMatcher{intl.Lookup, intl.BestFit} {
			b.Run(string(algorithm)+"/"+strconv.Itoa(len(available)), func(b *testing.B) {
				opts := localematcher.Options{Algorithm: algorithm}
				b.ReportAllocs()
				for b.Loop() {
					if _, err := localematcher.New(available, opts); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

func BenchmarkMatcherEmpty(b *testing.B) {
	requested := make(locale.List, 256)
	for i := range requested {
		requested[i] = locale.MustParse("fr-u-nu-arab-x-" + strconv.Itoa(i))
	}
	for _, algorithm := range []intl.LocaleMatcher{intl.Lookup, intl.BestFit} {
		m, err := localematcher.New(nil, localematcher.Options{Algorithm: algorithm})
		if err != nil {
			b.Fatal(err)
		}
		for _, n := range []int{1, 21, 256} {
			b.Run(string(algorithm)+"/"+strconv.Itoa(n), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if _, ok := m.Match(requested[:n]); ok {
						b.Fatal("empty catalog matched")
					}
				}
			})
		}
	}
}

func BenchmarkMatcherFirstChoice(b *testing.B) {
	for _, tc := range []struct {
		name, first string
		algorithm   intl.LocaleMatcher
	}{
		{"exact", "en-US", intl.BestFit},
		{"best-fit", "en-US-x-shop", intl.BestFit},
		{"lookup", "en-US-x-shop", intl.Lookup},
	} {
		m, err := localematcher.New(locale.MustParseList("en-US", "fr"), localematcher.Options{Algorithm: tc.algorithm})
		if err != nil {
			b.Fatal(err)
		}
		for _, n := range []int{1, 8, 256, 1024} {
			b.Run(tc.name+"/"+strconv.Itoa(n), func(b *testing.B) {
				tags := make([]string, n)
				tags[0] = tc.first
				for i := 1; i < n; i++ {
					tags[i] = "fr-u-nu-arab-x-" + strconv.Itoa(i)
				}
				requested := locale.MustParseList(tags...)
				b.ReportAllocs()
				for b.Loop() {
					if got, ok := m.Match(requested); !ok || got.String() != "en-US" {
						b.Fatalf("Match = (%s, %v), want (en-US, true)", got, ok)
					}
				}
			})
		}
	}
}
