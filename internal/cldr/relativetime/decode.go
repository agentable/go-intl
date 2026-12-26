// Hand-written decode layer for the relativetime domain. Each locale decodes
// lazily from chunked inline-string blocks.

package relativetime

import (
	"github.com/agentable/go-intl/internal/cldr/codec"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
)

// Locale is the borrowed locale handle.
type Locale = cldrlocale.Locale

// RelativeTimeField holds the future, past, and relative pattern maps for one
// (unit, style) combination.
type RelativeTimeField struct{ Future, Past, Relative map[string]string }

// RelativeTimeFields maps unit -> style -> RelativeTimeField.
type RelativeTimeFields map[string]map[string]RelativeTimeField

var (
	fieldsByLocale = codec.NewLazyChunkedLocaleTable[Locale, RelativeTimeFields](
		_relativeTimeIndexBlob,
		_relativeTimeFieldBlob.Chunk,
		decodeFields,
	)
	supported = codec.NewLazyInlineStrings(_relativeTimeSupportedBlob)
)

func decodeFields(r *codec.Reader) RelativeTimeFields {
	return codec.InlineStringKeyMap[map[string]RelativeTimeField](r, func(r *codec.Reader) map[string]RelativeTimeField {
		return codec.InlineStringKeyMap[RelativeTimeField](r, func(r *codec.Reader) RelativeTimeField {
			return RelativeTimeField{
				Future:   r.InlineStringMap(),
				Past:     r.InlineStringMap(),
				Relative: r.InlineStringMap(),
			}
		})
	})
}
