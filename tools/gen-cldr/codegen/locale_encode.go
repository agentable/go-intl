package codegen

import (
	"maps"
	"slices"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
	"github.com/agentable/go-intl/tools/gen-cldr/extract"
)

// encodeLocaleKernel renders the const-only payload for the locale kernel
// package (cldrlocale). Unlike the leaf domains, the kernel keeps the package
// name cldrlocale that every formatter borrows the Locale handle from, so the
// payload uses that package clause rather than the directory-derived name.
//
// It emits a private _data string table plus the kernel blobs, each prefixed by
// its record count:
//
//   - _localeBlob:        the available locale tags in sorted order (Locale index
//     = position, "und" pinned at 0). The decoder rebuilds availableLocaleTags
//     and localeIndex from it.
//   - _maximizeBlob:      likely-subtags maximize rows, sorted by key, each a
//     (key, lang, script, region) StringRef quad for binary search.
//   - _directionBlob:     known script directions, sorted by script, each a
//     (script, rtl) pair. UNKNOWN and missing source values are absent.
//   - _numberingBlob:     the non-latn default-numbering-system overrides as a
//     sorted (localeDelta, system) stream; the decoder defaults every other
//     locale to "latn".
//   - _hourCycleBlob:     per-region hour-cycle preference lists.
//   - _weekBlob:          per-region week data (first/weekendStart/weekendEnd
//     weekday ordinals plus minimal-days-in-first-week).
//   - _calendarBlob:      per-region calendar preference lists.
//
// The kernel _data holds only the kernel's own strings — locale tags, subtag
// triples, regions, numbering systems, and preference values — dissolving the
// formerly shared global string table.
func encodeLocaleKernel(input RuntimeInput, table *StringTable) (payloadOutput, error) {
	localeIndex := localeIndexMap(input.Locales)

	var locales blobEncoder
	locales.appendInlineStringSlice(input.Locales.Tags)

	var maximize blobEncoder
	maxKeys := slices.Sorted(maps.Keys(input.LikelySubtags.Maximize))
	appendCountedSlice(&maximize, maxKeys, func(key string) {
		triple := input.LikelySubtags.Maximize[key]
		maximize.appendStringRef(table.Add(key))
		appendSubtagTriple(&maximize, table, triple)
	})

	var direction blobEncoder
	directionScripts := slices.Sorted(maps.Keys(input.ScriptDirections))
	appendCountedSlice(&direction, directionScripts, func(script string) {
		direction.appendInlineString(script)
		if input.ScriptDirections[script] {
			direction.appendUvarint(1)
		} else {
			direction.appendUvarint(0)
		}
	})

	var numbering blobEncoder
	numberingLocales := localeNumberingOverrideLocales(input.Numbers)
	if err := numbering.appendLocaleDeltaRecords(numberingLocales, localeIndex, func(locale string) {
		numbering.appendInlineString(input.Numbers[locale].DefaultNumberingSystem)
	}); err != nil {
		return payloadOutput{}, err
	}

	var hourCycle blobEncoder
	appendInlineStringKeyMap(&hourCycle, input.Preferences.HourCycle, func(values []string) {
		hourCycle.appendInlineStringSlice(values)
	})

	var week blobEncoder
	appendInlineStringKeyMap(&week, input.Preferences.Week, func(w cldr.WeekData) {
		week.appendUvarint(weekdayOrdinal(w.FirstDay))
		week.appendUvarint(weekdayOrdinal(w.WeekendStart))
		week.appendUvarint(weekdayOrdinal(w.WeekendEnd))
		week.appendUvarint(uint64(w.MinDays))
	})

	var calendar blobEncoder
	appendInlineStringKeyMap(&calendar, input.Preferences.Calendar, func(values []string) {
		calendar.appendInlineStringSlice(values)
	})

	return renderPayloadFiles("cldrlocale", table, false,
		payloadBlob{name: "_localeBlob", bytes: locales.bytes()},
		payloadBlob{name: "_maximizeBlob", bytes: maximize.bytes()},
		payloadBlob{name: "_directionBlob", bytes: direction.bytes()},
		payloadBlob{name: "_numberingBlob", bytes: numbering.bytes()},
		payloadBlob{name: "_hourCycleBlob", bytes: hourCycle.bytes()},
		payloadBlob{name: "_weekBlob", bytes: week.bytes()},
		payloadBlob{name: "_calendarBlob", bytes: calendar.bytes()},
	)
}

func appendSubtagTriple(e *blobEncoder, table *StringTable, triple extract.SubtagTriple) {
	e.appendStringRef(table.Add(triple.Lang))
	e.appendStringRef(table.Add(triple.Script))
	e.appendStringRef(table.Add(triple.Region))
}

// localeNumberingOverrideLocales returns the locales whose default numbering
// system is not "latn". Locale-index lookup and ordering belong to
// appendLocaleDeltaRecords.
func localeNumberingOverrideLocales(numbers extract.Numbers) []string {
	var locales []string
	for _, locale := range sortedLocaleKeys(numbers) {
		ns := numbers[locale].DefaultNumberingSystem
		if ns == "" || ns == "latn" {
			continue
		}
		locales = append(locales, locale)
	}
	return locales
}

// weekdayOrdinal maps a CLDR weekday abbreviation to the time.Weekday ordinal
// (Sunday = 0 .. Saturday = 6). An unknown value defaults to Sunday, matching
// the locale preference accessor fallback.
func weekdayOrdinal(day string) uint64 {
	idx := slices.Index(weekdayOrder[:], day)
	if idx < 0 {
		return 0
	}
	return uint64(idx)
}

var weekdayOrder = [...]string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}
