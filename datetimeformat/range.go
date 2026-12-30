package datetimeformat

import (
	"strings"
	"time"
	"unicode"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/numbering"
	"github.com/agentable/go-intl/internal/pattern"
)

func (f *DateTimeFormat) ensureRangeRecord() *rangePatternRecord {
	if f.patterns == nil {
		return &f.rangeRecord
	}
	f.rangeOnce.Do(func() {
		record := newRangePatternRecord(f.pattern, f.patterns, f.formatMatcher)
		if f.fractionalDecimal != "" {
			for i, program := range record.dateFallbacks {
				if i > 0 && len(program) > 0 && len(record.dateFallbacks[i-1]) > 0 && &program[0] == &record.dateFallbacks[i-1][0] {
					continue
				}
				program.localizeFractionalSeparators(f.fractionalDecimal)
			}
			for _, program := range record.timeFields {
				for i := 1; i < len(program); i++ {
					localizeFractionalSeparator(&program[i-1].token, program[i].token, f.fractionalDecimal)
				}
			}
		}
		f.rangeRecord = record
	})
	return &f.rangeRecord
}

// AppendFormatRange appends the formatted date/time interval for start..end to dst.
func (f *DateTimeFormat) AppendFormatRange(dst []byte, start, end time.Time) []byte {
	start = normalizeInstant(start)
	end = normalizeInstant(end)
	return f.appendRange(dst, f.selectRange(start, end))
}

// FormatRange formats a date/time interval for start..end.
func (f *DateTimeFormat) FormatRange(start, end time.Time) string {
	var scratch [64]byte
	return string(f.AppendFormatRange(scratch[:0], start, end))
}

// FormatRangeToParts formats a date/time interval into typed range parts.
func (f *DateTimeFormat) FormatRangeToParts(start, end time.Time) []RangePart {
	start = normalizeInstant(start)
	end = normalizeInstant(end)
	return f.formatRangeParts(f.selectRange(start, end))
}

func (f *DateTimeFormat) formatRangeParts(r normalizedRange) []RangePart {
	pat := &f.pattern
	if r.relation.equal {
		return rangeParts(pat.parts(f, r.startLocal), intl.Shared)
	}
	if program := r.relation.program; program != nil {
		if pat.kind == patternDateTime {
			dateParts := rangeParts(pat.dateProgram.parts(f, r.startLocal), intl.Shared)
			timeParts := program.parts(f, r.startLocal, r.endLocal)
			return interpolateRangeParts(pat.dateTimeProgram, dateParts, timeParts)
		}
		return program.parts(f, r.startLocal, r.endLocal)
	}
	if program := r.relation.fallbackProgram; program != nil {
		return f.fallbackRangeParts(program.parts(f, r.startLocal), program.parts(f, r.endLocal))
	}
	return f.fallbackRangeParts(pat.parts(f, r.startLocal), pat.parts(f, r.endLocal))
}

func (f *DateTimeFormat) appendRange(dst []byte, r normalizedRange) []byte {
	pattern := &f.pattern
	if r.relation.equal {
		return pattern.appendTo(f, dst, r.startLocal)
	}
	if program := r.relation.program; program != nil {
		if pattern.kind == patternDateTime {
			var dateScratch [64]byte
			var timeScratch [64]byte
			date := pattern.dateProgram.appendTo(f, dateScratch[:0], r.startLocal)
			time := program.appendTo(f, timeScratch[:0], r.startLocal, r.endLocal)
			return appendDateTimeProgram(dst, pattern.dateTimeProgram, date, time)
		}
		return program.appendTo(f, dst, r.startLocal, r.endLocal)
	}
	var startScratch [64]byte
	var endScratch [64]byte
	var start, end []byte
	if r.relation.fallbackProgram != nil {
		start = r.relation.fallbackProgram.appendTo(f, startScratch[:0], r.startLocal)
		end = r.relation.fallbackProgram.appendTo(f, endScratch[:0], r.endLocal)
	} else {
		start = pattern.appendTo(f, startScratch[:0], r.startLocal)
		end = pattern.appendTo(f, endScratch[:0], r.endLocal)
	}
	return f.ensureRangeRecord().fallback.appendTo(dst, start, end)
}

type normalizedRange struct {
	startLocal localTime
	endLocal   localTime
	relation   rangeRelation
}

func (f *DateTimeFormat) selectRange(start, end time.Time) normalizedRange {
	_, startLocal := gregoryTimeInLocation(start, f.location)
	if start.Equal(end) {
		return normalizedRange{startLocal: startLocal, relation: rangeRelation{equal: true}}
	}
	_, endLocal := gregoryTimeInLocation(end, f.location)
	var relation rangeRelation
	record := f.ensureRangeRecord()
	switch f.pattern.kind {
	case patternDate:
		relation = record.dateRelation(startLocal, endLocal)
	case patternTime, patternDateTime:
		relation = record.timeRelation(f, startLocal, endLocal)
		// A generic zone name can fall back to an offset that changes
		// between endpoints. In that case render both complete times.
		for _, step := range relation.program {
			if step.source != intl.Shared {
				continue
			}
			if key := intervalFieldKey(step.token.field); key == 'v' || key == 'z' {
				a, _ := f.patternTokenPart(step.token, startLocal)
				b, _ := f.patternTokenPart(step.token, endLocal)
				if a.Value != b.Value {
					relation.program = nil
					break
				}
			}
		}
	case patternNone:
	}
	return normalizedRange{
		startLocal: startLocal,
		endLocal:   endLocal,
		relation:   relation,
	}
}

