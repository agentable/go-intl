package codegen

import (
	"maps"
	"slices"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
	"github.com/agentable/go-intl/tools/gen-cldr/extract"
)

// encodeTimezone renders the embedded payload for the timezone domain.
// Per-locale display names are indexed with deduplication and 6-bit field
// presence masks. Display keys and GMT/offset formats store strings inline so
// GMTOffsetName never inflates the large timezone string pool or names blob.
func encodeTimezone(input RuntimeInput, table *StringTable) (payloadOutput, error) {
	data := input.Metazones
	localeIndex := localeIndexMap(input.Locales)

	periods := encodeMetazonePeriods(data, table)
	namesIndex, namesData, err := encodeMetazoneNames(data, localeIndex, table)
	if err != nil {
		return payloadOutput{}, err
	}
	formats, err := encodeTimeZoneFormats(data, localeIndex)
	if err != nil {
		return payloadOutput{}, err
	}

	var displayKeys blobEncoder
	displayKeys.appendInlineStringMap(input.TimeZoneDisplayKeys)
	return renderPayloadFiles("timezone", table, true,
		payloadBlob{name: "_tzDisplayKeyBlob", bytes: displayKeys.bytes()},
		payloadBlob{name: "_tzMetazonePeriodBlob", bytes: periods.bytes(), flate: true},
		payloadBlob{name: "_tzNamesIndexBlob", bytes: namesIndex},
		payloadBlob{name: "_tzNamesBlob", bytes: namesData, flate: true},
		payloadBlob{name: "_tzFormatsBlob", bytes: formats.bytes()},
	)
}

func encodeMetazonePeriods(data extract.Metazones, table *StringTable) blobEncoder {
	var e blobEncoder
	appendStringRefKeyMap(&e, data.ZoneToMetazones, table, func(periods []cldr.MetazonePeriod) {
		appendCountedSlice(&e, periods, func(period cldr.MetazonePeriod) {
			e.appendStringRef(table.Add(period.Metazone))
			e.appendZigzag(period.Start)
			e.appendZigzag(period.End)
		})
	})
	return e
}

func encodeMetazoneNames(data extract.Metazones, localeIndex map[string]uint64, table *StringTable) ([]byte, []byte, error) {
	locales := metazoneNameLocales(data)
	return appendDeduplicatedLocaleBlobs(locales, localeIndex, func(e *blobEncoder, locale string) {
		encodeMetazoneNameMap(e, data.Names[locale], table)
		encodeMetazoneNameMap(e, data.ZoneNames[locale], table)
		e.appendStringRefMap(data.ExemplarCities[locale], table)
	})
}

func encodeMetazoneNameMap(e *blobEncoder, values map[string]cldr.MetazoneNames, table *StringTable) {
	appendStringRefKeyMap(e, values, table, func(names cldr.MetazoneNames) {
		appendMetazoneNames(e, names, table)
	})
}

func appendMetazoneNames(e *blobEncoder, names cldr.MetazoneNames, table *StringTable) {
	fields := [6]string{
		names.LongGeneric,
		names.LongStandard,
		names.LongDaylight,
		names.ShortGeneric,
		names.ShortStandard,
		names.ShortDaylight,
	}
	var mask uint8
	for i, v := range fields {
		if v != "" {
			mask |= 1 << i
		}
	}
	e.buf = append(e.buf, mask)
	for i, v := range fields {
		if mask&(1<<i) != 0 {
			e.appendStringRef(table.Add(v))
		}
	}
}

func encodeTimeZoneFormats(data extract.Metazones, localeIndex map[string]uint64) (blobEncoder, error) {
	var e blobEncoder
	locales := slices.Sorted(maps.Keys(data.Formats))
	if err := e.appendLocaleDeltaRecords(locales, localeIndex, func(locale string) {
		formats := data.Formats[locale]
		e.appendInlineString(formats.GMTFormat)
		e.appendInlineString(formats.GMTZeroFormat)
		e.appendInlineString(formats.HourFormat)
		e.appendInlineString(formats.RegionFormat)
	}); err != nil {
		return blobEncoder{}, err
	}
	return e, nil
}

func metazoneNameLocales(data extract.Metazones) []string {
	seen := map[string]bool{}
	for locale := range data.Names {
		seen[locale] = true
	}
	for locale := range data.ZoneNames {
		seen[locale] = true
	}
	for locale := range data.ExemplarCities {
		seen[locale] = true
	}
	return slices.Sorted(maps.Keys(seen))
}
