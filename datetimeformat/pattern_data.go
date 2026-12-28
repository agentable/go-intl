package datetimeformat

import (
	"maps"
	"slices"
	"strings"
	"sync"

	cldrdate "github.com/agentable/go-intl/internal/cldr/date"
	"github.com/agentable/go-intl/internal/pattern"
)

// The calendar and its derived patterns are read-only once cached by locale.
type patternData struct {
	gregorian                *cldrdate.Gregorian
	combinedCandidates       []skeletonFormat
	dateCandidates           []skeletonFormat
	timeCandidates           []skeletonFormat
	fractionalTimeCandidates [3][]skeletonFormat
	styleOptions             [4]stylePatternData
}

type stylePatternData struct {
	dateOptions     skeletonOptions
	timeFormat      skeletonFormat
	dateProgram     patternProgram
	dateTimeProgram pattern.Pattern
}

var patternDataCache sync.Map

func patternDataFor(loc cldrdate.Locale) *patternData {
	if loc == cldrdate.Undefined {
		return buildPatternData(&cldrdate.Gregorian{})
	}
	if data, ok := patternDataCache.Load(loc); ok {
		return data.(*patternData)
	}
	data := buildPatternData(cldrdate.GregorianView(loc))
	actual, _ := patternDataCache.LoadOrStore(loc, data)
	return actual.(*patternData)
}

func buildPatternData(gregorian *cldrdate.Gregorian) *patternData {
	formats := availableFormatCandidates(gregorian)
	data := &patternData{
		gregorian:          gregorian,
		combinedCandidates: filterFormats(formats, func(f skeletonFormat) bool { return hasDateFormatFields(f) && hasTimeFormatFields(f) }),
		dateCandidates:     filterFormats(formats, hasDateFormatOnly),
		timeCandidates:     filterFormats(formats, hasTimeFormatOnly),
	}
	for i := range data.fractionalTimeCandidates {
		data.fractionalTimeCandidates[i] = appendFractionalSecondCandidates(data.timeCandidates, i+1)
	}
	for idx, style := range dateTimeStyles {
		dp := dateStylePattern(gregorian, style)
		tp := timeStylePattern(gregorian, style)
		dtp := dateTimeStylePattern(gregorian, style)
		data.styleOptions[idx] = stylePatternData{
			dateOptions:     stylePatternOptions(dp),
			timeFormat:      parseSkeleton(tp, tp, ""),
			dateProgram:     compilePatternProgram(dp),
			dateTimeProgram: compileDateTimeProgram(dtp),
		}
	}
	return data
}

func availableFormatCandidates(gregorian *cldrdate.Gregorian) []skeletonFormat {
	keys := slices.Sorted(maps.Keys(gregorian.AvailableFormats))

	formats := make([]skeletonFormat, len(keys), len(keys)+11)
	for i, skeleton := range keys {
		pattern := gregorian.AvailableFormats[skeleton]
		formats[i] = parseSkeleton(skeleton, pattern, "")
	}
	// ICU's canonical items supply fields missing from availableFormats. Locale
	// patterns precede these fallbacks so equal scores retain localized literals.
	for _, field := range []string{"G", "y", "L", "d", "E", "B", "H", "m", "s", "S", "v"} {
		formats = append(formats, parseSkeleton(field, field, ""))
	}
	return formats
}

func (d *patternData) timePatternCandidates(digits int) []skeletonFormat {
	if digits >= 1 && digits <= len(d.fractionalTimeCandidates) {
		return d.fractionalTimeCandidates[digits-1]
	}
	return d.timeCandidates
}

func (d *patternData) style(style Style) stylePatternData {
	return d.styleOptions[dateTimeStyleIndex(style)]
}

var dateTimeStyles = [...]Style{
	FullStyle,
	LongStyle,
	MediumStyle,
	ShortStyle,
}

const defaultDateTimeStyleIndex = 2

func dateTimeStyleIndex(style Style) int {
	if idx, ok := knownDateTimeStyleIndex(style); ok {
		return idx
	}
	return defaultDateTimeStyleIndex
}

func knownDateTimeStyleIndex(style Style) (int, bool) {
	for idx, known := range dateTimeStyles {
		if style == known {
			return idx, true
		}
	}
	return 0, false
}

func filterFormats(formats []skeletonFormat, keep func(skeletonFormat) bool) []skeletonFormat {
	out := make([]skeletonFormat, 0, len(formats))
	for _, format := range formats {
		if keep(format) {
			out = append(out, format)
		}
	}
	return out
}

func appendFractionalSecondCandidates(formats []skeletonFormat, digits int) []skeletonFormat {
	out := make([]skeletonFormat, 0, len(formats)*2)
	out = append(out, formats...)
	field := strings.Repeat("S", digits)
	for _, format := range formats {
		if format.Second == "" || format.FractionalSecondDigits != 0 {
			continue
		}
		withFraction := format
		withFraction.Skeleton += field
		withFraction.Pattern = insertFractionalSecondField(format.Pattern, digits)
		withFraction.FractionalSecondDigits = digits
		out = append(out, withFraction)
	}
	// Basic matching keeps the selected width. The base candidates already include S.
	if digits > 1 {
		out = append(out, parseSkeleton(field, field, ""))
	}
	return out
}
