// Hand-written decode layer for the date domain. Gregorian records decode
// directly into *Gregorian once per locale via codec.LazyLocaleTable.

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
	DateFormats, TimeFormats, DateTimeFormats, DateTimeAtFormats [4]string
	AvailableFormats                                             map[string]string
	IntervalFormats                                              map[string]map[string]string
	IntervalFallback                                             string
	AppendItems                                                  map[string]string
}

var (
	gregorianData = codec.NewLazyLocaleTable[Locale, *Gregorian](
		_dateGregorianIndexBlob,
		_dateGregorianBlob.Get,
		_data.Get,
		decodeGregorian,
	)

	dayPeriodOnce  sync.Once
	dayPeriodRules map[Locale][]DayPeriodRange

	calendarsOnce sync.Once
	calendarIDs   []string

	supported = codec.NewLazyInlineStrings(_dateSupportedBlob)
)

func decodeGregorian(r *codec.Reader, pool string) *Gregorian {
	g := new(Gregorian)
	var dayPeriods [6][]string
	for i := range 6 {
		eras := r.StringRefSlice(pool)
		months := r.StringRefSlice(pool)
		weekdays := r.StringRefSlice(pool)
		dayPeriods[i] = r.StringRefSlice(pool)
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
	g.DateFormats = decodeStyleSlots(r, pool)
	g.TimeFormats = decodeStyleSlots(r, pool)
	g.DateTimeFormats = decodeStyleSlots(r, pool)
	g.DateTimeAtFormats = decodeStyleSlots(r, pool)
	g.AvailableFormats = r.StringRefMap(pool)
	g.IntervalFallback = r.StringRef(pool)
	g.IntervalFormats = codec.StringRefKeyMap[map[string]string](r, pool, func(r *codec.Reader) map[string]string {
		return r.StringRefMap(pool)
	})
	g.AppendItems = r.StringRefMap(pool)
	return g
}

func decodeStyleSlots(r *codec.Reader, pool string) [4]string {
	var out [4]string
	for i := range 4 {
		out[i] = r.StringRef(pool)
	}
	return out
}

func loadDayPeriods() {
	pool := _data.Get()
	r := codec.NewReader(_dateDayPeriodBlob.Get())
	dayPeriodRules = codec.Uint16DeltaMap[Locale, []DayPeriodRange](&r, func(r *codec.Reader) []DayPeriodRange {
		rules := codec.CountedSlice[DayPeriodRange](r, func(r *codec.Reader) DayPeriodRange {
			from := time.Duration(r.Uvarint())
			to := time.Duration(r.Uvarint())
			return DayPeriodRange{From: from, To: to, Type: r.StringRef(pool)}
		})
		if len(rules) == 0 {
			return nil
		}
		return rules
	})
}

func loadCalendars() {
	r := codec.NewReader(_dateCalendarBlob)
	calendarIDs = r.InlineStringSlice()
}
