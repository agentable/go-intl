package datetimeformat

import "strings"

const (
	removalPenalty              = 120
	additionPenalty             = 20
	longMorePenalty             = 6
	shortMorePenalty            = 3
	longLessPenalty             = 8
	shortLessPenalty            = 6
	differentNumericTypePenalty = 15
	offsetPenalty               = 1
)

func matchBestFit(opts skeletonOptions, formats []skeletonFormat) skeletonFormat {
	return adjustFieldTypes(selectBestFitFormat(opts, formats), opts)
}

func matchBasic(opts skeletonOptions, formats []skeletonFormat) skeletonFormat {
	return selectBasicFormat(opts, formats)
}

func selectBasicFormat(opts skeletonOptions, formats []skeletonFormat) skeletonFormat {
	if len(formats) == 0 {
		return skeletonFormat{}
	}
	bestFormat := formats[0]
	bestScore := scoreBasicFormat(opts, formats[0])
	for _, format := range formats[1:] {
		candidateScore := scoreBasicFormat(opts, format)
		if candidateScore > bestScore {
			bestScore = candidateScore
			bestFormat = format
		}
	}
	return bestFormat
}

func selectBestFitFormat(opts skeletonOptions, formats []skeletonFormat) skeletonFormat {
	if len(formats) == 0 {
		return skeletonFormat{}
	}
	bestFormat := formats[0]
	bestScore := scoreBestFitFormat(opts, formats[0])
	bestRank := bestFitTieBreakRank(opts, formats[0])
	for _, format := range formats[1:] {
		candidateScore := scoreBestFitFormat(opts, format)
		if candidateScore > bestScore {
			bestScore = candidateScore
			bestFormat = format
			bestRank = bestFitTieBreakRank(opts, format)
			continue
		}
		if candidateScore == bestScore {
			candidateRank := bestFitTieBreakRank(opts, format)
			if candidateRank > bestRank {
				bestFormat = format
				bestRank = candidateRank
			}
		}
	}
	return bestFormat
}

// bestFitTieBreakRank breaks equal-score BestFit ties symmetrically and
// independently of candidate iteration order:
//  1. When a textual month is requested, prefer non-numeric month patterns
//     because adjustFieldTypes cannot widen numeric M/MM into text.
//  2. Prefer exact weekday width match (avoids parens/short weekday overrides).
//  3. Prefer exact month width match.
//  4. Prefer exact era and dayPeriod width matches.
func bestFitTieBreakRank(opts skeletonOptions, format skeletonFormat) int {
	rank := 0
	if opts.Month != "" && !isNumericMonthStyle(opts.Month) && format.Month != "" && canAdjustMonthStyle(format.Pattern, monthPatternFields, opts.Month) {
		rank |= 1 << 4
	}
	if opts.Weekday != "" && format.Weekday == opts.Weekday {
		rank |= 1 << 3
	}
	if opts.Month != "" && format.Month == opts.Month {
		rank |= 1 << 2
	}
	if opts.Era != "" && format.Era == opts.Era {
		rank |= 1 << 1
	}
	if opts.DayPeriod != "" && format.DayPeriod == opts.DayPeriod {
		rank |= 1 << 0
	}
	return rank
}

func adjustFieldTypes(format skeletonFormat, opts skeletonOptions) skeletonFormat {
	adjustNumericField(&format, &format.Year, opts.Year, 'y')
	if opts.Month != "" && format.Month != opts.Month {
		if canAdjustMonthStyle(format.Pattern, monthPatternFields, opts.Month) {
			format.Pattern = adjustNameWidth(format.Pattern, monthPatternFields, opts.Month)
			format.Month = opts.Month
		}
	}
	adjustNumericField(&format, &format.Day, opts.Day, 'd')
	if opts.Weekday != "" && format.Weekday != opts.Weekday {
		format.Pattern = adjustNameWidth(format.Pattern, weekdayPatternFields, MonthStyle(opts.Weekday))
		format.Weekday = opts.Weekday
	}
	if opts.Era != "" && format.Era != opts.Era {
		format.Pattern = adjustPatternFields(format.Pattern, "G", monthPatternWidth('G', MonthStyle(opts.Era)))
		format.Era = opts.Era
	}
	if opts.Hour != "" && format.Hour != opts.Hour {
		format.Pattern = adjustPatternFields(format.Pattern, hourPatternFields, numericPatternWidthFor(hourPatternChar(format.HourCycle), opts.Hour))
		format.Hour = opts.Hour
	}
	if opts.DayPeriod != "" && format.DayPeriod != opts.DayPeriod {
		format.Pattern = adjustPatternFields(format.Pattern, dayPeriodPatternFields, monthPatternWidth('B', MonthStyle(opts.DayPeriod)))
		format.DayPeriod = opts.DayPeriod
	}
	if opts.FractionalSecondDigits != 0 && format.FractionalSecondDigits != opts.FractionalSecondDigits {
		format.Pattern = adjustPatternFields(format.Pattern, "S", repeatedField('S', opts.FractionalSecondDigits))
		format.FractionalSecondDigits = opts.FractionalSecondDigits
	}
	if opts.TimeZoneName != "" && format.TimeZoneName != opts.TimeZoneName {
		format.Pattern = adjustPatternFields(format.Pattern, timeZoneNamePatternFields, timeZonePatternField(opts.TimeZoneName))
		format.TimeZoneName = opts.TimeZoneName
	}
	return format
}

