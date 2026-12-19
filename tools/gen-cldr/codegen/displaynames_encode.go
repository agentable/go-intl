package codegen

import (
	"maps"
	"slices"
	"strings"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
)

// encodeDisplayNames renders the embedded payload for the displaynames domain
// with per-locale lazy chunked tag tables, deduplicated byte records, inline
// strings (eliminating the monolithic _data pool), parent-identical delta
// stripping on all six kinds, and inline supported-locale strings.
func encodeDisplayNames(input RuntimeInput, _ *StringTable) (payloadOutput, error) {
	data := input.DisplayNames
	locales := sortedLocaleKeys(data)
	allKeys := collectDisplayNameKeys(data)
	keyIndex := keyIndexMap(allKeys)

	var keyBlob blobEncoder
	keyBlob.appendInlineStringSlice(allKeys)

	langIndex, langData, err := appendChunkedTagBlobs(locales, func(e *blobEncoder, tag string) {
		cur := data[tag]
		langs := cur.Languages
		if parentTag, ok := immediateParentIn(tag, data); ok && styledNamesIsSuperset(langs, data[parentTag].Languages) {
			langs = stripParentIdenticalStyledNames(langs, data[parentTag].Languages)
		}
		encodeIndexedStyledNames(e, langs, keyIndex)
		e.appendInlineString(cur.LocalePattern)
		e.appendInlineString(cur.LocaleSeparator)
	})
	if err != nil {
		return payloadOutput{}, err
	}

	territoryIndex, territoryData, err := encodeStyledLocalesDelta(locales, data, keyIndex, func(d cldr.DisplayNames) cldr.StyledNames { return d.Territories })
	if err != nil {
		return payloadOutput{}, err
	}
	variantIndex, variantData, err := encodeStyledLocalesDelta(locales, data, keyIndex, func(d cldr.DisplayNames) cldr.StyledNames { return d.Variants })
	if err != nil {
		return payloadOutput{}, err
	}
	scriptIndex, scriptData, err := encodeStyledLocalesDelta(locales, data, keyIndex, func(d cldr.DisplayNames) cldr.StyledNames { return d.Scripts })
	if err != nil {
		return payloadOutput{}, err
	}
	calendarIndex, calendarData, err := encodeStyledLocalesDelta(locales, data, keyIndex, func(d cldr.DisplayNames) cldr.StyledNames { return d.Calendars })
	if err != nil {
		return payloadOutput{}, err
	}
	fieldIndex, fieldData, err := encodeStyledLocalesDelta(locales, data, keyIndex, func(d cldr.DisplayNames) cldr.StyledNames { return d.DateTimeFields })
	if err != nil {
		return payloadOutput{}, err
	}

	var supported blobEncoder
	supported.appendInlineStringSlice(locales)

	return renderPayloadFiles("displaynames", nil, false,
		payloadBlob{name: "_dnKeyBlob", bytes: keyBlob.bytes(), flate: true},
		payloadBlob{name: "_dnLanguageIndexBlob", bytes: langIndex},
		payloadBlob{name: "_dnLanguageBlob", bytes: langData, chunked: true},
		payloadBlob{name: "_dnTerritoryIndexBlob", bytes: territoryIndex},
		payloadBlob{name: "_dnTerritoryBlob", bytes: territoryData, chunked: true},
		payloadBlob{name: "_dnScriptIndexBlob", bytes: scriptIndex},
		payloadBlob{name: "_dnScriptBlob", bytes: scriptData, chunked: true},
		payloadBlob{name: "_dnVariantIndexBlob", bytes: variantIndex},
		payloadBlob{name: "_dnVariantBlob", bytes: variantData, chunked: true},
		payloadBlob{name: "_dnCalendarIndexBlob", bytes: calendarIndex},
		payloadBlob{name: "_dnCalendarBlob", bytes: calendarData, chunked: true},
		payloadBlob{name: "_dnDateTimeFieldIndexBlob", bytes: fieldIndex},
		payloadBlob{name: "_dnDateTimeFieldBlob", bytes: fieldData, chunked: true},
		payloadBlob{name: "_dnSupportedBlob", bytes: supported.bytes()},
	)
}

