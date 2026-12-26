package datetimeformat

import (
	intl "github.com/agentable/go-intl"
	cldrdate "github.com/agentable/go-intl/internal/cldr/date"
	"github.com/agentable/go-intl/internal/ecma402"
	tzregistry "github.com/agentable/go-intl/internal/tz/registry"
	"github.com/agentable/go-intl/locale"
)

// SupportedLocalesOf returns the subset of locales supported by DateTimeFormat.
func SupportedLocalesOf(locales locale.List, matcher intl.LocaleMatcher) (locale.List, error) {
	return ecma402.SupportedLocalesOf(ecma402.SupportedLocalesOptions{
		Owner:         dateTimeFormatOwner,
		Matcher:       dateLocaleMatcher(),
		Requested:     locales,
		LocaleMatcher: matcher,
	})
}

// SupportedCalendars returns the sorted, canonical calendar identifiers
// for Intl.supportedValuesOf("calendar").
func SupportedCalendars() []string {
	return cldrdate.SupportedCalendars()
}

// SupportedTimeZones returns the sorted, canonical IANA time-zone identifiers
// for Intl.supportedValuesOf("timeZone").
func SupportedTimeZones() []string {
	return tzregistry.SupportedTimeZones()
}
