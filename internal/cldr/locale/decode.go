// Hand-written decode layer for the locale kernel. Likely subtags query
// packed fixed-width tables directly in read-only data.bin with zero heap
// allocation and zero startup decompression.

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

	scriptDirectionOnce sync.Once
	scriptDirections    []scriptDirectionRecord

	numberingOnce     sync.Once
	numberingByLocale map[Locale]string

	hourCycleOnce          sync.Once
	weekOnce               sync.Once
	calendarOnce           sync.Once
	hourCyclePreference    map[string][]string
	weekPreferenceByRegion map[string]weekPreference
	calendarPreference     map[string][]string
)

func loadLocaleRegistry() {
	r := codec.NewReader(_localeBlob.Get())
	availableLocaleTags = r.InlineStringSlice()
	localeIndex = make(map[string]Locale, len(availableLocaleTags))
	for i, tag := range availableLocaleTags {
		localeIndex[tag] = Locale(i)
	}
}

func loadScriptDirections() {
	r := codec.NewReader(_directionBlob.Get())
	scriptDirections = codec.CountedSlice[scriptDirectionRecord](&r, func(r *codec.Reader) scriptDirectionRecord {
		return scriptDirectionRecord{script: r.InlineString(), rtl: r.Uvarint() != 0}
	})
}

func loadNumbering() {
	r := codec.NewReader(_numberingBlob.Get())
	numberingByLocale = codec.Uint16DeltaMap[Locale, string](&r, func(r *codec.Reader) string {
		return r.InlineString()
	})
}

func loadHourCycles() {
	hour := codec.NewReader(_hourCycleBlob.Get())
	hourCyclePreference = codec.InlineStringKeyMap[[]string](&hour, func(r *codec.Reader) []string {
		return r.InlineStringSlice()
	})
}

func loadWeeks() {
	week := codec.NewReader(_weekBlob.Get())
	weekPreferenceByRegion = codec.InlineStringKeyMap[weekPreference](&week, decodeWeekPreference)
}

func loadCalendars() {
	calendar := codec.NewReader(_calendarBlob.Get())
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
