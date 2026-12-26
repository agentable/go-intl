package localematcher

import (
	"testing"

	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
)

func TestMatchDispatchesAlgorithm(t *testing.T) {
	t.Parallel()

	m := NewMatcher([]string{"zh", "zh-Hant"}, cldrlocale.Maximize)
	lookup := m.Match([]string{"zh-TW"}, "en", AlgorithmLookup)
	if lookup.Locale != "zh-TW" || lookup.DataLocale != "zh-Hant" {
		t.Fatalf("Match(lookup) = %#v, want locale zh-TW data zh-Hant", lookup)
	}

	bestFit := m.Match([]string{"zh-TW"}, "en", AlgorithmBestFit)
	if bestFit.Locale != "zh-TW" || bestFit.DataLocale != "zh-Hant" {
		t.Fatalf("Match(best fit) = %#v, want locale zh-TW data zh-Hant", bestFit)
	}
}
