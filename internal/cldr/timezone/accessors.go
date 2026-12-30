// Hand-written accessor layer for the timezone domain. Supported-zone queries
// read only the narrow index; display-name and format queries decode their own
// blobs on demand.
//
// Locale is the shared CLDR kernel handle. Timezone-specific queries stay as
// package functions so DateTimeFormat imports only the timezone domain.

package timezone

import (
	"strings"

	"github.com/agentable/go-intl/internal/numbering"
)

// TimeZoneName is one ECMA-402 timeZoneName option value.
type TimeZoneName string

const (
	TimeZoneNameShort        TimeZoneName = "short"
	TimeZoneNameLong         TimeZoneName = "long"
	TimeZoneNameShortOffset  TimeZoneName = "shortOffset"
	TimeZoneNameLongOffset   TimeZoneName = "longOffset"
	TimeZoneNameShortGeneric TimeZoneName = "shortGeneric"
	TimeZoneNameLongGeneric  TimeZoneName = "longGeneric"
)

type zoneNameKind string

const (
	zoneNameLongGeneric   zoneNameKind = "long-generic"
	zoneNameLongStandard  zoneNameKind = "long-standard"
	zoneNameLongDaylight  zoneNameKind = "long-daylight"
	zoneNameShortGeneric  zoneNameKind = "short-generic"
	zoneNameShortStandard zoneNameKind = "short-standard"
	zoneNameShortDaylight zoneNameKind = "short-daylight"
)

const (
	rootGMTFormat          = "GMT{0}"
	rootGMTZeroFormat      = "GMT"
	rootRegionFormat       = "{0}"
	rootPositiveHourFormat = "+HH:mm"
	rootNegativeHourFormat = "-HH:mm"
	rootHourFormat         = rootPositiveHourFormat + ";" + rootNegativeHourFormat
)

// TimeZoneMetazone returns the metazone in force for the zone at the given
// unix-milli instant, or "" when no period covers it.
func TimeZoneMetazone(zone string, instant int64) string {
	return periodAt(displayKey(zone), instant).metazone
}

func periodAt(zone string, instant int64) metazonePeriod {
	for _, period := range metazonePeriodsForZone(zone) {
		if instant >= period.start && instant < period.end {
			return period
		}
	}
	return metazonePeriod{}
}

func metazonePeriodsForZone(zone string) []metazonePeriod {
	metazonePeriodOnce.Do(loadMetazonePeriods)
	return zoneToMetazones[zone]
}

// TimeZoneDisplayName resolves zone-specific and metazone names. Only generic
// styles use location fallback. Specific names fall back to localized GMT.
func TimeZoneDisplayName(loc Locale, zone string, form TimeZoneName, isDST, useStandard bool, instant int64, offsetMs int64, numberingSystem string) string {
	zone = displayKey(zone)
	if isOffsetTimeZoneName(form) {
		return GMTOffsetName(loc, offsetMs, form, numberingSystem)
	}
	period := periodAt(zone, instant)
	// In zones with negative DST, the transition flag can be the opposite
	// of the CLDR name slot. Only a unique offset match overrides the flag.
	if period.standardOffsetMs != period.daylightOffsetMs {
		switch offsetMs {
		case period.standardOffsetMs:
			isDST = false
		case period.daylightOffsetMs:
			isDST = true
		}
	}
	kind := displayNameKind(form, isDST)
	if name := zoneSpecificName(loc, zone, kind); name != "" {
		return name
	}
	metazone := period.metazone
	// Open-ended GMT periods can include older, nonzero local mean times.
	if metazone == "GMT" && offsetMs != 0 {
		metazone = ""
	}
	if useStandard && metazone != "" && (form == TimeZoneNameShortGeneric || form == TimeZoneNameLongGeneric) {
		standardKind := zoneNameLongStandard
		if form == TimeZoneNameShortGeneric {
			standardKind = zoneNameShortStandard
		}
		standard := zoneSpecificName(loc, zone, standardKind)
		if standard == "" {
			standard = metazoneName(loc, metazone, standardKind)
		}
		if standard != "" && !strings.EqualFold(standard, metazoneName(loc, metazone, kind)) {
			return standard
		}
	}
	if name := metazoneName(loc, metazone, kind); name != "" {
		return name
	}
	if form == TimeZoneNameShortGeneric || form == TimeZoneNameLongGeneric {
		if location := locationName(loc, zone); location != "" {
			return strings.Replace(timeZoneFormats(loc).regionFormat, "{0}", location, 1)
		}
	}
	return GMTOffsetName(loc, offsetMs, form, numberingSystem)
}

