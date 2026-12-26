package pluralrules

import (
	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/ecma402"
	"github.com/agentable/go-intl/locale"
)

// SupportedLocalesOf returns the subset of locales supported by PluralRules.
func SupportedLocalesOf(locales locale.List, matcher intl.LocaleMatcher) (locale.List, error) {
	return ecma402.SupportedLocalesOf(ecma402.SupportedLocalesOptions{
		Owner:         pluralRulesOwner,
		Matcher:       pluralRulesLocaleMatcher(),
		Requested:     locales,
		LocaleMatcher: matcher,
	})
}
