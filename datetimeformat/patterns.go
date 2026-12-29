package datetimeformat

import (
	"strings"

	cldrdate "github.com/agentable/go-intl/internal/cldr/date"
	"github.com/agentable/go-intl/internal/pattern"
)

type patternKind uint8

const (
	patternNone patternKind = iota
	patternDate
	patternTime
	patternDateTime
)

type selectedPattern struct {
	kind            patternKind
	dateStyle       Style
	fields          localTimeFields
	date            string
	time            string
	dateTime        string
	dateProgram     patternProgram
	timeProgram     patternProgram
	hasMinute       bool
	hasSecond       bool
	dateTimeProgram pattern.Pattern
	dateFormat      skeletonFormat
	timeFormat      skeletonFormat
}

func selectPattern(patterns *patternData, formatMatcher FormatMatcher, resolved ResolvedOptions, uses24Hour bool) selectedPattern {
	formats := patterns.formats
	dateStyle := resolved.DateStyle
	timeStyle := resolved.TimeStyle
	if dateStyle != "" && timeStyle != "" {
		datePattern := dateStylePattern(formats, dateStyle)
		timeFormat := resolvedTimeStyle(patterns, timeStyle, formatMatcher, resolved.HourCycle)
		sp := patterns.style(dateStyle)
		return selectedPattern{
			kind:            patternDateTime,
			dateStyle:       dateStyle,
			date:            datePattern,
			time:            timeFormat.Pattern,
			dateTime:        dateTimeStylePattern(formats, dateStyle),
			dateProgram:     sp.dateProgram,
			dateTimeProgram: sp.dateTimeProgram,
			timeFormat:      timeFormat,
		}
	}
	if dateStyle != "" {
		datePattern := dateStylePattern(formats, dateStyle)
		sp := patterns.style(dateStyle)
		return selectedPattern{
			kind:        patternDate,
			dateStyle:   dateStyle,
			date:        datePattern,
			dateProgram: sp.dateProgram,
		}
	}
	if timeStyle != "" {
		timeFormat := resolvedTimeStyle(patterns, timeStyle, formatMatcher, resolved.HourCycle)
		return selectedPattern{
			kind:       patternTime,
			time:       timeFormat.Pattern,
			timeFormat: timeFormat,
		}
	}
	if pattern, ok := componentPattern(patterns, formatMatcher, resolved, uses24Hour); ok {
		return pattern
	}
	return selectedPattern{}
}

func dateStylePattern(g *cldrdate.Patterns, style Style) string {
	if idx, ok := knownDateTimeStyleIndex(style); ok {
		return g.DateFormats[idx]
	}
	return ""
}

func timeStylePattern(g *cldrdate.Patterns, style Style) string {
	if idx, ok := knownDateTimeStyleIndex(style); ok {
		return g.TimeFormats[idx]
	}
	return ""
}

func dateTimeStylePattern(g *cldrdate.Patterns, style Style) string {
	if pattern := dateTimeAtStylePattern(g, style); pattern != "" {
		return pattern
	}
	return dateTimeStandardStylePattern(g, style)
}

func dateTimeAtStylePattern(g *cldrdate.Patterns, style Style) string {
	if idx, ok := knownDateTimeStyleIndex(style); ok {
		return g.DateTimeAtFormats[idx]
	}
	return ""
}

func dateTimeStandardStylePattern(g *cldrdate.Patterns, style Style) string {
	if idx, ok := knownDateTimeStyleIndex(style); ok {
		return g.DateTimeFormats[idx]
	}
	return ""
}

