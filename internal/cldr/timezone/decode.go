// Hand-written decode layer for the timezone domain. Localized display names
// decode lazily per locale via codec.LazyLocaleTable; display keys and GMT
// offset formats use inline strings so GMTOffsetName never inflates _data.

package timezone

import (
	"sync"

	"github.com/agentable/go-intl/internal/cldr/codec"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
)

// Locale is the borrowed locale handle.
type Locale = cldrlocale.Locale

type metazoneNames struct {
	longGeneric, longStandard, longDaylight    string
	shortGeneric, shortStandard, shortDaylight string
}

type metazonePeriod struct {
	metazone   string
	start, end int64
}

type timeZoneFormatRefs struct {
	gmtFormat, gmtZeroFormat, hourFormat, regionFormat string
}

type localizedNamesRecord struct {
	metazone map[string]metazoneNames
	timeZone map[string]metazoneNames
	cities   map[string]string
}

var (
	metazonePeriodOnce sync.Once
	zoneToMetazones    map[string][]metazonePeriod

	namesByLocale = codec.NewLazyLocaleTable[Locale, localizedNamesRecord](
		_tzNamesIndexBlob,
		_tzNamesBlob.Get,
		_data.Get,
		decodeLocalizedNamesRecord,
	)

	formatsOnce             sync.Once
	timeZoneFormatsByLocale map[Locale]timeZoneFormatRefs

	displayKeys = sync.OnceValue(func() map[string]string {
		r := codec.NewReader(_tzDisplayKeyBlob)
		return r.InlineStringMap()
	})
)

func loadMetazonePeriods() {
	pool := _data.Get()
	r := codec.NewReader(_tzMetazonePeriodBlob.Get())
	zoneToMetazones = codec.StringRefKeyMap[[]metazonePeriod](&r, pool, func(r *codec.Reader) []metazonePeriod {
		return codec.CountedSlice[metazonePeriod](r, func(r *codec.Reader) metazonePeriod {
			return metazonePeriod{
				metazone: r.StringRef(pool),
				start:    r.Zigzag(),
				end:      r.Zigzag(),
			}
		})
	})
}

func decodeLocalizedNamesRecord(r *codec.Reader, pool string) localizedNamesRecord {
	return localizedNamesRecord{
		metazone: decodeMetazoneNameMap(r, pool),
		timeZone: decodeMetazoneNameMap(r, pool),
		cities:   r.StringRefMap(pool),
	}
}

func decodeMetazoneNameMap(r *codec.Reader, pool string) map[string]metazoneNames {
	return codec.StringRefKeyMap[metazoneNames](r, pool, func(r *codec.Reader) metazoneNames {
		return decodeMetazoneNames(r, pool)
	})
}

func decodeMetazoneNames(r *codec.Reader, pool string) metazoneNames {
	mask := r.Byte()
	var out metazoneNames
	if mask&(1<<0) != 0 {
		out.longGeneric = r.StringRef(pool)
	}
	if mask&(1<<1) != 0 {
		out.longStandard = r.StringRef(pool)
	}
	if mask&(1<<2) != 0 {
		out.longDaylight = r.StringRef(pool)
	}
	if mask&(1<<3) != 0 {
		out.shortGeneric = r.StringRef(pool)
	}
	if mask&(1<<4) != 0 {
		out.shortStandard = r.StringRef(pool)
	}
	if mask&(1<<5) != 0 {
		out.shortDaylight = r.StringRef(pool)
	}
	return out
}

func loadFormats() {
	r := codec.NewReader(_tzFormatsBlob)
	timeZoneFormatsByLocale = codec.Uint16DeltaMap[Locale, timeZoneFormatRefs](&r, func(r *codec.Reader) timeZoneFormatRefs {
		return timeZoneFormatRefs{
			gmtFormat:     r.InlineString(),
			gmtZeroFormat: r.InlineString(),
			hourFormat:    r.InlineString(),
			regionFormat:  r.InlineString(),
		}
	})
}
