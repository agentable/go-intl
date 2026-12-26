// Hand-written decode layer for the list domain. Each locale decodes lazily
// into a fixed [3][3]ListPattern matrix (zero nested maps, zero flate).

package list

import (
	"github.com/agentable/go-intl/internal/cldr/codec"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
)

// Locale is the borrowed locale handle.
type Locale = cldrlocale.Locale

// ListPattern holds the four list-join patterns for one (locale, type, style)
// combination.
type ListPattern struct{ Pair, Start, Middle, End string }

type localeListMatrix [3][3]ListPattern

var (
	patternsByLocale = codec.NewLazySpanLocaleTable[Locale, localeListMatrix](
		_listIndexBlob,
		_listPatternBlob,
		decodeLocaleListMatrix,
	)
	supported = codec.NewLazyInlineStrings(_listSupportedBlob)
)

func decodeLocaleListMatrix(r *codec.Reader) localeListMatrix {
	mask := uint16(r.Uvarint())
	var out localeListMatrix
	for ti := range 3 {
		for si := range 3 {
			if mask&(1<<(ti*3+si)) != 0 {
				out[ti][si] = ListPattern{
					Pair:   r.InlineString(),
					Start:  r.InlineString(),
					Middle: r.InlineString(),
					End:    r.InlineString(),
				}
			}
		}
	}
	return out
}
