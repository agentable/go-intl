package listformat

import (
	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/ecma402"
	"github.com/agentable/go-intl/locale"
)

// SupportedLocalesOf returns the subset of locales supported by ListFormat.
func SupportedLocalesOf(locales locale.List, matcher intl.LocaleMatcher) (locale.List, error) {
	return ecma402.SupportedLocalesOf(ecma402.SupportedLocalesOptions{
		Owner:         listFormatOwner,
		Matcher:       listLocaleMatcher(),
		Requested:     locales,
		LocaleMatcher: matcher,
	})
}