func componentPattern(patterns *patternData, formatMatcher FormatMatcher, resolved ResolvedOptions, uses24Hour bool) (selectedPattern, bool) {
	appendItems := patterns.formats.AppendItems
	opts := matcherOptions(resolved, uses24Hour)
	hasDate := hasDateMatcherOptions(opts)
	hasTime := hasClockMatcherOptions(opts) || opts.TimeZoneName != ""
	switch {
	case hasDate && hasTime:
		dateOpts := dateOnlyMatcherOptions(opts)
		timeOpts := timeOnlyMatcherOptions(opts)
		dateFormat, dateOK := patterns.matchDate(formatMatcher, dateOpts)
		timeFormat, timeOK := matchComponentPattern(formatMatcher, timeOpts, patterns.timePatternCandidates(timeOpts.FractionalSecondDigits), appendItems)
		if !dateOK || !timeOK {
			return selectedPattern{}, false
		}
		selected := selectedPattern{
			kind:       patternDateTime,
			date:       dateFormat.Pattern,
			time:       timeFormat.Pattern,
			dateTime:   componentDateTimePattern(patterns.formats, opts, dateFormat),
			dateFormat: dateFormat,
			timeFormat: timeFormat,
		}
		return matchCombinedPattern(patterns, formatMatcher, opts, selected), true
	case hasDate:
		format, ok := patterns.matchDate(formatMatcher, opts)
		if !ok {
			return selectedPattern{}, false
		}
		return selectedPattern{kind: patternDate, date: format.Pattern, dateFormat: format}, true
	case hasTime:
		format, ok := matchComponentPattern(formatMatcher, opts, patterns.timePatternCandidates(opts.FractionalSecondDigits), appendItems)
		if !ok {
			return selectedPattern{}, false
		}
		return selectedPattern{kind: patternTime, time: format.Pattern, timeFormat: format}, true
	default:
		return selectedPattern{}, false
	}
}

// Compare complete locale patterns with the independently selected date/time
// combination; this retains localized connectors such as weekday + hour.
func matchCombinedPattern(patterns *patternData, matcher FormatMatcher, opts skeletonOptions, fallback selectedPattern) selectedPattern {
	if len(patterns.combinedCandidates) == 0 {
		return fallback
	}
	combined := combineRangeEndpointPattern(fallback.dateTime, fallback.date, fallback.time)
	candidates := append([]skeletonFormat(nil), patterns.combinedCandidates...)
	if matcher != BasicFormatMatcher {
		for i, candidate := range candidates {
			// Check the original pattern before width adjustment can turn an
			// automatic AM/PM marker into B while retaining an h interval key.
			if matchesClock(opts, candidate) {
				candidates[i] = effectiveFormat(adjustFieldTypes(candidate, opts))
			}
		}
	}

	// Preserve the matched date/time component fields on fallbackFormat rather
	// than re-parsing the rendered combined pattern (which penalizes locale
	// zero-padded patterns like dd/MM/y against numeric options).
	fallbackFormat := mergeCombinedFallbackFormat(combined, fallback.dateFormat, fallback.timeFormat)
	candidates = append(candidates, fallbackFormat)
	best := selectFormat(matcher, opts, candidates)
	if best.Skeleton == "" {
		return fallback
	}
	if matcher != BasicFormatMatcher {
		best = adjustFieldTypes(best, opts)
	}
	best = adjustHourCycle(best, opts.HourCycle)
	if selected, ok := splitCombinedPattern(best); ok {
		return selected
	}
	return fallback
}

func mergeCombinedFallbackFormat(combined string, dateFormat, timeFormat skeletonFormat) skeletonFormat {
	merged := dateFormat
	merged.Pattern = combined
	merged.Skeleton = ""
	merged.PatternHasTimeZoneName = dateFormat.PatternHasTimeZoneName || timeFormat.PatternHasTimeZoneName
	if timeFormat.Hour != "" {
		merged.Hour = timeFormat.Hour
	}
	if timeFormat.HourCycle != "" {
		merged.HourCycle = timeFormat.HourCycle
	}
	if timeFormat.Minute != "" {
		merged.Minute = timeFormat.Minute
	}
	if timeFormat.Second != "" {
		merged.Second = timeFormat.Second
	}
	if timeFormat.DayPeriod != "" {
		merged.DayPeriod = timeFormat.DayPeriod
	}
	if timeFormat.FractionalSecondDigits != 0 {
		merged.FractionalSecondDigits = timeFormat.FractionalSecondDigits
	}
	if timeFormat.TimeZoneName != "" {
		merged.TimeZoneName = timeFormat.TimeZoneName
	}
	return merged
}