func adjustHourCycle(format skeletonFormat, cycle HourCycle) skeletonFormat {
	if cycle == "" || format.Hour == "" {
		return format
	}
	char := hourPatternChar(cycle)
	needsRewrite := false
	for i := 0; i < len(format.Pattern); {
		run := nextPatternRun(format.Pattern, i)
		if !run.quoted && strings.IndexByte(hourPatternFields, run.char) >= 0 && run.char != char {
			needsRewrite = true
			break
		}
		i = run.end
	}
	if !needsRewrite {
		format.HourCycle = cycle
		return format
	}
	out := []byte(format.Pattern)
	for i := 0; i < len(out); {
		run := nextPatternRun(format.Pattern, i)
		if !run.quoted && strings.IndexByte(hourPatternFields, run.char) >= 0 {
			for j := i; j < run.end; j++ {
				out[j] = char
			}
		}
		i = run.end
	}
	format.Pattern = string(out)
	format.HourCycle = cycle
	return format
}

func adjustNumericField(format *skeletonFormat, current *NumericStyle, requested NumericStyle, char byte) {
	if requested == "" || *current == requested {
		return
	}
	format.Pattern = adjustPatternFields(format.Pattern, string(char), numericPatternWidthFor(char, requested))
	*current = requested
}

// Month and weekday letters encode grammatical context independently of width.
func adjustNameWidth(pattern, fields string, style MonthStyle) string {
	for i := range len(fields) {
		if strings.IndexByte(pattern, fields[i]) >= 0 {
			pattern = adjustPatternFields(pattern, fields[i:i+1], monthPatternWidth(fields[i], style))
		}
	}
	return pattern
}

func adjustPatternFields(pattern, chars, replacement string) string {
	out := make([]byte, 0, len(pattern)+len(replacement))
	for i := 0; i < len(pattern); {
		run := nextPatternRun(pattern, i)
		if !run.quoted && strings.IndexByte(chars, run.char) >= 0 {
			out = append(out, replacement...)
		} else {
			out = append(out, pattern[i:run.end]...)
		}
		i = run.end
	}
	return string(out)
}

func numericPatternWidthFor(char byte, style NumericStyle) string {
	if style == TwoDigitFieldStyle {
		return repeatedField(char, 2)
	}
	return string(char)
}

func monthPatternWidth(char byte, style MonthStyle) string {
	return repeatedField(char, monthStyleWidth(style))
}

func repeatedField(char byte, length int) string {
	return strings.Repeat(string(char), length)
}

func canAdjustMonthStyle(pattern, chars string, requested MonthStyle) bool {
	width, ok := firstPatternFieldWidth(pattern, chars)
	if !ok {
		return true
	}
	have := monthWidthStyle(width)
	return !isNumericMonthStyle(have) || isNumericMonthStyle(requested)
}

func firstPatternFieldWidth(pattern, chars string) (int, bool) {
	for i := 0; i < len(pattern); {
		run := nextPatternRun(pattern, i)
		if !run.quoted && strings.IndexByte(chars, run.char) >= 0 {
			return run.width, true
		}
		i = run.end
	}
	return 0, false
}

func hourPatternChar(hourCycle HourCycle) byte {
	switch hourCycle {
	case H11HourCycle:
		return 'K'
	case H12HourCycle:
		return 'h'
	case H23HourCycle:
		return 'H'
	case H24HourCycle:
		return 'k'
	default:
		return 'h'
	}
}

func scoreBasicFormat(opts skeletonOptions, format skeletonFormat) int {
	score := scoreBasicField(MonthStyle(opts.Weekday), MonthStyle(format.Weekday))
	score += scoreBasicField(MonthStyle(opts.Era), MonthStyle(format.Era))
	score += scoreBasicField(MonthStyle(opts.Year), MonthStyle(format.Year))
	score += scoreBasicField(opts.Month, format.Month)
	score += scoreBasicField(MonthStyle(opts.Day), MonthStyle(format.Day))
	score += scoreBasicField(MonthStyle(opts.DayPeriod), MonthStyle(format.DayPeriod))
	score += scoreBasicField(MonthStyle(opts.Hour), MonthStyle(format.Hour))
	score += scoreBasicField(MonthStyle(opts.Minute), MonthStyle(format.Minute))
	score += scoreBasicField(MonthStyle(opts.Second), MonthStyle(format.Second))
	score += scoreFractionalSecondDigits(opts.FractionalSecondDigits, format.FractionalSecondDigits)
	score += scoreTimeZoneNameField(opts.TimeZoneName, format.TimeZoneName)
	return score
}

