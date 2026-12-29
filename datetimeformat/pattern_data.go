package datetimeformat

import (
	"maps"
	"slices"
	"strings"
	"sync"

	cldrdate "github.com/agentable/go-intl/internal/cldr/date"
	"github.com/agentable/go-intl/internal/pattern"
)

// Calendar patterns and each candidate list are read-only after publication.
type patternData struct {
	formats                  *cldrdate.Patterns
	combinedCandidates       []skeletonFormat
	dateCandidates           []skeletonFormat
	timeCandidates           []skeletonFormat
	fractionalOnce           [3]sync.Once
	fractionalTimeCandidates [3][]skeletonFormat
	styleOptions             [4]stylePatternData
}

type stylePatternData struct {
	dateOptions     skeletonOptions
	timeFormat      skeletonFormat
	dateProgram     patternProgram
	dateTimeProgram pattern.Pattern
}

var patternDataCache sync.Map // map[*cldrdate.Patterns]func() *patternData

// Identical CLDR rows share a pointer, even across locales. Localized
// names stay on the formatter and never enter the compiled pattern cache.
func patternDataFor(formats *cldrdate.Patterns) *patternData {
	if formats.AvailableFormats == nil {
		return buildPatternData(formats)
	}
	load, ok := patternDataCache.Load(formats)
	if !ok {
		// Publish the initializer before concurrent callers start compiling.
		load, _ = patternDataCache.LoadOrStore(formats, sync.OnceValue(func() *patternData {
			return buildPatternData(formats)
		}))
	}
	return load.(func() *patternData)()
}

func buildPatternData(formats *cldrdate.Patterns) *patternData {
	candidates := availableFormatCandidates(formats)
	data := &patternData{
		formats:            formats,
		combinedCandidates: filterFormats(candidates, func(f skeletonFormat) bool { return hasDateFormatFields(f) && hasTimeFormatFields(f) }),
		dateCandidates:     filterFormats(candidates, hasDateFormatOnly),
		timeCandidates:     filterFormats(candidates, hasTimeFormatOnly),
	}
	for idx, style := range dateTimeStyles {
		dp := dateStylePattern(formats, style)
		tp := timeStylePattern(formats, style)
		dtp := dateTimeStylePattern(formats, style)
		data.styleOptions[idx] = stylePatternData{
			dateOptions:     stylePatternOptions(dp),
			timeFormat:      parseSkeleton(tp, tp, ""),
			dateProgram:     compilePatternProgram(dp),
			dateTimeProgram: compileDateTimeProgram(dtp),
		}
	}
	return data
}

func availableFormatCandidates(data *cldrdate.Patterns) []skeletonFormat {
	keys := slices.Sorted(maps.Keys(data.AvailableFormats))

	formats := make([]skeletonFormat, len(keys), len(keys)+11)
	for i, skeleton := range keys {
		pattern := data.AvailableFormats[skeleton]
		formats[i] = parseSkeleton(skeleton, pattern, "")
	}
	// ICU's canonical items supply fields missing from availableFormats. Locale
	// patterns precede these fallbacks so equal scores retain localized literals.
	for _, field := range []string{"G", "y", "L", "d", "E", "B", "H", "m", "s", "S", "v"} {
		if _, ok := data.AvailableFormats[field]; ok {
			continue
		}
		formats = append(formats, parseSkeleton(field, field, ""))
	}
	return formats
}

func (d *patternData) timePatternCandidates(digits int) []skeletonFormat {
	if digits < 1 || digits > len(d.fractionalTimeCandidates) {
		return d.timeCandidates
	}
	i := digits - 1
	d.fractionalOnce[i].Do(func() {
		d.fractionalTimeCandidates[i] = appendFractionalSecondCandidates(d.timeCandidates, digits)
	})
	return d.fractionalTimeCandidates[i]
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
	// Each filtered list stays cached for the lifetime of the locale.
	count := 0
	for _, format := range formats {
		if keep(format) {
			count++
		}
	}
	out := make([]skeletonFormat, 0, count)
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
