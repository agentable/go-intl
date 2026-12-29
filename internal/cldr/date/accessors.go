// Hand-written accessor layer for the date domain. It exposes
// calendar data, day-period rules, locale data, and narrow supported indexes over
// lazily decoded const blobs.

package date

import (
	"maps"
	"slices"
	"strings"
	"time"

	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	"github.com/agentable/go-intl/internal/localeid"
	"github.com/agentable/go-intl/internal/numbering"
)

// ResolveLocale resolves a tag to its kernel locale handle, forwarding to the
// shared locale kernel so date handles index identically to every other domain.
func ResolveLocale(tag string) (Locale, bool) {
	return cldrlocale.ResolveLocale(tag)
}

// SupportedLocales returns the date-supported locale tags in sorted-locale
// order. It reads only the narrow supported blob and never triggers the
// gregorian or day-period blob decode.
func SupportedLocales() []string {
	return supported.Get()
}

// SupportedCalendars returns the canonical ECMA-402 calendar identifiers backed
// by the generated date payload without decoding either calendar.
func SupportedCalendars() []string {
	calendarsOnce.Do(loadCalendars)
	return slices.Clone(calendarIDs)
}

// DayPeriodLocale selects the rule set for a calendar locale. Regional and
// script variants can supply their own names while sharing the language rules.
func DayPeriodLocale(loc Locale, language string) Locale {
	dayPeriodOnce.Do(loadDayPeriods)
	if _, ok := dayPeriodRules[loc]; ok {
		return loc
	}
	base, _ := ResolveLocale(language)
	return base
}

// DayPeriodFor returns the day-period type that contains the given wall-clock
// time for the locale, or "" when no rule matches. Point rules (From == To) take
// precedence over range rules.
func DayPeriodFor(loc Locale, hour, minute, second int) string {
	dayPeriodOnce.Do(loadDayPeriods)
	value := time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute + time.Duration(second)*time.Second
	rules := dayPeriodRulesForLocale(loc)
	for _, rule := range rules {
		if rule.From == rule.To && value == rule.From {
			return rule.Type
		}
	}
	for _, rule := range rules {
		if rule.From == rule.To {
			continue
		}
		if rule.From < rule.To {
			if value >= rule.From && value < rule.To {
				return rule.Type
			}
			continue
		}
		if value >= rule.From || value < rule.To {
			return rule.Type
		}
	}
	return ""
}

func dayPeriodRulesForLocale(loc Locale) []DayPeriodRange {
	rules, ok := dayPeriodRules[loc]
	if !ok {
		return nil
	}
	return rules
}

// GregorianView returns a shared read-only pointer to the locale's Gregorian
// calendar data without cloning its maps. Callers must not mutate the returned
// struct or maps.
func GregorianView(loc Locale) *Gregorian {
	g, ok := gregorianData.Get(loc)
	if !ok || g == nil {
		return &Gregorian{}
	}
	return g
}

// ISO8601Patterns returns shared read-only ISO patterns for loc.
// Localized names for both calendars come from GregorianView.
func ISO8601Patterns(loc Locale) *Patterns {
	patterns, ok := iso8601Data.Get(loc)
	if !ok {
		return &Patterns{}
	}
	return patterns
}

// GregorianFor returns a caller-owned copy of the resolved gregorian calendar
// view for the locale.
func GregorianFor(loc Locale) Gregorian {
	g, ok := gregorianData.Get(loc)
	if !ok || g == nil {
		return Gregorian{}
	}
	out := *g
	out.DayPeriods.Flex = maps.Clone(g.DayPeriods.Flex)
	out.AvailableFormats = maps.Clone(g.AvailableFormats)
	out.IntervalFormats = cloneIntervalFormats(g.IntervalFormats)
	out.AppendItems = maps.Clone(g.AppendItems)
	return out
}

// nameAt indexes a day-period name list, returning "" when the index is past the
// list. A decoded nil or short slice must read as empty rather than panic.
func nameAt(values []string, index int) string {
	if index < len(values) {
		return values[index]
	}
	return ""
}

func dayPeriodNamesAt(wide, abbr, narrow []string, index int) dayPeriodNames {
	return dayPeriodNames{
		Wide:   nameAt(wide, index),
		Abbr:   nameAt(abbr, index),
		Narrow: nameAt(narrow, index),
	}
}

