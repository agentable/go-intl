package codegen

import (
	"maps"
	"strings"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
)

// encodeDisplayNames renders the embedded payload for the displaynames domain
// with per-locale lazy tag tables, deduplicated byte records, parent-identical
// delta stripping on non-language kinds, and inline supported-locale strings.
func encodeDisplayNames(input RuntimeInput, table *StringTable) (payloadOutput, error) {
	data := input.DisplayNames
	locales := sortedLocaleKeys(data)

	langIndex, langData := appendDeduplicatedTagBlobs(locales, func(e *blobEncoder, tag string) {
		encodeLanguageDisplayNames(e, data[tag], table)
	})

	territoryIndex, territoryData := encodeStyledLocalesDelta(locales, data, table, func(d cldr.DisplayNames) cldr.StyledNames { return d.Territories })
	variantIndex, variantData := encodeStyledLocalesDelta(locales, data, table, func(d cldr.DisplayNames) cldr.StyledNames { return d.Variants })
	scriptIndex, scriptData := encodeStyledLocalesDelta(locales, data, table, func(d cldr.DisplayNames) cldr.StyledNames { return d.Scripts })
	calendarIndex, calendarData := encodeStyledLocalesDelta(locales, data, table, func(d cldr.DisplayNames) cldr.StyledNames { return d.Calendars })
	fieldIndex, fieldData := encodeStyledLocalesDelta(locales, data, table, func(d cldr.DisplayNames) cldr.StyledNames { return d.DateTimeFields })

	var supported blobEncoder
	supported.appendInlineStringSlice(locales)

	return renderPayloadFiles("displaynames", table, true,
		payloadBlob{name: "_dnLanguageIndexBlob", bytes: langIndex},
		payloadBlob{name: "_dnLanguageBlob", bytes: langData, flate: true},
		payloadBlob{name: "_dnTerritoryIndexBlob", bytes: territoryIndex},
		payloadBlob{name: "_dnTerritoryBlob", bytes: territoryData, flate: true},
		payloadBlob{name: "_dnScriptIndexBlob", bytes: scriptIndex},
		payloadBlob{name: "_dnScriptBlob", bytes: scriptData, flate: true},
		payloadBlob{name: "_dnVariantIndexBlob", bytes: variantIndex},
		payloadBlob{name: "_dnVariantBlob", bytes: variantData, flate: true},
		payloadBlob{name: "_dnCalendarIndexBlob", bytes: calendarIndex},
		payloadBlob{name: "_dnCalendarBlob", bytes: calendarData, flate: true},
		payloadBlob{name: "_dnDateTimeFieldIndexBlob", bytes: fieldIndex},
		payloadBlob{name: "_dnDateTimeFieldBlob", bytes: fieldData, flate: true},
		payloadBlob{name: "_dnSupportedBlob", bytes: supported.bytes()},
	)
}

func encodeStyledLocalesDelta(locales []string, data map[string]cldr.DisplayNames, table *StringTable, pick func(cldr.DisplayNames) cldr.StyledNames) ([]byte, []byte) {
	return appendDeduplicatedTagBlobs(locales, func(e *blobEncoder, tag string) {
		cur := pick(data[tag])
		if parentTag, ok := immediateParentIn(tag, data); ok {
			cur = stripParentIdenticalStyledNames(cur, pick(data[parentTag]))
		}
		encodeStyledNames(e, cur, table)
	})
}

func immediateParentIn(tag string, data map[string]cldr.DisplayNames) (string, bool) {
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

func encodeLanguageDisplayNames(e *blobEncoder, d cldr.DisplayNames, table *StringTable) {
	encodeStyledNames(e, d.Languages, table)
	e.appendStringRef(table.Add(d.LocalePattern))
	e.appendStringRef(table.Add(d.LocaleSeparator))
}

func encodeStyledNames(e *blobEncoder, s cldr.StyledNames, table *StringTable) {
	e.appendStringRefMap(s.Long, table)
	e.appendStringRefMap(s.Short, table)
	e.appendStringRefMap(s.Narrow, table)
}
