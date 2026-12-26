package codegen

import (
	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
)

var (
	listTypeOrder  = [...]string{"conjunction", "disjunction", "unit"}
	listStyleOrder = [...]string{"long", "short", "narrow"}
)

// encodeList renders the uncompressed inline-string payload for the list domain
// so standalone listformat binaries avoid linking compress/flate.
func encodeList(input RuntimeInput) (payloadOutput, error) {
	data := input.ListPatterns
	localeIndex := localeIndexMap(input.Locales)

	locales := sortedLocaleKeys(data)
	index, patterns, err := appendDeduplicatedLocaleBlobs(locales, localeIndex, func(e *blobEncoder, locale string) {
		encodeListPatterns(e, data[locale])
	})
	if err != nil {
		return payloadOutput{}, err
	}

	var supported blobEncoder
	supported.appendInlineStringSlice(locales)

	return renderPayloadFiles("list",
		payloadBlob{name: "_listIndexBlob", bytes: index},
		payloadBlob{name: "_listPatternBlob", bytes: patterns},
		payloadBlob{name: "_listSupportedBlob", bytes: supported.bytes()},
	)
}

func encodeListPatterns(e *blobEncoder, values cldr.ListPatterns) {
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
				appendListPattern(e, styles[style])
			}
		}
	}
}

func appendListPattern(e *blobEncoder, pattern cldr.ListPattern) {
	e.appendInlineString(pattern.Pair)
	e.appendInlineString(pattern.Start)
	e.appendInlineString(pattern.Middle)
	e.appendInlineString(pattern.End)
}