const (
	dayPeriodAMSlot = 1
	dayPeriodPMSlot = 3
)

type flexibleDayPeriodSlot struct {
	key   string
	index int
}

var flexibleDayPeriodSlots = [...]flexibleDayPeriodSlot{
	{key: "midnight", index: 0},
	{key: "noon", index: 2},
	{key: "morning1", index: 4},
	{key: "morning2", index: 5},
	{key: "afternoon1", index: 6},
	{key: "afternoon2", index: 7},
	{key: "evening1", index: 8},
	{key: "evening2", index: 9},
	{key: "night1", index: 10},
	{key: "night2", index: 11},
}

func flexibleDayPeriodNames(wide, abbr, narrow []string) map[string]dayPeriodNames {
	out := make(map[string]dayPeriodNames, len(flexibleDayPeriodSlots))
	for _, period := range flexibleDayPeriodSlots {
		names := dayPeriodNamesAt(wide, abbr, narrow, period.index)
		if names.Wide != "" {
			out[period.key] = names
		}
	}
	return out
}

func cloneIntervalFormats(formats map[string]map[string]string) map[string]map[string]string {
	if formats == nil {
		return nil
	}
	out := make(map[string]map[string]string, len(formats))
	for skeleton, fields := range formats {
		out[skeleton] = maps.Clone(fields)
	}
	return out
}

// DateLocaleData exposes the extension keys Intl.DateTimeFormat ResolveLocale
// consults. It owns the calendar key directly and derives the hour-cycle and
// numbering-system keys from the locale kernel.
type DateLocaleData struct{}

func (DateLocaleData) For(locale, key string) []string {
	switch key {
	case "ca":
		return SupportedCalendars()
	case "hc":
		return hourCycleLocaleData(locale)
	case "nu":
		return numberingSystemLocaleData(locale)
	default:
		return nil
	}
}

func (DateLocaleData) DefaultExtension(locale, key string) string {
	switch key {
	case "ca":
		return "gregory"
	case "hc":
		return hourCyclePreferences(locale)[0]
	case "nu":
		if loc, ok := cldrlocale.ResolveLocale(locale); ok {
			if ns := loc.DefaultNumberingSystem(); ns != "" {
				return ns
			}
		}
		return numbering.DefaultNumberingSystem
	default:
		return ""
	}
}

func (DateLocaleData) SupportsExtension(_, key, value string) bool {
	if value == "" {
		return false
	}
	switch key {
	case "ca":
		return value == "gregory" || value == "iso8601"
	case "hc":
		return value == "h11" || value == "h12" || value == "h23" || value == "h24"
	case "nu":
		return numbering.IsSimpleNumberingSystem(value)
	default:
		return false
	}
}

func numberingSystemLocaleData(locale string) []string {
	defaultNumberingSystem := numbering.DefaultNumberingSystem
	if loc, ok := cldrlocale.ResolveLocale(locale); ok {
		if ns := loc.DefaultNumberingSystem(); ns != "" {
			defaultNumberingSystem = ns
		}
	}
	return localeid.RelevantExtensionValues(defaultNumberingSystem, numbering.SimpleNumberingSystems()...)
}

func hourCycleLocaleData(locale string) []string {
	defaultCycle := hourCyclePreferences(locale)[0]
	return localeid.RelevantExtensionValues(defaultCycle, "h11", "h12", "h23", "h24")
}

// HourCycleFor selects the independent regional preference for hour12. Region
// maximization is used only to look up data; it never changes the public tag.
func HourCycleFor(locale string, hour12 bool) string {
	for _, cycle := range hourCyclePreferences(locale) {
		if hour12 == (cycle == "h11" || cycle == "h12") {
			return cycle
		}
	}
	if hour12 {
		return "h12"
	}
	return "h23"
}

func hourCyclePreferences(locale string) []string {
	region := localeRegion(locale)
	if region == "" {
		region = localeRegion(cldrlocale.Maximize(locale))
	}
	language, _, _ := strings.Cut(locale, "-")
	return cldrlocale.HourCyclePreference(language, region)
}

func localeRegion(locale string) string {
	first := true
	for part := range strings.SplitSeq(locale, "-") {
		if first {
			first = false
			continue
		}
		if len(part) == 1 {
			return ""
		}
		if localeid.IsUnicodeRegionSubtag(part) {
			if part == "ZZ" {
				return ""
			}
			return part
		}
	}
	return ""
}
