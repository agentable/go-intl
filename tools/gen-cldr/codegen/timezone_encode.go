package codegen

import (
	"cmp"
	"maps"
	"slices"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
	"github.com/agentable/go-intl/tools/gen-cldr/extract"
)

// encodeTimezone renders the embedded payload for the timezone domain.
// Per-locale display names are stored in chunked inline-string flate blocks
// with delta-indexed shared keys, per-map parent-identical delta stripping,
// and 6-bit field presence masks.
func encodeTimezone(input RuntimeInput) (payloadOutput, error) {
	data := input.Metazones
	// Generic location fallback needs just one localized string per zone.
	data.ExemplarCities = timeZoneLocations(input)
	localeIndex := localeIndexMap(input.Locales)

	allKeys := collectTimeZoneKeys(data)
	keyIndex := keyIndexMap(allKeys)
	var keyBlob blobEncoder
	keyBlob.appendInlineStringSlice(allKeys)

	periods := encodeMetazonePeriods(data)
	namesIndex, namesData, err := encodeMetazoneNames(data, localeIndex, keyIndex)
	if err != nil {
		return payloadOutput{}, err
	}
	formats, err := encodeTimeZoneFormats(data, localeIndex)
	if err != nil {
		return payloadOutput{}, err
	}

	var displayKeys blobEncoder
	displayKeys.appendInlineStringMap(input.TimeZoneDisplayKeys)
	return renderPayloadFiles("timezone",
		payloadBlob{name: "_tzKeyBlob", bytes: keyBlob.bytes(), flate: true},
		payloadBlob{name: "_tzDisplayKeyBlob", bytes: displayKeys.bytes()},
		payloadBlob{name: "_tzMetazonePeriodBlob", bytes: periods.bytes(), flate: true},
		payloadBlob{name: "_tzNamesIndexBlob", bytes: namesIndex},
		payloadBlob{name: "_tzNamesBlob", bytes: namesData, chunked: true},
		payloadBlob{name: "_tzFormatsBlob", bytes: formats.bytes()},
	)
}

// timeZoneLocations prefers the territory only when its sole primary zone
// belongs to no other territory. Keep the CLDR city if translation is missing.
func timeZoneLocations(input RuntimeInput) map[string]map[string]string {
	regions := make(map[string]string)
	for _, region := range input.TimeZoneRegions {
		for _, zone := range region.Zones {
			key := cmp.Or(input.TimeZoneDisplayKeys[zone], zone)
			if _, seen := regions[key]; seen || len(region.Zones) != 1 {
				regions[key] = ""
			} else {
				regions[key] = region.Code
			}
		}
	}

	locations := make(map[string]map[string]string)
	maps.Copy(locations, input.Metazones.ExemplarCities)
	for tag := range input.Metazones.Formats {
		territories := input.DisplayNames[tag].Territories.Long
		names := make(map[string]string)
		maps.Copy(names, locations[tag])
		for zone, region := range regions {
			if name := territories[region]; name != "" {
				names[zone] = name
			}
		}
		locations[tag] = names
	}
	return locations
}

func collectTimeZoneKeys(data extract.Metazones) []string {
	seen := make(map[string]struct{}, 700)
	for _, m := range data.Names {
		for k := range m {
			seen[k] = struct{}{}
		}
	}
	for _, m := range data.ZoneNames {
		for k := range m {
			seen[k] = struct{}{}
		}
	}
	for _, m := range data.ExemplarCities {
		for k := range m {
			seen[k] = struct{}{}
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

func encodeMetazonePeriods(data extract.Metazones) blobEncoder {
	var e blobEncoder
	appendInlineStringKeyMap(&e, data.ZoneToMetazones, func(periods []cldr.MetazonePeriod) {
		appendCountedSlice(&e, periods, func(period cldr.MetazonePeriod) {
			// An empty metazone is reserved for the rare explicit offset pair.
			if period.StandardOffsetMs != period.DaylightOffsetMs {
				e.appendInlineString("")
				e.appendZigzag(period.StandardOffsetMs)
				e.appendZigzag(period.DaylightOffsetMs)
			}
			e.appendInlineString(period.Metazone)
			e.appendZigzag(period.Start)
			e.appendZigzag(period.End)
		})
	})
	return e
}

func encodeMetazoneNames(data extract.Metazones, localeIndex, keyIndex map[string]uint64) ([]byte, []byte, error) {
	locales := metazoneNameLocales(data)
	localeSet := make(map[string]struct{}, len(locales))
	for _, l := range locales {
		localeSet[l] = struct{}{}
	}
	return appendChunkedLocaleBlobs(locales, localeIndex, func(e *blobEncoder, locale string) {
		mz := data.Names[locale]
		zn := data.ZoneNames[locale]
		cities := data.ExemplarCities[locale]
		var parentFlags uint8
		var parentIdx uint64
		if parentTag, ok := immediateParentIn(locale, localeSet); ok {
			if pidx, ok := localeIndex[parentTag]; ok {
				pmz := data.Names[parentTag]
				pzn := data.ZoneNames[parentTag]
				pcities := data.ExemplarCities[parentTag]
				if mapIsSuperset(mz, pmz) {
					parentFlags |= 1 << 0
					mz = stripParentIdenticalMap(mz, pmz)
				}
				if mapIsSuperset(zn, pzn) {
					parentFlags |= 1 << 1
					zn = stripParentIdenticalMap(zn, pzn)
				}
				if mapIsSuperset(cities, pcities) {
					parentFlags |= 1 << 2
					cities = stripParentIdenticalMap(cities, pcities)
				}
				if parentFlags != 0 {
					parentIdx = pidx
				}
			}
		}
		e.buf = append(e.buf, parentFlags)
		if parentFlags != 0 {
			e.appendUvarint(parentIdx)
		}
		encodeMetazoneNameMap(e, mz, keyIndex)
		encodeMetazoneNameMap(e, zn, keyIndex)
		appendIndexedStringMap(e, cities, keyIndex)
	})
}

func mapIsSuperset[V any](child, parent map[string]V) bool {
	for k := range parent {
		if _, ok := child[k]; !ok {
			return false
		}
	}
	return true
}

func stripParentIdenticalMap[V comparable](child, parent map[string]V) map[string]V {
	var out map[string]V
	for k, v := range child {
		if pv, ok := parent[k]; ok && pv == v {
			continue
		}
		if out == nil {
			out = make(map[string]V)
		}
		out[k] = v
	}
	return out
}

func encodeMetazoneNameMap(e *blobEncoder, values map[string]cldr.MetazoneNames, keyIndex map[string]uint64) {
	appendIndexedKeyMap(e, values, keyIndex, func(names cldr.MetazoneNames) {
		appendMetazoneNames(e, names)
	})
}

func appendMetazoneNames(e *blobEncoder, names cldr.MetazoneNames) {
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
			e.appendInlineString(v)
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