func scoreBasicField(want, have MonthStyle) int {
	if fieldScore := scoreField(want != "", have != ""); fieldScore != 0 || want == "" || have == "" {
		return fieldScore
	}
	if want == have {
		return 0
	}
	return -stylePenalty(styleIndex(want), styleIndex(have))
}

func scoreBestFitFormat(opts skeletonOptions, format skeletonFormat) int {
	score := 0
	score += scoreHourCycleField(opts.Hour12, format.HourCycle)
	score += scoreStyleField(MonthStyle(opts.Weekday), MonthStyle(format.Weekday))
	score += scoreStyleField(MonthStyle(opts.Era), MonthStyle(format.Era))
	score += scoreNumericField(opts.Year, format.Year)
	score += scoreStyleField(opts.Month, format.Month)
	score += scoreNumericField(opts.Day, format.Day)
	score += scoreStyleField(MonthStyle(opts.DayPeriod), MonthStyle(format.DayPeriod))
	score += scoreNumericField(opts.Hour, format.Hour)
	score += scoreNumericField(opts.Minute, format.Minute)
	score += scoreNumericField(opts.Second, format.Second)
	score += scoreFractionalSecondDigits(opts.FractionalSecondDigits, format.FractionalSecondDigits)
	score += scoreTimeZoneNameField(opts.TimeZoneName, format.TimeZoneName)
	return score
}

func scoreHourCycleField(want12 *bool, have HourCycle) int {
	if want12 == nil || have == "" || *want12 == hourCycleIs12Hour(have) {
		return 0
	}
	return -removalPenalty
}

func hourCycleIs12Hour(hourCycle HourCycle) bool {
	return hourCycle == H11HourCycle || hourCycle == H12HourCycle
}

func scoreStyleField(want, have MonthStyle) int {
	if want != "" && have != "" && isNumericMonthStyle(want) != isNumericMonthStyle(have) {
		return -differentNumericTypePenalty
	}
	return scoreBasicField(want, have)
}

func scoreNumericField(want, have NumericStyle) int {
	if fieldScore := scoreField(want != "", have != ""); fieldScore != 0 || want == "" || have == "" {
		return fieldScore
	}
	if want == have {
		return 0
	}
	return -differentNumericTypePenalty
}

func scoreTimeZoneNameField(want, have TimeZoneName) int {
	if fieldScore := scoreField(want != "", have != ""); fieldScore != 0 || want == "" || have == "" {
		return fieldScore
	}
	if want == have {
		return 0
	}
	switch want {
	case ShortTimeZoneName, ShortGenericTimeZoneName:
		switch {
		case have == ShortOffsetTimeZoneName:
			return -offsetPenalty
		case have == LongOffsetTimeZoneName:
			return -(offsetPenalty + shortMorePenalty)
		case want == ShortTimeZoneName && have == LongTimeZoneName:
			return -shortMorePenalty
		case want == ShortGenericTimeZoneName && have == LongGenericTimeZoneName:
			return -shortMorePenalty
		default:
			return -removalPenalty
		}
	case ShortOffsetTimeZoneName:
		if have == LongOffsetTimeZoneName {
			return -shortMorePenalty
		}
	case LongTimeZoneName, LongGenericTimeZoneName:
		switch {
		case have == LongOffsetTimeZoneName:
			return -offsetPenalty
		case have == ShortOffsetTimeZoneName:
			return -(offsetPenalty + longLessPenalty)
		case want == LongTimeZoneName && have == ShortTimeZoneName:
			return -longLessPenalty
		case want == LongGenericTimeZoneName && have == ShortGenericTimeZoneName:
			return -longLessPenalty
		default:
			return -removalPenalty
		}
	case LongOffsetTimeZoneName:
		if have == ShortOffsetTimeZoneName {
			return -longLessPenalty
		}
	}
	return -removalPenalty
}

func scoreFractionalSecondDigits(want, have int) int {
	if fieldScore := scoreField(want != 0, have != 0); fieldScore != 0 || want == 0 || have == 0 {
		return fieldScore
	}
	if want == have {
		return 0
	}
	return -stylePenalty(want-1, have-1)
}

func scoreField(want, have bool) int {
	switch {
	case want && !have:
		return -removalPenalty
	case !want && have:
		return -additionPenalty
	default:
		return 0
	}
}

func isNumericMonthStyle(style MonthStyle) bool {
	return style == NumericMonthStyle || style == TwoDigitMonthStyle
}

func styleIndex(style MonthStyle) int {
	switch style {
	case TwoDigitMonthStyle:
		return 0
	case NumericMonthStyle:
		return 1
	case NarrowMonthStyle:
		return 2
	case ShortMonthStyle:
		return 3
	case LongMonthStyle:
		return 4
	default:
		return 0
	}
}

func stylePenalty(wantIndex, haveIndex int) int {
	delta := wantIndex - haveIndex
	if delta < 0 {
		if delta == -1 {
			return shortMorePenalty
		}
		return longMorePenalty
	}
	if delta == 1 {
		return shortLessPenalty
	}
	return longLessPenalty
}
