package durationformat

import (
	"sync"

	intl "github.com/agentable/go-intl"
	cldrlist "github.com/agentable/go-intl/internal/cldr/list"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
	cldrplural "github.com/agentable/go-intl/internal/cldr/plural"
	cldrunit "github.com/agentable/go-intl/internal/cldr/unit"
	"github.com/agentable/go-intl/internal/ecma402"
	"github.com/agentable/go-intl/locale"
)

func SupportedLocalesOf(locales locale.List, matcher intl.LocaleMatcher) (locale.List, error) {
	return ecma402.SupportedLocalesOf(ecma402.SupportedLocalesOptions{
		Owner:         durationFormatOwner,
		Matcher:       durationLocaleMatcher(),
		Requested:     locales,
		LocaleMatcher: matcher,
	})
}

var supportedLocales = sync.OnceValue(func() []string {
	return cldrlocale.IntersectSupportedLocales(
		cldrnumber.SupportedLocales(),
		cldrlist.SupportedLocales(),
		cldrplural.SupportedLocales(),
		cldrunit.SupportedLocales(),
	)
})
