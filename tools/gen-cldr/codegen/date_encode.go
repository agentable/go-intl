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

// encodeDates renders chunked inline-string date assets with a shared skeleton
// key table and zero monolithic _data pool.
func encodeDates(input RuntimeInput) (payloadOutput, error) {
	dates := input.Dates
	localeIndex := localeIndexMap(input.Locales)

	gregLocales := dateGregorianLocales(dates)
	allKeys := collectDateMapKeys(dates, gregLocales)
	keyIndex := keyIndexMap(allKeys)

	var keyBlob blobEncoder
	keyBlob.appendInlineStringSlice(allKeys)

	gregorianIndex, gregorianData, err := appendChunkedLocaleBlobs(gregLocales, localeIndex, func(e *blobEncoder, locale string) {
		encodeCalendar(e, dates[locale].Calendars[dateCLDRGregorianCalendar], keyIndex)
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
			appendDayPeriodRange(&dayPeriods, rule)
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

	return renderPayloadFiles("date",
		payloadBlob{name: "_dateKeyBlob", bytes: keyBlob.bytes(), flate: true},
		payloadBlob{name: "_dateGregorianIndexBlob", bytes: gregorianIndex},
		payloadBlob{name: "_dateGregorianBlob", bytes: gregorianData, chunked: true},
		payloadBlob{name: "_dateDayPeriodBlob", bytes: dayPeriods.bytes(), flate: true},
		payloadBlob{name: "_dateSupportedBlob", bytes: supported.bytes()},
		payloadBlob{name: "_dateCalendarBlob", bytes: calendars.bytes()},
	)
}

func collectDateMapKeys(dates extract.Dates, locales []string) []string {
	seen := make(map[string]struct{}, 256)
	for _, loc := range locales {
		cal := dates[loc].Calendars[dateCLDRGregorianCalendar]
		for k := range cal.AvailableFormats {
			seen[k] = struct{}{}
		}
		for skel, fields := range cal.IntervalFormats.BySkeleton {
			seen[skel] = struct{}{}
			for f := range fields {
				seen[f] = struct{}{}
			}
		}
		for k := range cal.AppendItems {
			seen[k] = struct{}{}
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

func encodeCalendar(e *blobEncoder, cal cldr.Calendar, keyIndex map[string]uint64) {
	for _, key := range calendarNameKeyOrder[:] {
		encodeCalendarNames(e, cal.Names[key])
	}
	encodeStyleSlots(e, cal.DateFormats)
	encodeStyleSlots(e, cal.TimeFormats)
	encodeStyleSlots(e, cal.DateTimeFormats)
	encodeStyleSlots(e, cal.DateTimeAtFormats)
	appendIndexedStringMap(e, cal.AvailableFormats, keyIndex)
	e.appendInlineString(cal.IntervalFormats.FallbackPattern)
	appendIndexedKeyMap(e, cal.IntervalFormats.BySkeleton, keyIndex, func(intervals map[string]string) {
		appendIndexedStringMap(e, intervals, keyIndex)
	})
	appendIndexedStringMap(e, cal.AppendItems, keyIndex)
}

func encodeStyleSlots(e *blobEncoder, values map[string]string) {
	for _, key := range dateStyleSlotOrder {
		e.appendInlineString(values[key])
	}
}

func encodeCalendarNames(e *blobEncoder, names cldr.CalendarNames) {
	e.appendInlineStringSlice(names.Eras)
	e.appendInlineStringSlice(names.Months)
	e.appendInlineStringSlice(names.Weekdays)
	e.appendInlineStringSlice(names.DayPeriods)
}

func appendDayPeriodRange(e *blobEncoder, rule cldr.DayPeriodRange) {
	e.appendUvarint(uint64(rule.From))
	e.appendUvarint(uint64(rule.To))
	e.appendInlineString(rule.Type)
}

var calendarNameKeyOrder = [...]cldr.CalendarNameKey{
	{Width: "wide", Context: "format"},
	{Width: "abbreviated", Context: "format"},
	{Width: "narrow", Context: "format"},
	{Width: "wide", Context: "stand-alone"},
	{Width: "abbreviated", Context: "stand-alone"},
	{Width: "narrow", Context: "stand-alone"},
}

func dateGregorianLocales(dates extract.Dates) []string {
	out := make([]string, 0, len(dates))
	for _, locale := range sortedLocaleKeys(dates) {
		if _, ok := dates[locale].Calendars[dateCLDRGregorianCalendar]; ok {
			out = append(out, locale)
		}
	}
	return out
}

func dateDayPeriodRuleSet(dates extract.Dates) map[string][]cldr.DayPeriodRange {
	out := make(map[string][]cldr.DayPeriodRange)
	for _, locale := range sortedLocaleKeys(dates) {
		maps.Copy(out, dates[locale].DayPeriodRules)
	}
	return out
}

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
