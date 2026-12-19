// Hand-written decode layer for the list domain. Each locale decodes lazily
// into a fixed [3][3]ListPattern matrix (zero nested maps).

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

func rawListData() string { return _listPatternBlob }
func rawListPool() string { return _data }

var (
	patternsByLocale = codec.NewLazyLocaleTable[Locale, localeListMatrix](
		_listIndexBlob,
		rawListData,
		rawListPool,
		decodeLocaleListMatrix,
	)
	supported = codec.NewLazyInlineStrings(_listSupportedBlob)
)

func decodeLocaleListMatrix(r *codec.Reader, pool string) localeListMatrix {
	mask := uint16(r.Uvarint())
	var out localeListMatrix
	for ti := range 3 {
		for si := range 3 {
			if mask&(1<<(ti*3+si)) != 0 {
				out[ti][si] = ListPattern{
					Pair:   r.StringRef(pool),
					Start:  r.StringRef(pool),
					Middle: r.StringRef(pool),
					End:    r.StringRef(pool),
				}
			}
		}
	}
	return out
}
