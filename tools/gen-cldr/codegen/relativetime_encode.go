package codegen

import (
	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
)

// encodeRelativeTime renders the embedded payload for the relativetime domain
// with per-locale deduplicated indexing and inline supported-locale strings.
func encodeRelativeTime(input RuntimeInput, table *StringTable) (payloadOutput, error) {
	data := input.RelativeTime
	localeIndex := localeIndexMap(input.Locales)

	locales := sortedLocaleKeys(data)
	index, fields, err := appendDeduplicatedLocaleBlobs(locales, localeIndex, func(e *blobEncoder, locale string) {
		encodeRelativeTimeFields(e, data[locale], table)
	})
	if err != nil {
		return payloadOutput{}, err
	}

	var supported blobEncoder
	supported.appendInlineStringSlice(locales)

	return renderPayloadFiles("relativetime", table, true,
		payloadBlob{name: "_relativeTimeIndexBlob", bytes: index},
		payloadBlob{name: "_relativeTimeFieldBlob", bytes: fields, flate: true},
		payloadBlob{name: "_relativeTimeSupportedBlob", bytes: supported.bytes()},
	)
}

func encodeRelativeTimeFields(e *blobEncoder, values cldr.RelativeTimeFields, table *StringTable) {
	appendStringRefKeyMap(e, values, table, func(styles map[string]cldr.RelativeTimeField) {
		appendStringRefKeyMap(e, styles, table, func(field cldr.RelativeTimeField) {
			appendRelativeTimeField(e, field, table)
		})
	})
}

func appendRelativeTimeField(e *blobEncoder, field cldr.RelativeTimeField, table *StringTable) {
	e.appendStringRefMap(field.Future, table)
	e.appendStringRefMap(field.Past, table)
	e.appendStringRefMap(field.Relative, table)
}
