// Hand-written decode layer for the displaynames domain. Each display-name kind
// decodes lazily per locale tag via codec.LazyTagTable.

package displaynames

import (
	"github.com/agentable/go-intl/internal/cldr/codec"
)

type styledNames struct{ long, short, narrow map[string]string }

type languageRecord struct {
	display         styledNames
	localePattern   string
	localeSeparator string
}

var (
	languageByLocale = codec.NewLazyTagTable[languageRecord](
		_dnLanguageIndexBlob, _dnLanguageBlob.Get, _data.Get, decodeLanguageRecord,
	)
	territoryByLocale = codec.NewLazyTagTable[styledNames](
		_dnTerritoryIndexBlob, _dnTerritoryBlob.Get, _data.Get, decodeStyledNames,
	)
	variantByLocale = codec.NewLazyTagTable[styledNames](
		_dnVariantIndexBlob, _dnVariantBlob.Get, _data.Get, decodeStyledNames,
	)
	scriptByLocale = codec.NewLazyTagTable[styledNames](
		_dnScriptIndexBlob, _dnScriptBlob.Get, _data.Get, decodeStyledNames,
	)
	calendarByLocale = codec.NewLazyTagTable[styledNames](
		_dnCalendarIndexBlob, _dnCalendarBlob.Get, _data.Get, decodeStyledNames,
	)
	fieldByLocale = codec.NewLazyTagTable[styledNames](
		_dnDateTimeFieldIndexBlob, _dnDateTimeFieldBlob.Get, _data.Get, decodeStyledNames,
	)
	supported = codec.NewLazyInlineStrings(_dnSupportedBlob)
)

func decodeLanguageRecord(r *codec.Reader, pool string) languageRecord {
	return languageRecord{
		display:         decodeStyledNames(r, pool),
		localePattern:   r.StringRef(pool),
		localeSeparator: r.StringRef(pool),
	}
}

func decodeStyledNames(r *codec.Reader, pool string) styledNames {
	return styledNames{
		long:   r.StringRefMap(pool),
		short:  r.StringRefMap(pool),
		narrow: r.StringRefMap(pool),
	}
}
