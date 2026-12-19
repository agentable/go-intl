// Hand-written decode layer for the locale kernel. Small metadata blobs store
// strings inline so ResolveLocale, Direction, Numbering, HourCycles, WeekInfo,
// and Calendars never inflate _maximizeBlob or _data.

package cldrlocale

import (
	"sync"
	"time"

	"github.com/agentable/go-intl/internal/cldr/codec"
)

// Locale is an opaque handle into the generated CLDR locale data.
type Locale uint16

// Undefined is the "und" sentinel locale.
const Undefined Locale = 0

type maximizeSubtagRecord struct{ key, lang, script, region string }

type scriptDirectionRecord struct {
	script string
	rtl    bool
}

type weekPreference struct {
	first, weekendStart, weekendEnd time.Weekday
	minDays                         int
}

var (
	localeRegistryOnce  sync.Once
	availableLocaleTags []string
	localeIndex         map[string]Locale

	likelySubtagsOnce sync.Once
	likelySubtags     []maximizeSubtagRecord

	scriptDirectionOnce sync.Once
	scriptDirections    []scriptDirectionRecord

	numberingOnce     sync.Once
	numberingByLocale map[Locale]string

	preferenceOnce         sync.Once
	hourCyclePreference    map[string][]string
	weekPreferenceByRegion map[string]weekPreference
	calendarPreference     map[string][]string
)

func loadLocaleRegistry() {
	r := codec.NewReader(_localeBlob)
	availableLocaleTags = r.InlineStringSlice()
	localeIndex = make(map[string]Locale, len(availableLocaleTags))
	for i, tag := range availableLocaleTags {
		localeIndex[tag] = Locale(i)
	}
}

func loadLikelySubtags() {
	maxReader := codec.NewReader(_maximizeBlob)
	likelySubtags = codec.CountedSlice[maximizeSubtagRecord](&maxReader, func(r *codec.Reader) maximizeSubtagRecord {
		return maximizeSubtagRecord{
			key:    r.StringRef(_data),
			lang:   r.StringRef(_data),
			script: r.StringRef(_data),
			region: r.StringRef(_data),
		}
	})
}

func loadScriptDirections() {
	r := codec.NewReader(_directionBlob)
	scriptDirections = codec.CountedSlice[scriptDirectionRecord](&r, func(r *codec.Reader) scriptDirectionRecord {
		return scriptDirectionRecord{script: r.InlineString(), rtl: r.Uvarint() != 0}
	})
}

func loadNumbering() {
	r := codec.NewReader(_numberingBlob)
	numberingByLocale = codec.Uint16DeltaMap[Locale, string](&r, func(r *codec.Reader) string {
		return r.InlineString()
	})
}

func loadPreferenceData() {
	hour := codec.NewReader(_hourCycleBlob)
	hourCyclePreference = codec.InlineStringKeyMap[[]string](&hour, func(r *codec.Reader) []string {
		return r.InlineStringSlice()
	})

	week := codec.NewReader(_weekBlob)
	weekPreferenceByRegion = codec.InlineStringKeyMap[weekPreference](&week, decodeWeekPreference)

	calendar := codec.NewReader(_calendarBlob)
	calendarPreference = codec.InlineStringKeyMap[[]string](&calendar, func(r *codec.Reader) []string {
		return r.InlineStringSlice()
	})
}

func decodeWeekPreference(r *codec.Reader) weekPreference {
	return weekPreference{
		first:        time.Weekday(r.Uvarint()),
		weekendStart: time.Weekday(r.Uvarint()),
		weekendEnd:   time.Weekday(r.Uvarint()),
		minDays:      int(r.Uvarint()),
	}
}
