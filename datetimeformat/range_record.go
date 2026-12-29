package datetimeformat

import (
	"strings"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/pattern"
)

type dateRangeField uint8

const (
	dateRangeEra dateRangeField = iota
	dateRangeYear
	dateRangeMonth
	dateRangeDay
	dateRangeFieldCount
)

var dateRangeKeys = [...]rune{
	dateRangeEra:   'G',
	dateRangeYear:  'y',
	dateRangeMonth: 'M',
	dateRangeDay:   'd',
}

type rangePatternRecord struct {
	dateFields    [dateRangeFieldCount]intervalProgram
	dateFallbacks [dateRangeFieldCount]patternProgram
	timeFields    [timeRangeFieldCount]intervalProgram
	periodKind    rangePeriodKind
	dateEnd       dateRangeField
	timeStart     timeRangeField
	hasTime       bool
	fallback      rangeFallbackProgram
}

type rangeRelation struct {
	equal           bool
	program         intervalProgram
	fallbackProgram patternProgram
}

type timeRangeField uint8

const (
	timeRangePeriod timeRangeField = iota
	timeRangeHour
	timeRangeMinute
	timeRangeSecond
	timeRangeFractionalSecond
	timeRangeFieldCount
)

type rangePeriodKind uint8

const (
	rangePeriodNone rangePeriodKind = iota
	rangePeriodStandard
	rangePeriodFlexible
)

func newRangePatternRecord(selected selectedPattern, patterns *patternData, formatMatcher FormatMatcher) rangePatternRecord {
	gregorian := patterns.gregorian
	if selected.dateStyle != "" && selected.dateFormat.Pattern == "" {
		selected.dateFormat = styleDateIntervalFormat(patterns, selected.dateStyle, formatMatcher)
	}
	record := rangePatternRecord{fallback: compileRangeFallbackProgram(gregorian.IntervalFallback)}
	record.addDatePatterns(selected.dateFormat, gregorian.IntervalFormats)
	// Clock fields need a local date for cross-day ranges. A zone label alone
	// leaves the precision of the displayed date unchanged.
	if selected.fields&(localFieldClock|localFieldNano) != 0 {
		record.dateEnd = dateRangeDay
	}
	record.addTimePatterns(selected.timeFormat, gregorian.IntervalFormats)
	record.addDateFallbackPatterns(selected, patterns, formatMatcher)
	return record
}

func (r *rangePatternRecord) addDateFallbackPatterns(selected selectedPattern, patterns *patternData, formatMatcher FormatMatcher) {
	gregorian := patterns.gregorian
	if selected.kind == patternTime {
		dateOptions := skeletonOptions{
			Year:  NumericFieldStyle,
			Month: NumericMonthStyle,
			Day:   NumericFieldStyle,
		}
		dateFormat, ok := matchComponentPattern(formatMatcher, dateOptions, patterns.dateCandidates, gregorian.AppendItems)
		if !ok {
			return
		}
		dateTimePattern := dateTimeStylePattern(gregorian, ShortStyle)
		fallback := compilePatternProgram(combineRangeEndpointPattern(dateTimePattern, dateFormat.Pattern, selected.time))
		for field := dateRangeYear; field < dateRangeFieldCount; field++ {
			r.dateFallbacks[field] = fallback
		}
		dateOptions.Era = ShortFieldStyle
		if eraFormat, ok := matchComponentPattern(formatMatcher, dateOptions, patterns.dateCandidates, gregorian.AppendItems); ok {
			r.dateFallbacks[dateRangeEra] = compilePatternProgram(combineRangeEndpointPattern(dateTimePattern, eraFormat.Pattern, selected.time))
		}
		return
	}
	// Larger differences retain missing smaller fields added for their fallbacks,
	// while pure-date skeletons only add fields strictly coarser than their
	// coarsest present date field (e.g. "y" adds only "era", not month/day).
	dateOptions := formatOptions(selected.dateFormat)
	startField := r.dateEnd
	if selected.kind == patternDate {
		switch {
		case dateOptions.Era != "":
			return
		case dateOptions.Year != "":
			startField = dateRangeEra
		case dateOptions.Month != "":
			startField = dateRangeYear
		case dateOptions.Day != "":
			startField = dateRangeMonth
		case dateOptions.Weekday != "":
			// Weekday-only ranges repeat the selected weekday at each endpoint.
			return
		}
	}
	for field := startField; ; field-- {
		if addMissingDateRangeField(&dateOptions, field) {
			if dateFormat, ok := matchComponentPattern(formatMatcher, dateOptions, patterns.dateCandidates, gregorian.AppendItems); ok {
				endpoint := dateFormat.Pattern
				if selected.kind == patternDateTime {
					endpoint = combineRangeEndpointPattern(selected.dateTime, endpoint, selected.time)
				}
				r.dateFallbacks[field] = compilePatternProgram(endpoint)
			}
		} else if field == dateRangeMonth && dateOptions.Year == "" && selected.timeFormat.Hour != "" {
			// A month and clock still need day context across months,
			// especially when narrow month names coincide.
			r.dateFallbacks[dateRangeMonth] = r.dateFallbacks[dateRangeDay]
		}
		if field == dateRangeEra {
			break
		}
	}
}