func collectDisplayNameKeys(data map[string]cldr.DisplayNames) []string {
	seen := make(map[string]struct{}, 1500)
	addStyled := func(s cldr.StyledNames) {
		for k := range s.Long {
			seen[k] = struct{}{}
		}
		for k := range s.Short {
			seen[k] = struct{}{}
		}
		for k := range s.Narrow {
			seen[k] = struct{}{}
		}
	}
	for _, d := range data {
		addStyled(d.Languages)
		addStyled(d.Territories)
		addStyled(d.Variants)
		addStyled(d.Scripts)
		addStyled(d.Calendars)
		addStyled(d.DateTimeFields)
	}
	return slices.Sorted(maps.Keys(seen))
}

func encodeStyledLocalesDelta(locales []string, data map[string]cldr.DisplayNames, keyIndex map[string]uint64, pick func(cldr.DisplayNames) cldr.StyledNames) ([]byte, []byte, error) {
	return appendChunkedTagBlobs(locales, func(e *blobEncoder, tag string) {
		cur := pick(data[tag])
		if parentTag, ok := immediateParentIn(tag, data); ok {
			cur = stripParentIdenticalStyledNames(cur, pick(data[parentTag]))
		}
		encodeIndexedStyledNames(e, cur, keyIndex)
	})
}

func styledNamesIsSuperset(child, parent cldr.StyledNames) bool {
	for code := range parent.Long {
		if _, ok := child.Long[code]; !ok {
			if _, ok := child.Short[code]; !ok {
				if _, ok := child.Narrow[code]; !ok {
					return false
				}
			}
		}
	}
	for code := range parent.Short {
		if _, ok := child.Short[code]; !ok {
			if _, ok := child.Long[code]; !ok {
				if _, ok := child.Narrow[code]; !ok {
					return false
				}
			}
		}
	}
	for code := range parent.Narrow {
		if _, ok := child.Narrow[code]; !ok {
			if _, ok := child.Short[code]; !ok {
				if _, ok := child.Long[code]; !ok {
					return false
				}
			}
		}
	}
	return true
}

func immediateParentIn[V any](tag string, data map[string]V) (string, bool) {
	for {
		parent, _, found := strings.CutLast(tag, "-")
		if !found {
			return "", false
		}
		if _, ok := data[parent]; ok {
			return parent, true
		}
		tag = parent
	}
}

// stripParentIdenticalStyledNames removes a code from child only when all three
// style slots (long, short, narrow) match parent identically, preserving
// intra-locale narrow->short->long fallback semantics losslessly.
func stripParentIdenticalStyledNames(child, parent cldr.StyledNames) cldr.StyledNames {
	codes := make(map[string]struct{}, len(child.Long))
	for k := range child.Long {
		codes[k] = struct{}{}
	}
	for k := range child.Short {
		codes[k] = struct{}{}
	}
	for k := range child.Narrow {
		codes[k] = struct{}{}
	}
	var out cldr.StyledNames
	for code := range codes {
		cl, hasCL := child.Long[code]
		cs, hasCS := child.Short[code]
		cn, hasCN := child.Narrow[code]
		pl, hasPL := parent.Long[code]
		ps, hasPS := parent.Short[code]
		pn, hasPN := parent.Narrow[code]
		if hasCL == hasPL && cl == pl && hasCS == hasPS && cs == ps && hasCN == hasPN && cn == pn {
			continue
		}
		if hasCL {
			if out.Long == nil {
				out.Long = make(map[string]string)
			}
			out.Long[code] = cl
		}
		if hasCS {
			if out.Short == nil {
				out.Short = make(map[string]string)
			}
			out.Short[code] = cs
		}
		if hasCN {
			if out.Narrow == nil {
				out.Narrow = make(map[string]string)
			}
			out.Narrow[code] = cn
		}
	}
	if len(out.Long) == len(child.Long) && len(out.Short) == len(child.Short) && len(out.Narrow) == len(child.Narrow) &&
		maps.Equal(out.Long, child.Long) && maps.Equal(out.Short, child.Short) && maps.Equal(out.Narrow, child.Narrow) {
		return child
	}
	return out
}

func encodeIndexedStyledNames(e *blobEncoder, s cldr.StyledNames, keyIndex map[string]uint64) {
	appendIndexedStringMap(e, s.Long, keyIndex)
	appendIndexedStringMap(e, s.Short, keyIndex)
	appendIndexedStringMap(e, s.Narrow, keyIndex)
}