func (p intervalProgram) parts(f *DateTimeFormat, start, end localTime) []RangePart {
	parts := make([]RangePart, 0, len(p))
	for _, step := range p {
		token := step.token
		if token.literal != "" {
			parts = appendRangeLiteralPart(parts, token.literal, step.source)
			continue
		}
		part, ok := f.patternTokenPart(token, step.time(start, end))
		if ok {
			if step.localizeMonth {
				part.Value = numbering.LocalizeDigits(part.Value, f.resolved.NumberingSystem)
			}
			parts = append(parts, RangePart{Type: part.Type, Value: part.Value, Source: step.source})
		} else {
			parts = trimTrailingRangeLiteralSpace(parts)
		}
	}
	return parts
}

func (p intervalProgram) appendTo(f *DateTimeFormat, dst []byte, start, end localTime) []byte {
	for _, step := range p {
		token := step.token
		if token.literal != "" {
			dst = append(dst, token.literal...)
			continue
		}
		if step.localizeMonth && !f.digits.IsASCII() {
			name := monthName(f.gregorian, step.time(start, end).Month, token.width, f.digits, token.field == 'L')
			dst = f.digits.AppendLocalized(dst, name)
			continue
		}
		var ok bool
		dst, ok = f.appendPatternToken(dst, token, step.time(start, end))
		if !ok {
			dst = trimTrailingSpaceBytes(dst)
		}
	}
	return dst
}

type intervalStep struct {
	token         patternToken
	source        intl.RangeSource
	endpoint      intervalEndpoint
	localizeMonth bool
}

type intervalProgram []intervalStep

type intervalEndpoint uint8

const (
	intervalStart intervalEndpoint = iota
	intervalEnd
)

func (s intervalStep) time(start, end localTime) localTime {
	if s.endpoint == intervalEnd {
		return end
	}
	return start
}

func compileIntervalPattern(pattern string) intervalProgram {
	tokens := compilePatternProgram(pattern)
	steps := make(intervalProgram, len(tokens))
	var counts [128]uint8
	for i, token := range tokens {
		steps[i].token = token
		if token.field != 0 {
			if key := intervalFieldKey(token.field); key >= 0 && key < 128 {
				counts[key]++
			}
		}
	}
	var seen [128]uint8
	previousSource := intl.Shared
	previousOK := false
	for i := range steps {
		token := steps[i].token
		if token.field != 0 {
			key := intervalFieldKey(token.field)
			var count, occ int
			if key >= 0 && key < 128 {
				seen[key]++
				count = int(counts[key])
				occ = int(seen[key])
			}
			source := intervalOccurrenceSource(count, occ)
			steps[i].source = source
			steps[i].endpoint = intervalStart
			if source == intl.EndRange {
				steps[i].endpoint = intervalEnd
			}
			previousSource, previousOK = source, true
			continue
		}

		nextSource, nextOK := nextIntervalFieldSource(steps[i+1:], &counts, &seen)
		steps[i].source = surroundingIntervalSource(previousSource, previousOK, nextSource, nextOK)
	}
	steps.shareDateUnit()
	return steps
}

// A single trailing unit in d–d日, M–M月 or y–y年 applies to both fields.
// In d日～d日 the first unit is part of the separator token.
func (p intervalProgram) shareDateUnit() {
	last := len(p) - 1
	if last < 3 || p[last-3].source != intl.StartRange || p[last-1].source != intl.EndRange {
		return
	}
	field, unit := intervalFieldKey(p[last-1].token.field), p[last].token.literal
	if intervalFieldKey(p[last-3].token.field) != field || strings.HasPrefix(p[last-2].token.literal, unit) {
		return
	}
	if field == 'd' && unit == "日" || field == 'M' && unit == "月" || field == 'y' && unit == "年" {
		p[last].source = intl.Shared
	}
}

func (p intervalProgram) shareClockUnit(single patternProgram) {
	last := len(p) - 1
	if last < 1 || p[last].source != intl.EndRange || p[last].token.literal == "" {
		return
	}
	unit := p[last].token.literal
	// An attached hour unit like 시 also appears on a single hour.
	// An inflection specific to the range end can differ from that form.
	if strings.TrimLeftFunc(unit, unicode.IsSpace) == unit {
		end := len(single) - 1
		if end < 1 || single[end].literal != unit || intervalFieldKey(single[end-1].field) != 'h' ||
			intervalFieldKey(p[last-1].token.field) != 'h' {
			return
		}
	}
	// A unit repeated before the separator belongs to each endpoint.
	for i := 1; i < last; i++ {
		if p[i-1].source == intl.StartRange && strings.HasPrefix(p[i].token.literal, unit) {
			return
		}
	}
	p[last].source = intl.Shared
}

