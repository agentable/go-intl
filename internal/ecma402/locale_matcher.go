package ecma402

import (
	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/localematcher"
)

var localeMatcherValues = [...]string{string(intl.Lookup), string(intl.BestFit)}

// ValidateLocaleMatcher validates an [intl.LocaleMatcher] option (empty means default best fit).
func ValidateLocaleMatcher(owner, loc string, matcher intl.LocaleMatcher) error {
	return ValidateStringOption(owner, loc, "localeMatcher", string(matcher), false, localeMatcherValues[:])
}

// LocaleMatcherAlgorithm maps an [intl.LocaleMatcher] to the internal matcher algorithm.
func LocaleMatcherAlgorithm(value intl.LocaleMatcher) (localematcher.Algorithm, bool) {
	switch value {
	case "", intl.BestFit:
		return localematcher.AlgorithmBestFit, true
	case intl.Lookup:
		return localematcher.AlgorithmLookup, true
	default:
		return 0, false
	}
}