func isOffsetTimeZoneName(form TimeZoneName) bool {
	return form == TimeZoneNameShortOffset || form == TimeZoneNameLongOffset
}

func displayNameKind(form TimeZoneName, isDST bool) zoneNameKind {
	switch form {
	case TimeZoneNameLong:
		if isDST {
			return zoneNameLongDaylight
		}
		return zoneNameLongStandard
	case TimeZoneNameShort:
		if isDST {
			return zoneNameShortDaylight
		}
		return zoneNameShortStandard
	case TimeZoneNameShortGeneric:
		return zoneNameShortGeneric
	default:
		return zoneNameLongGeneric
	}
}

func zoneSpecificName(loc Locale, zone string, kind zoneNameKind) string {
	for {
		rec, ok := namesForLocale(loc)
		if !ok {
			return ""
		}
		if data, found := rec.timeZone[zone]; found {
			return timeZoneNameValue(data, kind)
		}
		if rec.parentFlags&tzParentZone == 0 {
			return ""
		}
		loc = rec.parent
	}
}

func metazoneName(loc Locale, metazone string, kind zoneNameKind) string {
	for {
		rec, ok := namesForLocale(loc)
		if !ok {
			return ""
		}
		if data, found := rec.metazone[metazone]; found {
			return timeZoneNameValue(data, kind)
		}
		if rec.parentFlags&tzParentMetazone == 0 {
			return ""
		}
		loc = rec.parent
	}
}

func timeZoneNameValue(data metazoneNames, kind zoneNameKind) string {
	switch kind {
	case zoneNameLongStandard:
		return data.longStandard
	case zoneNameLongDaylight:
		return data.longDaylight
	case zoneNameShortGeneric:
		return data.shortGeneric
	case zoneNameShortStandard:
		return data.shortStandard
	case zoneNameShortDaylight:
		return data.shortDaylight
	default:
		return data.longGeneric
	}
}

func locationName(loc Locale, zone string) string {
	for {
		rec, ok := namesForLocale(loc)
		if !ok {
			return ""
		}
		if location, found := rec.locations[zone]; found {
			return location
		}
		if rec.parentFlags&tzParentLocation == 0 {
			return ""
		}
		loc = rec.parent
	}
}

// timeZoneFormats resolves a locale's GMT/hour offset and location formats,
// applying CLDR root defaults when a field is absent.
func timeZoneFormats(loc Locale) timeZoneFormatRefs {
	formatsOnce.Do(loadFormats)
	formats := timeZoneFormatsForLocale(loc)
	if formats.gmtFormat == "" {
		formats.gmtFormat = rootGMTFormat
	}
	if formats.gmtZeroFormat == "" {
		formats.gmtZeroFormat = rootGMTZeroFormat
	}
	if formats.hourFormat == "" {
		formats.hourFormat = rootHourFormat
	}
	if formats.regionFormat == "" {
		formats.regionFormat = rootRegionFormat
	}
	return formats
}

func timeZoneFormatsForLocale(loc Locale) timeZoneFormatRefs {
	formats, ok := timeZoneFormatsByLocale[loc]
	if !ok {
		return timeZoneFormatRefs{}
	}
	return formats
}

// GMTOffsetName formats an offset time-zone name using locale GMT patterns.
func GMTOffsetName(loc Locale, offsetMs int64, form TimeZoneName, numberingSystem string) string {
	long := form == TimeZoneNameLongOffset || form == TimeZoneNameLong || form == TimeZoneNameLongGeneric
	if offsetMs/1000 == 0 && !long && form != TimeZoneNameShortOffset {
		return timeZoneFormats(loc).gmtZeroFormat
	}
	var out [48]byte
	return string(AppendGMTOffset(out[:0], loc, offsetMs, long, numberingSystem))
}

