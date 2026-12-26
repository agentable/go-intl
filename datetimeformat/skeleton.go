package datetimeformat

import "strings"

const (
	monthPatternFields        = "ML"
	weekdayPatternFields      = "Eec"
	hourPatternFields         = "hHkK"
	dayPeriodPatternFields    = "abB"
	timeZoneNamePatternFields = "zZOvVxX"
)

var monthWidthStyles = [...]MonthStyle{
	NumericMonthStyle,
	TwoDigitMonthStyle,
	ShortMonthStyle,
	LongMonthStyle,
	NarrowMonthStyle,
}

func timeZonePatternField(style TimeZoneName) string {
	switch style {
	case ShortTimeZoneName:
		return "z"
	case LongTimeZoneName:
		return "zzzz"
	case ShortOffsetTimeZoneName:
		return "O"
	case LongOffsetTimeZoneName:
		return "OOOO"
	case ShortGenericTimeZoneName:
		return "v"
	case LongGenericTimeZoneName:
		return "vvvv"
	default:
		return "z"
	}
}

type skeletonOptions struct {
	Weekday                FieldStyle
	Era                    FieldStyle
	Year                   NumericStyle
	Month                  MonthStyle
	Day                    NumericStyle
	Hour                   NumericStyle
	HourCycle              HourCycle
	Minute                 NumericStyle
	Second                 NumericStyle
	DayPeriod              FieldStyle
	FractionalSecondDigits int
	TimeZoneName           TimeZoneName
	Hour12                 *bool
}

type skeletonFormat struct {
	Pattern                string
	Skeleton               string
	PatternHasTimeZoneName bool
	Era                    FieldStyle
	Year                   NumericStyle
	Month                  MonthStyle
	Day                    NumericStyle
	Weekday                FieldStyle
	Hour                   NumericStyle
	HourCycle              HourCycle
	Minute                 NumericStyle
	Second                 NumericStyle
	DayPeriod              FieldStyle
	FractionalSecondDigits int
	TimeZoneName           TimeZoneName
}

func parseSkeleton(skeleton, pattern string, hourCycle HourCycle) skeletonFormat {
	format := skeletonFormat{
		Skeleton:               skeleton,
		Pattern:                pattern,
		PatternHasTimeZoneName: patternHasTimeZoneName(pattern),
	}
	for i := 0; i < len(skeleton); {
		run := nextPatternRun(skeleton, i)
		if !run.quoted {
			applySkeletonToken(&format, run.char, run.width)
		}
		i = run.end
	}
	if hourCycle != "" {
		format.HourCycle = hourCycle
	}
	return format
}

func patternHasTimeZoneName(pattern string) bool {
	for i := 0; i < len(pattern); {
		run := nextPatternRun(pattern, i)
		if !run.quoted && strings.IndexByte(timeZoneNamePatternFields, run.char) >= 0 {
			return true
		}
		i = run.end
	}
	return false
}

type patternRun struct {
	char   byte
	width  int
	end    int
	quoted bool
}

func nextPatternRun(s string, start int) patternRun {
	if s[start] == '\'' {
		return patternRun{end: skipQuotedPatternLiteral(s, start), quoted: true}
	}
	end := start + 1
	for end < len(s) && s[end] == s[start] {
		end++
	}
	return patternRun{char: s[start], width: end - start, end: end}
}

func applySkeletonToken(format *skeletonFormat, char byte, length int) {
	switch char {
	case 'G':
		format.Era = textStyle(length)
	case 'y', 'Y', 'u', 'U', 'r':
		format.Year = numericStyle(length)
	case 'M', 'L':
		format.Month = monthWidthStyle(length)
	case 'd':
		format.Day = numericStyle(length)
	case 'E', 'e', 'c':
		format.Weekday = textStyle(length)
	case 'h':
		format.Hour = numericStyle(length)
		format.HourCycle = H12HourCycle
	case 'H':
		format.Hour = numericStyle(length)
		format.HourCycle = H23HourCycle
	case 'K':
		format.Hour = numericStyle(length)
		format.HourCycle = H11HourCycle
	case 'k':
		format.Hour = numericStyle(length)
		format.HourCycle = H24HourCycle
	case 'm':
		format.Minute = numericStyle(length)
	case 's':
		format.Second = numericStyle(length)
	case 'S':
		format.FractionalSecondDigits = length
	case 'B':
		format.DayPeriod = textStyle(length)
	case 'z':
		format.TimeZoneName = timeZoneNameStyle(length)
	case 'Z', 'O', 'X', 'x':
		format.TimeZoneName = offsetTimeZoneNameStyle(length)
	case 'v', 'V':
		format.TimeZoneName = genericTimeZoneNameStyle(length)
	case 'Q', 'q':
		// Quarter tokens are recognized so skeletons carrying them remain parseable.
	}
}

func numericStyle(length int) NumericStyle {
	if length == 2 {
		return TwoDigitFieldStyle
	}
	return NumericFieldStyle
}

func monthWidthStyle(length int) MonthStyle {
	if length >= 1 && length <= len(monthWidthStyles) {
		return monthWidthStyles[length-1]
	}
	return NarrowMonthStyle
}

func monthStyleWidth(style MonthStyle) int {
	for idx, known := range monthWidthStyles {
		if style == known {
			return idx + 1
		}
	}
	return 1
}

func textStyle(length int) FieldStyle {
	switch length {
	case 4:
		return LongFieldStyle
	case 5:
		return NarrowFieldStyle
	default:
		return ShortFieldStyle
	}
}

func timeZoneNameStyle(length int) TimeZoneName {
	if length == 4 {
		return LongTimeZoneName
	}
	return ShortTimeZoneName
}

func offsetTimeZoneNameStyle(length int) TimeZoneName {
	if length == 4 {
		return LongOffsetTimeZoneName
	}
	return ShortOffsetTimeZoneName
}

func genericTimeZoneNameStyle(length int) TimeZoneName {
	if length == 4 {
		return LongGenericTimeZoneName
	}
	return ShortGenericTimeZoneName
}
