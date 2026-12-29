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
	metazone                           string
	start, end                         int64
	standardOffsetMs, daylightOffsetMs int64
}

type timeZoneFormatRefs struct {
	gmtFormat, gmtZeroFormat, hourFormat, regionFormat string
}

const (
	tzParentMetazone uint8 = 1 << 0
	tzParentZone     uint8 = 1 << 1
	tzParentLocation uint8 = 1 << 2
)

type localizedNamesRecord struct {
	parentFlags uint8
	parent      Locale
	metazone    map[string]metazoneNames
	timeZone    map[string]metazoneNames
	locations   map[string]string
}

var (
	metazonePeriodOnce sync.Once
	zoneToMetazones    map[string][]metazonePeriod

	namesOnce     sync.Once
	namesByLocale *codec.LazyLocaleTable[Locale, localizedNamesRecord]

	formatsOnce             sync.Once
	timeZoneFormatsByLocale map[Locale]timeZoneFormatRefs

	displayKeysOnce sync.Once
	displayKeys     map[string]string
)

// Keep payload references out of package initialization so listing time zone
// identifiers alone does not link the localized names.
func namesForLocale(loc Locale) (localizedNamesRecord, bool) {
	namesOnce.Do(func() {
		r := codec.NewReader(_tzKeyBlob.Get())
		keys := r.InlineStringSlice()
		namesByLocale = codec.NewLazyChunkedLocaleTable[Locale, localizedNamesRecord](
			_tzNamesIndexBlob, _tzNamesBlob.Chunk, func(r *codec.Reader) localizedNamesRecord {
				return decodeLocalizedNamesRecord(r, keys)
			},
		)
	})
	return namesByLocale.Get(loc)
}

func loadDisplayKeys() {
	r := codec.NewReader(_tzDisplayKeyBlob.Get())
	displayKeys = r.InlineStringMap()
}

func loadMetazonePeriods() {
	r := codec.NewReader(_tzMetazonePeriodBlob.Get())
	zoneToMetazones = codec.InlineStringKeyMap[[]metazonePeriod](&r, func(r *codec.Reader) []metazonePeriod {
		return codec.CountedSlice[metazonePeriod](r, func(r *codec.Reader) metazonePeriod {
			period := metazonePeriod{metazone: r.InlineString()}
			if period.metazone == "" { // Explicit standard and daylight offsets precede the name.
				period.standardOffsetMs = r.Zigzag()
				period.daylightOffsetMs = r.Zigzag()
				period.metazone = r.InlineString()
			}
			period.start = r.Zigzag()
			period.end = r.Zigzag()
			return period
		})
	})
}

func decodeLocalizedNamesRecord(r *codec.Reader, keys []string) localizedNamesRecord {
	flags := r.Byte()
	var parent Locale
	if flags != 0 {
		parent = Locale(r.Uvarint() & 0xFFFF)
	}
	return localizedNamesRecord{
		parentFlags: flags,
		parent:      parent,
		metazone:    decodeMetazoneNameMap(r, keys),
		timeZone:    decodeMetazoneNameMap(r, keys),
		locations:   codec.IndexedStringMap(r, keys),
	}
}

func decodeMetazoneNameMap(r *codec.Reader, keys []string) map[string]metazoneNames {
	return codec.IndexedKeyMap[metazoneNames](r, keys, decodeMetazoneNames)
}

func decodeMetazoneNames(r *codec.Reader) metazoneNames {
	mask := r.Byte()
	var out metazoneNames
	if mask&(1<<0) != 0 {
		out.longGeneric = r.InlineString()
	}
	if mask&(1<<1) != 0 {
		out.longStandard = r.InlineString()
	}
	if mask&(1<<2) != 0 {
		out.longDaylight = r.InlineString()
	}
	if mask&(1<<3) != 0 {
		out.shortGeneric = r.InlineString()
	}
	if mask&(1<<4) != 0 {
		out.shortStandard = r.InlineString()
	}
	if mask&(1<<5) != 0 {
		out.shortDaylight = r.InlineString()
	}
	return out
}

func loadFormats() {
	r := codec.NewReader(_tzFormatsBlob.Get())
	timeZoneFormatsByLocale = codec.Uint16DeltaMap[Locale, timeZoneFormatRefs](&r, func(r *codec.Reader) timeZoneFormatRefs {
		return timeZoneFormatRefs{
			gmtFormat:     r.InlineString(),
			gmtZeroFormat: r.InlineString(),
			hourFormat:    r.InlineString(),
			regionFormat:  r.InlineString(),
		}
	})
}