// The executable mixed CLDR candidates have one date block and one time
// block. Split at their field boundary while preserving quoted literals.
func splitCombinedPattern(format skeletonFormat) (selectedPattern, bool) {
	raw := format.Pattern
	firstDate, seen, switched := false, false, false
	firstEnd, secondStart := 0, 0
	for i := 0; i < len(raw); {
		if raw[i] == '\'' {
			i = skipQuotedPatternLiteral(raw, i)
			continue
		}
		end := i + 1
		for end < len(raw) && raw[end] == raw[i] {
			end++
		}
		date, clock := isDatePatternField(rune(raw[i])), isTimePatternField(rune(raw[i]))
		if date || clock {
			if !seen {
				firstDate, seen = date, true
			}
			if date != firstDate {
				if !switched {
					secondStart, switched = i, true
				}
			} else {
				if switched {
					return selectedPattern{}, false
				}
				firstEnd = end
			}
		}
		i = end
	}
	if !switched {
		return selectedPattern{}, false
	}
	first, second := raw[:firstEnd], raw[secondStart:]
	date, clock, glue := first, second, "{1}"+raw[firstEnd:secondStart]+"{0}"
	if !firstDate {
		date, clock, glue = second, first, "{0}"+raw[firstEnd:secondStart]+"{1}"
	}
	dateKey, timeKey := "", ""
	for _, field := range format.Skeleton {
		if isDatePatternField(field) {
			dateKey += string(field)
		} else if isTimePatternField(field) {
			timeKey += string(field)
		}
	}
	return selectedPattern{
		kind:       patternDateTime,
		date:       date,
		time:       clock,
		dateTime:   glue,
		dateFormat: effectiveFormat(parseSkeleton(dateKey, date, "")),
		timeFormat: effectiveFormat(parseSkeleton(timeKey, clock, "")),
	}, true
}

func componentDateTimePattern(formats *cldrdate.Patterns, _ skeletonOptions, dateFormat skeletonFormat) string {
	style := ShortStyle
	switch {
	case dateFormat.Month == LongMonthStyle && dateFormat.Weekday != "":
		style = FullStyle
	case dateFormat.Month == LongMonthStyle:
		style = LongStyle
	case dateFormat.Month == ShortMonthStyle || dateFormat.Month == NarrowMonthStyle:
		style = MediumStyle
	}
	return dateTimeStylePattern(formats, style)
}

func styleDateIntervalFormat(patterns *patternData, style Style, formatMatcher FormatMatcher) skeletonFormat {
	opts := patterns.style(style).dateOptions
	format, _ := patterns.matchDate(formatMatcher, opts)
	return format
}

func resolvedTimeStyle(patterns *patternData, style Style, matcher FormatMatcher, cycle HourCycle) skeletonFormat {
	styleFormat := patterns.style(style).timeFormat
	opts := formatOptions(styleFormat)
	opts.DayPeriod = ""
	opts.HourCycle = cycle
	opts.Hour12 = hourCycleImpliesHour12(cycle)
	format, _ := matchComponentPattern(matcher, opts, patterns.timePatternCandidates(opts.FractionalSecondDigits), patterns.formats.AppendItems)
	if hourCycleIs12Hour(styleFormat.HourCycle) != hourCycleIs12Hour(cycle) {
		return format
	}
	// The style itself determines displayed precision. Only reuse the matched
	// interval skeleton if it covers the same fields as the style.
	styleFormat = adjustHourCycle(styleFormat, cycle)
	if sameTimeFields(styleFormat, format) {
		styleFormat.Skeleton = format.Skeleton
	} else {
		styleFormat.Skeleton = ""
	}
	return styleFormat
}

func sameTimeFields(a, b skeletonFormat) bool {
	return (a.Hour == "") == (b.Hour == "") &&
		(a.Minute == "") == (b.Minute == "") &&
		(a.Second == "") == (b.Second == "") &&
		(a.DayPeriod == "") == (b.DayPeriod == "") &&
		(a.TimeZoneName == "") == (b.TimeZoneName == "") &&
		a.FractionalSecondDigits == b.FractionalSecondDigits
}

func stylePatternOptions(pattern string) skeletonOptions {
	return formatOptions(parseSkeleton(pattern, pattern, ""))
}

func formatOptions(format skeletonFormat) skeletonOptions {
	return skeletonOptions{
		Weekday:                format.Weekday,
		Era:                    format.Era,
		Year:                   format.Year,
		Month:                  format.Month,
		Day:                    format.Day,
		Hour:                   format.Hour,
		HourCycle:              format.HourCycle,
		Minute:                 format.Minute,
		Second:                 format.Second,
		DayPeriod:              format.DayPeriod,
		FractionalSecondDigits: format.FractionalSecondDigits,
		TimeZoneName:           format.TimeZoneName,
		Hour12:                 hourCycleImpliesHour12(format.HourCycle),
	}
}

