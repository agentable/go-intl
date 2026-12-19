package codegen

import (
	"fmt"
	"maps"
	"slices"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
	"github.com/agentable/go-intl/tools/gen-cldr/extract"
)

const (
	dateCLDRGregorianCalendar      = "gregorian"
	dateSupportedGregorianCalendar = "gregory"
	dateSupportedISO8601Calendar   = "iso8601"
)

var dateStyleSlotOrder = [...]string{"full", "long", "medium", "short"}

// encodeDates renders embedded date assets. The Gregorian index stores sorted
// locale deltas and deduplicated (offset, length) spans into the calendar
// payload. Supported locales and calendars store strings inline so narrow
// queries never inflate _data.
func encodeDates(input RuntimeInput, table *StringTable) (payloadOutput, error) {
	dates := input.Dates
	localeIndex := localeIndexMap(input.Locales)

	gregLocales := dateGregorianLocales(dates)
	gregorianIndex, gregorianData, err := appendDeduplicatedLocaleBlobs(gregLocales, localeIndex, func(e *blobEncoder, locale string) {
		encodeCalendar(e, dates[locale].Calendars[dateCLDRGregorianCalendar], table)
	})
	if err != nil {
		return payloadOutput{}, err
	}

	var dayPeriods blobEncoder
	ruleSet := dateDayPeriodRuleSet(dates)
	dpLocales := slices.Sorted(maps.Keys(ruleSet))
	dpLocales = slices.DeleteFunc(dpLocales, func(locale string) bool {
		_, ok := localeIndex[locale]
		return !ok
	})
	if err := dayPeriods.appendLocaleDeltaRecords(dpLocales, localeIndex, func(locale string) {
		rules := ruleSet[locale]
		appendCountedSlice(&dayPeriods, rules, func(rule cldr.DayPeriodRange) {
			appendDayPeriodRange(&dayPeriods, rule, table)
		})
	}); err != nil {
		return payloadOutput{}, err
	}

	var supported blobEncoder
	supported.appendInlineStringSlice(gregLocales)

	var calendars blobEncoder
	calendarIDs, err := dateSupportedCalendars(dates)
	if err != nil {
		return payloadOutput{}, err
	}
	calendars.appendInlineStringSlice(calendarIDs)

	return renderPayloadFiles("date", table, true,
		payloadBlob{name: "_dateGregorianIndexBlob", bytes: gregorianIndex},
		payloadBlob{name: "_dateGregorianBlob", bytes: gregorianData, flate: true},
		payloadBlob{name: "_dateDayPeriodBlob", bytes: dayPeriods.bytes(), flate: true},
		payloadBlob{name: "_dateSupportedBlob", bytes: supported.bytes()},
		payloadBlob{name: "_dateCalendarBlob", bytes: calendars.bytes()},
	)
}

// encodeCalendar serializes one gregorian Calendar. The decoder reads the fields
// back in this exact order directly into Gregorian.
func encodeCalendar(e *blobEncoder, cal cldr.Calendar, table *StringTable) {
	for _, key := range calendarNameKeyOrder[:] {
		encodeCalendarNames(e, cal.Names[key], table)
	}
	encodeStyleSlots(e, cal.DateFormats, table)
	encodeStyleSlots(e, cal.TimeFormats, table)
	encodeStyleSlots(e, cal.DateTimeFormats, table)
	encodeStyleSlots(e, cal.DateTimeAtFormats, table)
	e.appendStringRefMap(cal.AvailableFormats, table)
	e.appendStringRef(table.Add(cal.IntervalFormats.FallbackPattern))
	encodeIntervalSkeletons(e, cal.IntervalFormats.BySkeleton, table)
	e.appendStringRefMap(cal.AppendItems, table)
}

func encodeStyleSlots(e *blobEncoder, values map[string]string, table *StringTable) {
	for _, key := range dateStyleSlotOrder {
		e.appendStringRef(table.Add(values[key]))
	}
}

func encodeCalendarNames(e *blobEncoder, names cldr.CalendarNames, table *StringTable) {
	e.appendStringRefSlice(names.Eras, table)
	e.appendStringRefSlice(names.Months, table)
	e.appendStringRefSlice(names.Weekdays, table)
	e.appendStringRefSlice(names.DayPeriods, table)
}

func appendDayPeriodRange(e *blobEncoder, rule cldr.DayPeriodRange, table *StringTable) {
	e.appendUvarint(uint64(rule.From))
	e.appendUvarint(uint64(rule.To))
	e.appendStringRef(table.Add(rule.Type))
}

// calendarNameKeyOrder is the fixed serialization order of the six CalendarNames
// entries. The decoder rebuilds the calendarNameKey map from this same order.
var calendarNameKeyOrder = [...]cldr.CalendarNameKey{
	{Width: "wide", Context: "format"},
	{Width: "abbreviated", Context: "format"},
	{Width: "narrow", Context: "format"},
	{Width: "wide", Context: "stand-alone"},
	{Width: "abbreviated", Context: "stand-alone"},
	{Width: "narrow", Context: "stand-alone"},
}

func encodeIntervalSkeletons(e *blobEncoder, values map[string]map[string]string, table *StringTable) {
	appendStringRefKeyMap(e, values, table, func(intervals map[string]string) {
		e.appendStringRefMap(intervals, table)
	})
}

// dateGregorianLocales returns the locales with gregorian calendar data in
// sorted payload order.
func dateGregorianLocales(dates extract.Dates) []string {
	out := make([]string, 0, len(dates))
	for _, locale := range sortedLocaleKeys(dates) {
		if _, ok := dates[locale].Calendars[dateCLDRGregorianCalendar]; ok {
			out = append(out, locale)
		}
	}
	return out
}

// dateDayPeriodRuleSet flattens the day-period rule set carried by every
// locale's Dates record into one map keyed by ruleset-locale. Each locale's
// DayPeriodRules holds the same full ruleset map (keyed by the supplemental
// dayPeriods.json locales), so iterating any one locale's map yields the union.
func dateDayPeriodRuleSet(dates extract.Dates) map[string][]cldr.DayPeriodRange {
	out := make(map[string][]cldr.DayPeriodRange)
	for _, locale := range sortedLocaleKeys(dates) {
		maps.Copy(out, dates[locale].DayPeriodRules)
	}
	return out
}

// dateSupportedCalendars returns the ECMA-402 calendar identifiers supported by
// the date payload: CLDR Gregorian maps to ECMA-402 Gregorian, and its presence
// adds the ECMA-402 ISO 8601 bridge.
func dateSupportedCalendars(dates extract.Dates) ([]string, error) {
	hasGregorian := false
	for _, locale := range sortedLocaleKeys(dates) {
		for calendar := range dates[locale].Calendars {
			if calendar != dateCLDRGregorianCalendar {
				return nil, fmt.Errorf("date locale %q has no encoder route for calendar %q", locale, calendar)
			}
			hasGregorian = true
		}
	}
	if !hasGregorian {
		return nil, nil
	}
	return []string{dateSupportedGregorianCalendar, dateSupportedISO8601Calendar}, nil
}
