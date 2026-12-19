package codegen

import (
	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
)

var (
	listTypeOrder  = [...]string{"conjunction", "disjunction", "unit"}
	listStyleOrder = [...]string{"long", "short", "narrow"}
)

// encodeList renders the uncompressed embedded payload for the list domain with
// per-locale deduplicated fixed [3][3] matrices and inline supported locales.
// Keeping list uncompressed avoids pulling compress/flate into standalone
// listformat binaries where flate code exceeds the 12 KB raw payload.
func encodeList(input RuntimeInput, table *StringTable) (payloadOutput, error) {
	data := input.ListPatterns
	localeIndex := localeIndexMap(input.Locales)

	locales := sortedLocaleKeys(data)
	index, patterns, err := appendDeduplicatedLocaleBlobs(locales, localeIndex, func(e *blobEncoder, locale string) {
		encodeListPatterns(e, data[locale], table)
	})
	if err != nil {
		return payloadOutput{}, err
	}

	var supported blobEncoder
	supported.appendInlineStringSlice(locales)

	return renderPayloadFiles("list", table, false,
		payloadBlob{name: "_listIndexBlob", bytes: index},
		payloadBlob{name: "_listPatternBlob", bytes: patterns},
		payloadBlob{name: "_listSupportedBlob", bytes: supported.bytes()},
	)
}

func encodeListPatterns(e *blobEncoder, values cldr.ListPatterns, table *StringTable) {
	var mask uint16
	for ti, typ := range listTypeOrder {
		styles := values[typ]
		for si, style := range listStyleOrder {
			if _, ok := styles[style]; ok {
				mask |= 1 << (ti*len(listStyleOrder) + si)
			}
		}
	}
	e.appendUvarint(uint64(mask))
	for ti, typ := range listTypeOrder {
		styles := values[typ]
		for si, style := range listStyleOrder {
			if mask&(1<<(ti*len(listStyleOrder)+si)) != 0 {
				appendListPattern(e, styles[style], table)
			}
		}
	}
}

func appendListPattern(e *blobEncoder, pattern cldr.ListPattern, table *StringTable) {
	e.appendStringRef(table.Add(pattern.Pair))
	e.appendStringRef(table.Add(pattern.Start))
	e.appendStringRef(table.Add(pattern.Middle))
	e.appendStringRef(table.Add(pattern.End))
}
