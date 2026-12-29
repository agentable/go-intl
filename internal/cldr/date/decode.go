// Hand-written decode layer for the date domain. Calendar records decode
// lazily per locale from chunked inline-string blocks with a shared key table.

package date

import (
	"sync"
	"time"

	"github.com/agentable/go-intl/internal/cldr/codec"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
)

// Locale is the borrowed locale handle.
type Locale = cldrlocale.Locale

// Undefined is the "und" sentinel locale.
const Undefined = cldrlocale.Undefined

type dayPeriodNames struct{ Wide, Abbr, Narrow string }

// DayPeriodRange is one resolved day-period rule.
type DayPeriodRange struct {
	From time.Duration
	To   time.Duration
	Type string
}

// Gregorian is the resolved gregorian calendar view DateTimeFormat consumes.
type Gregorian struct {
	Eras       struct{ Wide, Abbr, Narrow [2]string }
	Months     struct{ Wide, Abbr, Narrow, StandWide, StandAbbr, StandNarrow [12]string }
	Weekdays   struct{ Wide, Abbr, Narrow, Short, StandWide, StandAbbr, StandNarrow, StandShort [7]string }
	DayPeriods struct {
		AM, PM dayPeriodNames
		Flex   map[string]dayPeriodNames
	}
	Patterns
}

// Patterns contains a calendar's style, component and interval formats.
type Patterns struct {
	DateFormats, TimeFormats, DateTimeFormats, DateTimeAtFormats [4]string
	AvailableFormats                                             map[string]string
	IntervalFormats                                              map[string]map[string]string
	IntervalFallback                                             string
	AppendItems                                                  map[string]string
}

var (
	sharedKeys = sync.OnceValue(func() []string {
		r := codec.NewReader(_dateKeyBlob.Get())
		return r.InlineStringSlice()
	})

	gregorianData = codec.NewLazyChunkedLocaleTable[Locale, *Gregorian](
		_dateGregorianIndexBlob,
		_dateGregorianBlob.Chunk,
		decodeGregorian,
	)

	iso8601Data = codec.NewLazyChunkedLocaleTable[Locale, *Patterns](
		_dateISO8601IndexBlob,
		_dateISO8601Blob.Chunk,
		func(r *codec.Reader) *Patterns { return new(decodePatterns(r)) },
	)

	dayPeriodOnce  sync.Once
	dayPeriodRules map[Locale][]DayPeriodRange

	calendarsOnce sync.Once
	calendarIDs   []string

	supported = codec.NewLazyInlineStrings(_dateSupportedBlob)
)

func decodeGregorian(r *codec.Reader) *Gregorian {
	g := new(Gregorian)
	var dayPeriods [6][]string
	for i := range 6 {
		eras := r.InlineStringSlice()
		months := r.InlineStringSlice()
		weekdays := r.InlineStringSlice()
		dayPeriods[i] = r.InlineStringSlice()
		switch i {
		case 0: // wide format
			copy(g.Eras.Wide[:], eras)
			copy(g.Months.Wide[:], months)
			copy(g.Weekdays.Wide[:], weekdays)
		case 1: // abbreviated format
			copy(g.Eras.Abbr[:], eras)
			copy(g.Months.Abbr[:], months)
			copy(g.Weekdays.Abbr[:], weekdays)
		case 2: // narrow format
			copy(g.Eras.Narrow[:], eras)
			copy(g.Months.Narrow[:], months)
			copy(g.Weekdays.Narrow[:], weekdays)
		case 3: // wide stand-alone
			copy(g.Months.StandWide[:], months)
			copy(g.Weekdays.StandWide[:], weekdays)
		case 4: // abbreviated stand-alone
			copy(g.Months.StandAbbr[:], months)
			copy(g.Weekdays.StandAbbr[:], weekdays)
		case 5: // narrow stand-alone
			copy(g.Months.StandNarrow[:], months)
			copy(g.Weekdays.StandNarrow[:], weekdays)
		}
	}
	g.DayPeriods.AM = dayPeriodNamesAt(dayPeriods[0], dayPeriods[1], dayPeriods[2], dayPeriodAMSlot)
	g.DayPeriods.PM = dayPeriodNamesAt(dayPeriods[0], dayPeriods[1], dayPeriods[2], dayPeriodPMSlot)
	g.DayPeriods.Flex = flexibleDayPeriodNames(dayPeriods[0], dayPeriods[1], dayPeriods[2])
	g.Patterns = decodePatterns(r)
	return g
}

func decodePatterns(r *codec.Reader) Patterns {
	keys := sharedKeys()
	var g Patterns
	g.DateFormats = decodeStyleSlots(r)
	g.TimeFormats = decodeStyleSlots(r)
	g.DateTimeFormats = decodeStyleSlots(r)
	g.DateTimeAtFormats = decodeStyleSlots(r)
	g.AvailableFormats = codec.IndexedStringMap(r, keys)
	g.IntervalFallback = r.InlineString()
	g.IntervalFormats = codec.IndexedKeyMap[map[string]string](r, keys, func(r *codec.Reader) map[string]string {
		return codec.IndexedStringMap(r, keys)
	})
	g.AppendItems = codec.IndexedStringMap(r, keys)
	return g
}

func decodeStyleSlots(r *codec.Reader) [4]string {
	var out [4]string
	for i := range 4 {
		out[i] = r.InlineString()
	}
	return out
}

func loadDayPeriods() {
	r := codec.NewReader(_dateDayPeriodBlob.Get())
	dayPeriodRules = codec.Uint16DeltaMap[Locale, []DayPeriodRange](&r, func(r *codec.Reader) []DayPeriodRange {
		rules := codec.CountedSlice[DayPeriodRange](r, func(r *codec.Reader) DayPeriodRange {
			from := time.Duration(r.Uvarint())
			to := time.Duration(r.Uvarint())
			return DayPeriodRange{From: from, To: to, Type: r.InlineString()}
		})
		if len(rules) == 0 {
			return nil
		}
		return rules
	})
}

func loadCalendars() {
	r := codec.NewReader(_dateCalendarBlob.Get())
	calendarIDs = r.InlineStringSlice()
}
