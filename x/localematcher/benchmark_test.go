package localematcher_test

import (
	"strconv"
	"testing"

	"github.com/agentable/go-intl/locale"
	"github.com/agentable/go-intl/x/localematcher"
)

func BenchmarkMatcherFirstChoice(b *testing.B) {
	m, err := localematcher.New(locale.MustParseList("en-US", "fr"), localematcher.Options{})
	if err != nil {
		b.Fatal(err)
	}
	for _, n := range []int{1, 8, 256, 1024} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			tags := make([]string, n)
			tags[0] = "en-US"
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
