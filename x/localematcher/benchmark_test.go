package localematcher_test

import (
	"strconv"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/locale"
	"github.com/agentable/go-intl/x/localematcher"
)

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