func addMissingDateRangeField(options *skeletonOptions, field dateRangeField) bool {
	switch field {
	case dateRangeEra:
		if options.Era != "" {
			return false
		}
		options.Era = ShortFieldStyle
	case dateRangeYear:
		if options.Year != "" {
			return false
		}
		options.Year = NumericFieldStyle
	case dateRangeMonth:
		if options.Month != "" {
			return false
		}
		options.Month = NumericMonthStyle
	case dateRangeDay:
		if options.Day != "" {
			return false
		}
		options.Day = NumericFieldStyle
	case dateRangeFieldCount:
		return false
	}
	return true
}

func combineRangeEndpointPattern(dateTimePattern, datePattern, timePattern string) string {
	return pattern.FormatIndexed(dateTimePattern, timePattern, datePattern)
}

func (r *rangePatternRecord) addDatePatterns(format skeletonFormat, intervals map[string]map[string]string) {
	// Precision comes from the selected date fields, even when CLDR
	// has no matching interval pattern. Weekdays represent specific days.
	switch {
	case format.Day != "" || format.Weekday != "":
		r.dateEnd = dateRangeDay
	case format.Month != "":
		r.dateEnd = dateRangeMonth
	case format.Year != "":
		r.dateEnd = dateRangeYear
	default:
		r.dateEnd = dateRangeEra
	}
	patterns := intervals[format.Skeleton]
	for field, key := range dateRangeKeys {
		r.dateFields[field] = adjustedRangePattern(patterns[string(key)], format)
	}
}

func (r *rangePatternRecord) addTimePatterns(format skeletonFormat, intervals map[string]map[string]string) {
	if format.DayPeriod != "" {
		r.periodKind = rangePeriodFlexible
	} else if hour12 := hourCycleImpliesHour12(format.HourCycle); hour12 != nil && *hour12 {
		r.periodKind = rangePeriodStandard
	}
	patterns := intervals[format.Skeleton]
	if len(patterns) == 0 {
		patterns = intervals[strings.TrimRight(format.Skeleton, "S")]
	}
	periodPattern := patterns["B"]
	if periodPattern != "" {
		r.periodKind = rangePeriodFlexible
	} else {
		periodPattern = patterns["a"]
		if periodPattern != "" {
			r.periodKind = rangePeriodStandard
		}
	}
	r.timeFields[timeRangePeriod] = adjustedRangePattern(periodPattern, format)
	hourPattern := patterns["h"]
	if hourPattern == "" {
		hourPattern = patterns["H"]
	}
	r.timeFields[timeRangeHour] = adjustedRangePattern(hourPattern, format)
	r.timeFields[timeRangeMinute] = adjustedRangePattern(patterns["m"], format)
	r.timeFields[timeRangeSecond] = adjustedRangePattern(patterns["s"], format)
	r.timeFields[timeRangeFractionalSecond] = adjustedRangePattern(patterns["S"], format)
	for field, program := range r.timeFields {
		if program != nil {
			r.timeStart = timeRangeField(field)
			r.hasTime = true
			break
		}
	}
}

