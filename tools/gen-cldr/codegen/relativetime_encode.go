package codegen

import (
	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
)

// encodeRelativeTime renders the chunked inline-string payload for relativetime.
func encodeRelativeTime(input RuntimeInput) (payloadOutput, error) {
	data := input.RelativeTime
	localeIndex := localeIndexMap(input.Locales)

	locales := sortedLocaleKeys(data)
	index, fields, err := appendChunkedLocaleBlobs(locales, localeIndex, func(e *blobEncoder, locale string) {
		encodeRelativeTimeFields(e, data[locale])
	})
	if err != nil {
		return payloadOutput{}, err
	}

	var supported blobEncoder
	supported.appendInlineStringSlice(locales)

	return renderPayloadFiles("relativetime",
		payloadBlob{name: "_relativeTimeIndexBlob", bytes: index},
		payloadBlob{name: "_relativeTimeFieldBlob", bytes: fields, chunked: true},
		payloadBlob{name: "_relativeTimeSupportedBlob", bytes: supported.bytes()},
	)
}

func encodeRelativeTimeFields(e *blobEncoder, values cldr.RelativeTimeFields) {
	appendInlineStringKeyMap(e, values, func(styles map[string]cldr.RelativeTimeField) {
		appendInlineStringKeyMap(e, styles, func(field cldr.RelativeTimeField) {
			appendRelativeTimeField(e, field)
		})
	})
}

func appendRelativeTimeField(e *blobEncoder, field cldr.RelativeTimeField) {
	e.appendInlineStringMap(field.Future)
	e.appendInlineStringMap(field.Past)
	e.appendInlineStringMap(field.Relative)
}
