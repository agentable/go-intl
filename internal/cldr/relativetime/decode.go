// Hand-written decode layer for the relativetime domain. Each locale decodes
// lazily on first access via codec.LazyLocaleTable.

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
	fieldsByLocale = codec.NewLazyLocaleTable[Locale, RelativeTimeFields](
		_relativeTimeIndexBlob,
		_relativeTimeFieldBlob.Get,
		_data.Get,
		decodeFields,
	)
	supported = codec.NewLazyInlineStrings(_relativeTimeSupportedBlob)
)

func decodeFields(r *codec.Reader, pool string) RelativeTimeFields {
	return codec.StringRefKeyMap[map[string]RelativeTimeField](r, pool, func(r *codec.Reader) map[string]RelativeTimeField {
		return codec.StringRefKeyMap[RelativeTimeField](r, pool, func(r *codec.Reader) RelativeTimeField {
			return RelativeTimeField{
				Future:   r.StringRefMap(pool),
				Past:     r.StringRefMap(pool),
				Relative: r.StringRefMap(pool),
			}
		})
	})
}
