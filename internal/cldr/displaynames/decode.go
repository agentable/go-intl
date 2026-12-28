// Hand-written decode layer for the displaynames domain. Each display-name kind
// decodes lazily per locale tag via codec.LazyTagTable.

package displaynames

import (
	"sync"

	"github.com/agentable/go-intl/internal/cldr/codec"
)

type styledNames struct{ long, short, narrow map[string]string }

type languageRecord struct {
	display         styledNames
	localePattern   string
	localeSeparator string
}

var (
	sharedKeys = sync.OnceValue(func() []string {
		r := codec.NewReader(_dnKeyBlob.Get())
		return r.InlineStringSlice()
	})

	parentByLocale = sync.OnceValue(func() map[string]string {
		r := codec.NewReader(_dnParentBlob.Get())
		return r.InlineStringMap()
	})

	languageByLocale = codec.NewLazyChunkedTagTable[languageRecord](
		_dnLanguageIndexBlob, _dnLanguageBlob.Chunk, decodeLanguageRecord,
	)
	territoryByLocale = codec.NewLazyChunkedTagTable[styledNames](
		_dnTerritoryIndexBlob, _dnTerritoryBlob.Chunk, decodeStyledNames,
	)
	variantByLocale = codec.NewLazyChunkedTagTable[styledNames](
		_dnVariantIndexBlob, _dnVariantBlob.Chunk, decodeStyledNames,
	)
	scriptByLocale = codec.NewLazyChunkedTagTable[styledNames](
		_dnScriptIndexBlob, _dnScriptBlob.Chunk, decodeStyledNames,
	)
	calendarByLocale = codec.NewLazyChunkedTagTable[styledNames](
		_dnCalendarIndexBlob, _dnCalendarBlob.Chunk, decodeStyledNames,
	)
	fieldByLocale = codec.NewLazyChunkedTagTable[styledNames](
		_dnDateTimeFieldIndexBlob, _dnDateTimeFieldBlob.Chunk, decodeStyledNames,
	)
	supported = codec.NewLazyInlineStrings(_dnSupportedBlob)
)

func decodeLanguageRecord(r *codec.Reader) languageRecord {
	return languageRecord{
		display:         decodeStyledNames(r),
		localePattern:   r.InlineString(),
		localeSeparator: r.InlineString(),
	}
}

func decodeStyledNames(r *codec.Reader) styledNames {
	keys := sharedKeys()
	return styledNames{
		long:   codec.IndexedStringMap(r, keys),
		short:  codec.IndexedStringMap(r, keys),
		narrow: codec.IndexedStringMap(r, keys),
	}
}