func matcherOptions(resolved ResolvedOptions, uses24Hour bool) skeletonOptions {
	hour12 := resolved.Hour12
	hourCycle := resolved.HourCycle
	if hour12 == nil {
		hour12 = hourCycleImpliesHour12(hourCycle)
		if hour12 == nil {
			hour12 = new(!uses24Hour)
		}
	}
	return skeletonOptions{
		Weekday:                resolved.Weekday,
		Era:                    resolved.Era,
		Year:                   resolved.Year,
		Month:                  resolved.Month,
		Day:                    resolved.Day,
		Hour:                   resolved.Hour,
		HourCycle:              hourCycle,
		Minute:                 resolved.Minute,
		Second:                 resolved.Second,
		DayPeriod:              resolved.DayPeriod,
		FractionalSecondDigits: resolved.FractionalSecondDigits,
		TimeZoneName:           resolved.TimeZoneName,
		Hour12:                 hour12,
	}
}

func dateOnlyMatcherOptions(opts skeletonOptions) skeletonOptions {
	opts.Hour = ""
	opts.HourCycle = ""
	opts.Minute = ""
	opts.Second = ""
	opts.DayPeriod = ""
	opts.FractionalSecondDigits = 0
	opts.TimeZoneName = ""
	opts.Hour12 = nil
	return opts
}

func timeOnlyMatcherOptions(opts skeletonOptions) skeletonOptions {
	opts.Weekday = ""
	opts.Era = ""
	opts.Year = ""
	opts.Month = ""
	opts.Day = ""
	return opts
}

func hasDateMatcherOptions(opts skeletonOptions) bool {
	return opts.Weekday != "" || opts.Era != "" || opts.Year != "" || opts.Month != "" || opts.Day != ""
}

func hasClockMatcherOptions(opts skeletonOptions) bool {
	return opts.Hour != "" || opts.Minute != "" || opts.Second != "" || opts.DayPeriod != "" || opts.FractionalSecondDigits != 0
}

func hasDateFormatOnly(format skeletonFormat) bool {
	return hasDateFormatFields(format) && !hasTimeFormatFields(format)
}

func hasTimeFormatOnly(format skeletonFormat) bool {
	return hasTimeFormatFields(format) && !hasDateFormatFields(format)
}

func hasDateFormatFields(format skeletonFormat) bool {
	return format.Weekday != "" || format.Era != "" || format.Year != "" || format.Month != "" || format.Day != ""
}

func hasTimeFormatFields(format skeletonFormat) bool {
	return format.Hour != "" || format.Minute != "" || format.Second != "" || format.DayPeriod != "" || format.FractionalSecondDigits != 0 || format.TimeZoneName != ""
}

func (p *patternData) matchDate(matcher FormatMatcher, opts skeletonOptions) (skeletonFormat, bool) {
	// ISO data has numeric era intervals without the matching single dates.
	// Append the era to the numeric date to preserve its separators and key.
	if matcher != BasicFormatMatcher && opts.Era != "" && opts.Year != "" && isNumericMonthStyle(opts.Month) {
		key := "GyM"
		if opts.Weekday != "" {
			key += "E"
		}
		if opts.Day != "" {
			key += "d"
		}
		data := p.formats
		base, era := data.AvailableFormats[key[1:]], data.AppendItems["Era"]
		if base != "" && era != "" && data.AvailableFormats[key] == "" && len(data.IntervalFormats[key]) > 0 {
			format := parseSkeleton(key, pattern.FormatIndexed(era, base, "G"), "")
			return effectiveFormat(adjustFieldTypes(format, opts)), true
		}
	}
	format, ok := matchComponentPattern(matcher, opts, p.dateCandidates, p.formats.AppendItems)
	// Replacing a numeric month in place can leave numeric punctuation
	// around the name. Prefer a complete local pattern with exact widths.
	if ok && matcher != BasicFormatMatcher && opts.Month == LongMonthStyle && isNumericMonthStyle(format.Month) {
		pattern := dateStylePattern(p.formats, FullStyle)
		full := parseSkeleton(pattern, pattern, "")
		if scoreBasicFormat(opts, full) == 0 {
			return full, true
		}
	}
	return format, ok
}