func nextIntervalFieldSource(steps []intervalStep, counts, seen *[128]uint8) (intl.RangeSource, bool) {
	for _, step := range steps {
		token := step.token
		if token.field == 0 {
			continue
		}
		key := intervalFieldKey(token.field)
		if key >= 0 && key < 128 {
			return intervalOccurrenceSource(int(counts[key]), int(seen[key])+1), true
		}
		return intervalOccurrenceSource(0, 1), true
	}
	return "", false
}

func intervalOccurrenceSource(count, occurrence int) intl.RangeSource {
	if count <= 1 {
		return intl.Shared
	}
	if occurrence == 1 {
		return intl.StartRange
	}
	return intl.EndRange
}

func surroundingIntervalSource(previous intl.RangeSource, previousOK bool, next intl.RangeSource, nextOK bool) intl.RangeSource {
	switch {
	case previousOK && nextOK && previous == next:
		return previous
	case previousOK && nextOK:
		return intl.Shared
	case previousOK:
		return previous
	case nextOK:
		return next
	default:
		return intl.Shared
	}
}

func intervalFieldKey(field rune) rune {
	switch field {
	case 'L':
		return 'M'
	case 'e', 'c':
		return 'E'
	case 'H', 'K', 'k':
		return 'h'
	case 'b', 'B':
		return 'a'
	case 'Z', 'O', 'V', 'X', 'x':
		return 'z'
	default:
		return field
	}
}

func appendRangeLiteralPart(parts []RangePart, value string, source intl.RangeSource) []RangePart {
	if value == "" {
		return parts
	}
	if len(parts) > 0 && parts[len(parts)-1].Type == PartLiteral && parts[len(parts)-1].Source == source {
		parts[len(parts)-1].Value += value
		return parts
	}
	return append(parts, RangePart{Type: PartLiteral, Value: value, Source: source})
}

func trimTrailingRangeLiteralSpace(parts []RangePart) []RangePart {
	if len(parts) == 0 || parts[len(parts)-1].Type != PartLiteral {
		return parts
	}
	parts[len(parts)-1].Value = strings.TrimRightFunc(parts[len(parts)-1].Value, unicode.IsSpace)
	if parts[len(parts)-1].Value == "" {
		return parts[:len(parts)-1]
	}
	return parts
}

const defaultIntervalFallback = "{0} – {1}"

type rangeFallbackStepKind uint8

const (
	rangeFallbackLiteral rangeFallbackStepKind = iota
	rangeFallbackStart
	rangeFallbackEnd
)

type rangeFallbackStep struct {
	kind    rangeFallbackStepKind
	literal string
}

type rangeFallbackProgram []rangeFallbackStep

func compileRangeFallbackProgram(text string) rangeFallbackProgram {
	if text == "" {
		text = defaultIntervalFallback
	}
	patternParts, err := pattern.Partition(text)
	if err != nil {
		return rangeFallbackProgram{{kind: rangeFallbackLiteral, literal: text}}
	}
	program := make(rangeFallbackProgram, 0, len(patternParts))
	for _, part := range patternParts {
		switch part.Type {
		case "0":
			program = append(program, rangeFallbackStep{kind: rangeFallbackStart})
		case "1":
			program = append(program, rangeFallbackStep{kind: rangeFallbackEnd})
		case pattern.Literal:
			program = append(program, rangeFallbackStep{kind: rangeFallbackLiteral, literal: part.Value})
		default:
			program = append(program, rangeFallbackStep{kind: rangeFallbackLiteral, literal: "{" + part.Type + "}"})
		}
	}
	return program
}

func (f *DateTimeFormat) fallbackRangeParts(start, end []Part) []RangePart {
	return f.ensureRangeRecord().fallback.parts(start, end)
}

func (p rangeFallbackProgram) parts(start, end []Part) []RangePart {
	parts := make([]RangePart, 0, len(start)+len(end)+len(p))
	for _, step := range p {
		switch step.kind {
		case rangeFallbackStart:
			parts = appendRangeParts(parts, start, intl.StartRange)
		case rangeFallbackEnd:
			parts = appendRangeParts(parts, end, intl.EndRange)
		case rangeFallbackLiteral:
			parts = appendRangeLiteralPart(parts, step.literal, intl.Shared)
		}
	}
	return parts
}

func (p rangeFallbackProgram) appendTo(dst, start, end []byte) []byte {
	for _, step := range p {
		switch step.kind {
		case rangeFallbackStart:
			dst = append(dst, start...)
		case rangeFallbackEnd:
			dst = append(dst, end...)
		case rangeFallbackLiteral:
			dst = append(dst, step.literal...)
		}
	}
	return dst
}

func rangeParts(parts []Part, source intl.RangeSource) []RangePart {
	return appendRangeParts(make([]RangePart, 0, len(parts)), parts, source)
}

func appendRangeParts(out []RangePart, parts []Part, source intl.RangeSource) []RangePart {
	for _, part := range parts {
		out = append(out, RangePart{Type: part.Type, Value: part.Value, Source: source})
	}
	return out
}
