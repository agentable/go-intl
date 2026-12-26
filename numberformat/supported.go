package numberformat

import (
	intl "github.com/agentable/go-intl"
	cldrcurrency "github.com/agentable/go-intl/internal/cldr/currency"
	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
	"github.com/agentable/go-intl/internal/ecma402"
	"github.com/agentable/go-intl/internal/unitid"
	"github.com/agentable/go-intl/locale"
)

// SupportedLocalesOf returns the subset of locales supported by NumberFormat.
func SupportedLocalesOf(locales locale.List, matcher intl.LocaleMatcher) (locale.List, error) {
	return ecma402.SupportedLocalesOf(ecma402.SupportedLocalesOptions{
		Owner:         numberFormatOwner,
		Matcher:       numberLocaleMatcher(),
		Requested:     locales,
		LocaleMatcher: matcher,
	})
}

// SupportedCurrencies returns the sorted, canonical ISO 4217 currency identifiers
// for Intl.supportedValuesOf("currency").
func SupportedCurrencies() []string {
	return cldrcurrency.SupportedCodes()
}

// SupportedNumberingSystems returns the sorted, canonical numbering-system
// identifiers for Intl.supportedValuesOf("numberingSystem").
func SupportedNumberingSystems() []string {
	return cldrnumber.SupportedNumberingSystems()
}

// SupportedUnits returns the sorted, canonical sanctioned simple unit
// identifiers for Intl.supportedValuesOf("unit").
func SupportedUnits() []string {
	return unitid.SanctionedSimpleUnitIdentifiers()
}
