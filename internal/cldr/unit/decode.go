// Hand-written decode layer for the unit domain. Unit patterns and per-unit
// patterns decode lazily per locale via codec.LazyLocaleTable.

package unit

import (
	"sync"

	"github.com/agentable/go-intl/internal/cldr/codec"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
)

// Locale is the borrowed locale handle.
type Locale = cldrlocale.Locale

type unitWidth uint8

type unitPlural uint8

const (
	unitWidthLong unitWidth = iota + 1
	unitWidthNarrow
	unitWidthShort
)

const (
	unitPluralFew unitPlural = iota + 1
	unitPluralMany
	unitPluralOne
	unitPluralOther
	unitPluralTwo
	unitPluralZero
)

type unitPatternRecord struct {
	key     uint32
	pattern string
}

type compoundUnitPatternRecord struct {
	key     uint32
	pattern string
}

var (
	unitNameOnce sync.Once
	unitNameIDs  map[string]uint32

	unitPatternsByLocale = codec.NewLazyLocaleTable[Locale, []unitPatternRecord](
		_unitPatternIndexBlob,
		_unitPatternBlob.Get,
		_data.Get,
		decodeUnitPatternRecords,
	)

	perUnitPatternsByLocale = codec.NewLazyLocaleTable[Locale, []unitPatternRecord](
		_perUnitPatternIndexBlob,
		_perUnitPatternBlob.Get,
		_data.Get,
		decodeUnitPatternRecords,
	)

	compoundUnitOnce sync.Once
	compoundUnitRows []compoundUnitPatternRecord

	supported = codec.NewLazyInlineStrings(_unitSupportedBlob)
)

func loadUnitNames() {
	r := codec.NewReader(_unitNameBlob)
	names := r.InlineStringSlice()
	unitNameIDs = make(map[string]uint32, len(names))
	for i, name := range names {
		unitNameIDs[name] = uint32(i) + 1
	}
}

func decodeUnitPatternRecords(r *codec.Reader, pool string) []unitPatternRecord {
	return codec.Uint32DeltaSlice[unitPatternRecord](r, func(key uint32, r *codec.Reader) unitPatternRecord {
		return unitPatternRecord{key: key, pattern: r.StringRef(pool)}
	})
}

func loadCompoundUnits() {
	pool := _data.Get()
	r := codec.NewReader(_compoundUnitBlob)
	compoundUnitRows = codec.Uint32DeltaSlice[compoundUnitPatternRecord](&r, func(key uint32, r *codec.Reader) compoundUnitPatternRecord {
		return compoundUnitPatternRecord{key: key, pattern: r.StringRef(pool)}
	})
}
