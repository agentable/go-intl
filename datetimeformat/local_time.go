package datetimeformat

import "time"

type localTimeFields uint8

const (
	localFieldDate localTimeFields = 1 << iota
	localFieldWeekday
	localFieldClock
	localFieldNano

	localFieldAll = localFieldDate | localFieldWeekday | localFieldClock | localFieldNano
)

type localTime struct {
	Time       time.Time
	Weekday    time.Weekday
	Era        string
	Year       int
	Month      time.Month
	Day        int
	Hour       int
	Minute     int
	Second     int
	Nanosecond int
}

func gregoryLocalTime(t time.Time) localTime {
	return gregoryLocalTimeMasked(t, localFieldAll)
}

func gregoryLocalTimeMasked(t time.Time, mask localTimeFields) localTime {
	lt := localTime{Time: t}
	if mask&(localFieldDate|localFieldWeekday|localFieldClock) != 0 {
		_, offset := t.Zone()
		// Apply the offset to the remainder so even the Unix limits fit.
		sec := t.Unix()
		days := sec / 86400
		secOfDay := sec%86400 + int64(offset)
		days += secOfDay / 86400
		secOfDay %= 86400
		if secOfDay < 0 {
			days--
			secOfDay += 86400
		}
		if mask&localFieldDate != 0 {
			year, month, day := civilFromDays(days)
			lt.Year = year
			lt.Month = month
			lt.Day = day
			if year <= 0 {
				lt.Era = "BC"
			} else {
				lt.Era = "AD"
			}
		}
		if mask&localFieldWeekday != 0 {
			w := (days + 4) % 7
			if w < 0 {
				w += 7
			}
			lt.Weekday = time.Weekday(w)
		}
		if mask&localFieldClock != 0 {
			lt.Hour = int(secOfDay / 3600)
			rem := secOfDay % 3600
			lt.Minute = int(rem / 60)
			lt.Second = int(rem % 60)
		}
	}
	if mask&localFieldNano != 0 {
		lt.Nanosecond = t.Nanosecond()
	}
	return lt
}

// civilFromDays converts days since 1970-01-01 to proleptic Gregorian (year, month, day)
// using Howard Hinnant's branchless civil-from-days algorithm (year 0 = 1 BC).
func civilFromDays(z int64) (int, time.Month, int) {
	z += 719468
	var era int64
	if z >= 0 {
		era = z / 146097
	} else {
		era = (z - 146096) / 146097
	}
	doe := z - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	y := yoe + era*400
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	d := doy - (153*mp+2)/5 + 1
	m := mp + 3
	if mp >= 10 {
		m -= 12
		y++
	}
	return int(y), time.Month(m), int(d)
}

func gregoryTimeInLocation(t time.Time, loc *time.Location) (time.Time, localTime) {
	if loc != nil {
		t = t.In(loc)
	}
	return t, gregoryLocalTime(t)
}

func (t localTime) displayYear() int {
	if t.Year <= 0 {
		return 1 - t.Year
	}
	return t.Year
}