// AppendGMTOffset appends the localized numeric GMT offset, including at zero.
func AppendGMTOffset(dst []byte, loc Locale, offsetMs int64, long bool, numberingSystem string) []byte {
	formats := timeZoneFormats(loc)
	var offsetBuf [32]byte
	offset := appendOffsetPattern(offsetBuf[:0], formats.hourFormat, offsetMs, long, numberingSystem)
	return appendPlaceholder(dst, formats.gmtFormat, offset)
}

func appendOffsetPattern(dst []byte, hourFormat string, offsetMs int64, long bool, numberingSystem string) []byte {
	positive, negative, ok := strings.Cut(hourFormat, ";")
	if !ok {
		positive, negative = rootPositiveHourFormat, rootNegativeHourFormat
	}
	pattern := positive
	if offsetMs < 0 {
		pattern = negative
		offsetMs = -offsetMs
	}
	totalSeconds := offsetMs / 1000
	hours := int(totalSeconds / 3600)
	minutes := int(totalSeconds / 60 % 60)
	seconds := int(totalSeconds % 60)
	if !long && minutes == 0 && seconds == 0 {
		pattern = removeMinuteField(pattern)
	}

	digits := numbering.NewDigitMapper(numberingSystem)
	// CLDR supplies HM; ICU derives HMS by repeating the hour/minute separator.
	hLast := -1
	mFirst := -1
	if seconds != 0 {
		hLast = strings.LastIndexByte(pattern, 'H')
		mFirst = strings.IndexByte(pattern, 'm')
	}

	replacedH := false
	replacedM := false
	replacedS := false
	for i := 0; i < len(pattern); {
		b := pattern[i]
		switch {
		case b == 'H' && !replacedH:
			replacedH = true
			for i < len(pattern) && pattern[i] == 'H' {
				i++
			}
			if long {
				dst = digits.AppendTwoDigit(dst, hours)
			} else {
				dst = digits.AppendInt(dst, hours)
			}
		case b == 'm' && !replacedM:
			replacedM = true
			for i < len(pattern) && pattern[i] == 'm' {
				i++
			}
			dst = digits.AppendTwoDigit(dst, minutes)
			if seconds != 0 && hLast >= 0 && mFirst > hLast {
				replacedS = true
				dst = append(dst, pattern[hLast+1:mFirst]...)
				dst = digits.AppendTwoDigit(dst, seconds)
			}
		case b == 's' && !replacedS:
			replacedS = true
			for i < len(pattern) && pattern[i] == 's' {
				i++
			}
			dst = digits.AppendTwoDigit(dst, seconds)
		default:
			dst = append(dst, b)
			i++
		}
	}
	return dst
}

func appendPlaceholder(dst []byte, format string, value []byte) []byte {
	for {
		i := strings.Index(format, "{0}")
		if i < 0 {
			return append(dst, format...)
		}
		dst = append(dst, format[:i]...)
		dst = append(dst, value...)
		format = format[i+3:]
	}
}

func removeMinuteField(pattern string) string {
	hStart := strings.IndexByte(pattern, 'H')
	if hStart < 0 {
		return pattern
	}
	hEnd := hStart
	for hEnd < len(pattern) && pattern[hEnd] == 'H' {
		hEnd++
	}
	mRel := strings.IndexByte(pattern[hEnd:], 'm')
	if mRel < 0 {
		return pattern[:hEnd]
	}
	mEnd := hEnd + mRel
	for mEnd < len(pattern) && pattern[mEnd] == 'm' {
		mEnd++
	}
	return pattern[:hEnd] + pattern[mEnd:]
}

func displayKey(zone string) string {
	displayKeysOnce.Do(loadDisplayKeys)
	if key := displayKeys[zone]; key != "" {
		return key
	}
	return zone
}