func adjustedRangePattern(pattern string, format skeletonFormat) intervalProgram {
	if pattern == "" {
		return nil
	}
	parsed := parseSkeleton(pattern, pattern, "")
	adjusted := adjustFieldTypes(parsed, formatOptions(format))
	adjusted = adjustHourCycle(adjusted, format.HourCycle)
	return compileIntervalPattern(adjusted.Pattern)
}

func (r rangePatternRecord) dateRelation(start, end localTime) rangeRelation {
	for field, key := range dateRangeKeys[:r.dateEnd+1] {
		if dateRangeFieldEqual(key, start, end) {
			continue
		}
		program := r.dateFields[field]
		if program == nil || !program.sharedDateFieldsMatch(start, end) {
			return rangeRelation{fallbackProgram: r.dateFallbacks[field]}
		}
		return rangeRelation{program: program}
	}
	return rangeRelation{equal: true}
}

// An interval pattern can also share a field below the greatest difference,
// such as the year in a range spanning two eras.
func (p intervalProgram) sharedDateFieldsMatch(start, end localTime) bool {
	for _, step := range p {
		if step.source == intl.Shared && !dateRangeFieldEqual(intervalFieldKey(step.token.field), start, end) {
			return false
		}
	}
	return true
}

func dateRangeFieldEqual(key rune, start, end localTime) bool {
	switch key {
	case 'G':
		return start.Era == end.Era
	case 'y':
		return start.Year == end.Year
	case 'M':
		return start.Month == end.Month
	case 'd':
		return start.Day == end.Day
	case 'E':
		return start.Weekday == end.Weekday
	}
	return true
}

func (r rangePatternRecord) timeRelation(format *DateTimeFormat, start, end localTime) rangeRelation {
	for field, key := range dateRangeKeys[:r.dateEnd+1] {
		if !dateRangeFieldEqual(key, start, end) {
			return rangeRelation{fallbackProgram: r.dateFallbacks[field]}
		}
	}
	if !r.hasTime {
		for field := range timeRangeFieldCount {
			if !timeRangeFieldEqual(field, r.periodKind, format, start, end) {
				return rangeRelation{}
			}
		}
		return rangeRelation{equal: true}
	}
	var selected intervalProgram
	for field := r.timeStart; field < timeRangeFieldCount; field++ {
		program := r.timeFields[field]
		if selected != nil && program == nil {
			break
		}
		if program != nil {
			selected = program
		}
		if !timeRangeFieldEqual(field, r.periodKind, format, start, end) {
			return rangeRelation{program: selected}
		}
	}
	return rangeRelation{equal: true}
}

func timeRangeFieldEqual(field timeRangeField, periodKind rangePeriodKind, format *DateTimeFormat, start, end localTime) bool {
	switch field {
	case timeRangePeriod:
		switch periodKind {
		case rangePeriodStandard:
			return (start.Hour < 12) == (end.Hour < 12)
		case rangePeriodFlexible:
			return format.flexibleDayPeriodValue(start) == format.flexibleDayPeriodValue(end)
		case rangePeriodNone:
			return true
		}
	case timeRangeHour:
		fields := format.pattern.timeFormat
		return fields.Hour == "" && fields.Minute == "" && fields.Second == "" && fields.FractionalSecondDigits == 0 || start.Hour == end.Hour
	case timeRangeMinute:
		fields := format.pattern.timeFormat
		return fields.Minute == "" && fields.Second == "" && fields.FractionalSecondDigits == 0 || start.Minute == end.Minute
	case timeRangeSecond:
		fields := format.pattern.timeFormat
		return fields.Second == "" && fields.FractionalSecondDigits == 0 || start.Second == end.Second
	case timeRangeFractionalSecond:
		digits := format.resolved.FractionalSecondDigits
		return digits == 0 || fractionalSecondValue(start.Nanosecond, digits) == fractionalSecondValue(end.Nanosecond, digits)
	case timeRangeFieldCount:
	}
	return true
}