func matchComponentPattern(formatMatcher FormatMatcher, opts skeletonOptions, candidates []skeletonFormat, appendItems map[string]string) (skeletonFormat, bool) {
	if len(candidates) == 0 {
		return skeletonFormat{}, false
	}
	format := selectFormat(formatMatcher, opts, candidates)
	// A zone-only pattern can outrank a period or a more precise clock.
	// Let the clock compete with the locale's zone label attached.
	if opts.TimeZoneName != "" && missingClockFields(opts, format) {
		clock := opts
		clock.TimeZoneName = ""
		full := selectFormat(formatMatcher, clock, candidates)
		if full.Pattern != "" && !full.PatternHasTimeZoneName && !missingClockFields(clock, full) {
			full = appendTimeZoneName(full, opts.TimeZoneName, appendItems)
			format = selectFormat(formatMatcher, opts, []skeletonFormat{format, full})
		}
	}
	if formatMatcher != BasicFormatMatcher {
		format = adjustFieldTypes(format, opts)
	}
	if opts.TimeZoneName != "" && format.Pattern != "" && !format.PatternHasTimeZoneName {
		format = appendTimeZoneName(format, opts.TimeZoneName, appendItems)
	}
	format = adjustHourCycle(format, opts.HourCycle)
	format = effectiveFormat(format)
	// A date with a zone label needs no clock. Keep a matching localized
	// zone-only pattern, otherwise supply just the requested zone field.
	if opts.TimeZoneName != "" && !hasClockMatcherOptions(opts) &&
		(format.TimeZoneName != opts.TimeZoneName || hasClockMatcherOptions(formatOptions(format))) {
		field := timeZonePatternField(opts.TimeZoneName)
		format = parseSkeleton(field, field, "")
	}
	return format, format.Pattern != ""
}

func missingClockFields(opts skeletonOptions, f skeletonFormat) bool {
	if opts.DayPeriod != "" && opts.Hour == "" && opts.Minute == "" && opts.Second == "" && opts.FractionalSecondDigits == 0 {
		return f.DayPeriod == "" || f.Hour != "" || f.Minute != ""
	}
	return opts.Hour != "" && f.Hour == "" ||
		opts.Minute != "" && f.Minute == "" ||
		opts.Second != "" && f.Second == "" ||
		opts.FractionalSecondDigits > f.FractionalSecondDigits
}

func effectiveFormat(format skeletonFormat) skeletonFormat {
	effective := parseSkeleton(format.Pattern, format.Pattern, "")
	effective.Skeleton = format.Skeleton
	return effective
}

func (p selectedPattern) applyResolvedComponents(resolved *ResolvedOptions) {
	if p.timeFormat.Hour == "" {
		resolved.HourCycle = ""
		resolved.Hour12 = nil
	}
	if resolved.DateStyle != "" || resolved.TimeStyle != "" {
		return
	}
	dateFormat := p.dateFormat
	timeFormat := p.timeFormat
	resolved.Weekday = dateFormat.Weekday
	resolved.Era = dateFormat.Era
	resolved.Year = dateFormat.Year
	resolved.Month = dateFormat.Month
	resolved.Day = dateFormat.Day
	resolved.DayPeriod = timeFormat.DayPeriod
	resolved.Hour = timeFormat.Hour
	resolved.Minute = timeFormat.Minute
	resolved.Second = timeFormat.Second
	resolved.FractionalSecondDigits = timeFormat.FractionalSecondDigits
	timeZoneName := timeFormat.TimeZoneName
	if timeZoneName == "" {
		timeZoneName = dateFormat.TimeZoneName
	}
	resolved.TimeZoneName = timeZoneName
}

func appendTimeZoneName(format skeletonFormat, style TimeZoneName, appendItems map[string]string) skeletonFormat {
	text := appendItems["Timezone"]
	if text == "" {
		text = "{0} {1}"
	}
	field := timeZonePatternField(style)
	format.Pattern = pattern.FormatIndexed(text, format.Pattern, field)
	format.Skeleton += field
	format.TimeZoneName = style
	format.PatternHasTimeZoneName = true
	return format
}

func insertFractionalSecondField(pattern string, digits int) string {
	field := "." + strings.Repeat("S", digits)
	for i := 0; i < len(pattern); {
		if pattern[i] == '\'' {
			i = skipQuotedPatternLiteral(pattern, i)
			continue
		}
		j := i + 1
		for j < len(pattern) && pattern[j] == pattern[i] {
			j++
		}
		if pattern[i] == 's' {
			return pattern[:j] + field + pattern[j:]
		}
		i = j
	}
	return pattern + field
}

func skipQuotedPatternLiteral(pattern string, start int) int {
	for i := start + 1; i < len(pattern); i++ {
		if pattern[i] != '\'' {
			continue
		}
		if i+1 < len(pattern) && pattern[i+1] == '\'' {
			i++
			continue
		}
		return i + 1
	}
	return len(pattern)
}
