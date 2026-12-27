package datetimeformat

import (
	"strconv"
	"strings"
	"unicode/utf8"

	cldrdate "github.com/agentable/go-intl/internal/cldr/date"
	"github.com/agentable/go-intl/internal/numbering"
	"github.com/agentable/go-intl/internal/pattern"
)

type patternToken struct {
	literal string
	field   rune
	width   int
}

type patternProgram []patternToken

func compilePatternProgram(pattern string) patternProgram {
	program := make(patternProgram, 0, min(len(pattern), 16))
	for pattern != "" {
		r := rune(pattern[0])
		if r == '\'' {
			literal, rest := consumeQuotedPatternLiteral(pattern)
			if literal = normalizePatternLiteral(literal); literal != "" {
				program = appendPatternLiteral(program, literal)
			}
			pattern = rest
			continue
		}
		if !isDatePatternField(r) && !isTimePatternField(r) {
			end := 0
			for end < len(pattern) {
				b := pattern[end]
				if b == '\'' || isDatePatternField(rune(b)) || isTimePatternField(rune(b)) {
					break
				}
				if b < 0x80 {
					end++
				} else {
					_, size := utf8.DecodeRuneInString(pattern[end:])
					end += size
				}
			}
			literal := normalizePatternLiteral(pattern[:end])
			if literal != "" {
				program = appendPatternLiteral(program, literal)
			}
			pattern = pattern[end:]
			continue
		}
		width := 1
		for width < len(pattern) && rune(pattern[width]) == r {
			width++
		}
		program = append(program, patternToken{field: r, width: width})
		pattern = pattern[width:]
	}
	return program
}

func appendPatternLiteral(program patternProgram, literal string) patternProgram {
	if n := len(program); n > 0 && program[n-1].field == 0 {
		program[n-1].literal += literal
		return program
	}
	return append(program, patternToken{literal: literal})
}

func (p *selectedPattern) compilePrograms() {
	if p.dateProgram == nil && p.date != "" {
		p.dateProgram = compilePatternProgram(p.date)
	}
	if p.timeProgram == nil && p.time != "" {
		p.timeProgram = compilePatternProgram(p.time)
	}
	if p.dateTimeProgram == nil && p.dateTime != "" {
		p.dateTimeProgram = compileDateTimeProgram(p.dateTime)
	}
	var fields localTimeFields
	for _, token := range p.dateProgram {
		fields |= patternTokenFields(token.field)
	}
	for _, token := range p.timeProgram {
		p.hasMinute = p.hasMinute || token.field == 'm'
		p.hasSecond = p.hasSecond || token.field == 's'
		fields |= patternTokenFields(token.field)
	}
	p.fields = fields
}

func patternTokenFields(field rune) localTimeFields {
	switch field {
	case 'E', 'e', 'c':
		return localFieldWeekday
	case 'M', 'L', 'd', 'y', 'G':
		return localFieldDate
	case 'h', 'H', 'K', 'k', 'm', 's', 'a', 'B', 'b':
		return localFieldClock
	case 'S':
		return localFieldNano
	}
	return 0
}

func (p patternProgram) localizeFractionalSeparators(decimal string) {
	for i := 1; i < len(p); i++ {
		localizeFractionalSeparator(&p[i-1], p[i], decimal)
	}
}

func localizeFractionalSeparator(previous *patternToken, current patternToken, decimal string) {
	// Fractional candidates stay numbering-system-neutral in the locale cache;
	// only the instance's freshly compiled separator token receives the symbol.
	if current.field == 'S' && strings.HasSuffix(previous.literal, ".") {
		if previous.literal == "." {
			previous.literal = decimal
		} else {
			previous.literal = previous.literal[:len(previous.literal)-1] + decimal
		}
	}
}

func (p *selectedPattern) parts(f *DateTimeFormat, t localTime) []Part {
	switch p.kind {
	case patternDate:
		return p.dateProgram.parts(f, t)
	case patternTime:
		return p.timeProgram.parts(f, t)
	case patternDateTime:
		dateParts := p.dateProgram.parts(f, t)
		timeParts := p.timeProgram.parts(f, t)
		return interpolateParts(p.dateTimeProgram, dateParts, timeParts)
	case patternNone:
	}
	return nil
}

func (p *selectedPattern) appendTo(f *DateTimeFormat, dst []byte, t localTime) []byte {
	switch p.kind {
	case patternDate:
		return p.dateProgram.appendTo(f, dst, t)
	case patternTime:
		return p.timeProgram.appendTo(f, dst, t)
	case patternDateTime:
		var dateScratch [64]byte
		var timeScratch [64]byte
		date := p.dateProgram.appendTo(f, dateScratch[:0], t)
		time := p.timeProgram.appendTo(f, timeScratch[:0], t)
		return appendDateTimeProgram(dst, p.dateTimeProgram, date, time)
	case patternNone:
	}
	return dst
}

func (p patternProgram) parts(f *DateTimeFormat, t localTime) []Part {
	parts := make([]Part, 0, len(p))
	for _, token := range p {
		if token.literal != "" {
			parts = appendLiteralPart(parts, token.literal)
			continue
		}
		part, ok := f.patternTokenPart(token, t)
		if ok {
			parts = append(parts, part)
		} else {
			parts = trimTrailingLiteralSpace(parts)
		}
	}
	return parts
}

func (p patternProgram) appendTo(f *DateTimeFormat, dst []byte, t localTime) []byte {
	for _, token := range p {
		if token.literal != "" {
			dst = append(dst, token.literal...)
			continue
		}
		var ok bool
		dst, ok = f.appendPatternToken(dst, token, t)
		if !ok {
			dst = trimTrailingSpaceBytes(dst)
		}
	}
	return dst
}

func (f *DateTimeFormat) appendPatternToken(dst []byte, token patternToken, t localTime) ([]byte, bool) {
	field, width := token.field, token.width
	switch field {
	case 'E', 'e', 'c':
		return append(dst, weekdayName(f.gregorian, t.Weekday, width, field == 'c')...), true
	case 'M', 'L':
		if width <= 2 {
			return f.appendNumericField(dst, int(t.Month), width), true
		}
		return append(dst, monthName(f.gregorian, t.Month, width, f.digits, field == 'L')...), true
	case 'd':
		return f.appendNumericField(dst, t.Day, width), true
	case 'y':
		return f.appendNumericField(dst, t.displayYear(), width), true
	case 'G':
		return append(dst, eraName(f.gregorian, t.Era, width)...), true
	case 'h', 'H', 'K', 'k':
		if f.uses24Hour && (field == 'h' || field == 'K') && width < 2 {
			width = 2
		}
		return f.appendNumericField(dst, hourPatternValue(field, t, f.uses24Hour), width), true
	case 'm':
		return f.appendNumericField(dst, t.Minute, width), true
	case 's':
		return f.appendNumericField(dst, t.Second, width), true
	case 'S':
		return f.appendFractionalSecond(dst, t.Nanosecond, width), true
	case 'a':
		if f.uses24Hour {
			return dst, false
		}
		return append(dst, dayPeriodPatternName(f.gregorian, width, t)...), true
	case 'B', 'b':
		return append(dst, flexibleDayPeriodPatternName(f.flexibleDayPeriodValue(t), f.gregorian, width, t)...), true
	case 'z':
		return append(dst, f.timeZonePatternName(width, t.Time)...), true
	case 'v':
		return append(dst, f.genericTimeZonePatternName(width, t.Time)...), true
	case 'Z', 'O', 'X', 'x':
		return append(dst, f.offsetTimeZonePatternName(t.Time)...), true
	}
	for range width {
		dst = utf8.AppendRune(dst, field)
	}
	return dst, true
}

func (f *DateTimeFormat) appendNumericField(dst []byte, value, width int) []byte {
	if width == 2 {
		return f.digits.AppendTwoDigit(dst, value%100)
	}
	return f.digits.AppendInt(dst, value)
}

func (f *DateTimeFormat) appendFractionalSecond(dst []byte, nanosecond, width int) []byte {
	ms := nanosecond / 1_000_000
	var digits [3]byte
	digits[0] = byte('0' + (ms/100)%10)
	digits[1] = byte('0' + (ms/10)%10)
	digits[2] = byte('0' + ms%10)
	if width > 3 {
		width = 3
	}
	if width < 1 {
		width = 1
	}
	return f.digits.AppendLocalizedBytes(dst, digits[:width])
}

func appendDateTimeProgram(dst []byte, program pattern.Pattern, date, time []byte) []byte {
	for _, part := range program {
		switch part.Type {
		case "0":
			dst = append(dst, time...)
		case "1":
			dst = append(dst, date...)
		case pattern.Literal:
			dst = append(dst, part.Value...)
		default:
			dst = append(dst, "{"+part.Type+"}"...)
		}
	}
	return dst
}

func (f *DateTimeFormat) patternTokenPart(token patternToken, t localTime) (Part, bool) {
	if isDatePatternField(token.field) {
		return datePatternPart(token.field, token.width, t, f.gregorian, f.digits), true
	}
	return f.timePatternPart(token.field, token.width, t)
}

func datePatternPart(field rune, width int, t localTime, gregorian *cldrdate.Gregorian, digits numbering.DigitMapper) Part {
	switch field {
	case 'E', 'e', 'c':
		return Part{Type: PartWeekday, Value: weekdayName(gregorian, t.Weekday, width, field == 'c')}
	case 'M', 'L':
		return Part{Type: PartMonth, Value: monthName(gregorian, t.Month, width, digits, field == 'L')}
	case 'd':
		return Part{Type: PartDay, Value: localizedNumericField(t.Day, width, digits)}
	case 'y':
		return Part{Type: PartYear, Value: localizedNumericField(t.displayYear(), width, digits)}
	case 'G':
		return Part{Type: PartEra, Value: eraName(gregorian, t.Era, width)}
	}
	return Part{Type: PartLiteral, Value: strings.Repeat(string(field), width)}
}

func (f *DateTimeFormat) timePatternPart(field rune, width int, t localTime) (Part, bool) {
	digits := f.digits
	switch field {
	case 'h', 'H', 'K', 'k':
		if f.uses24Hour && (field == 'h' || field == 'K') && width < 2 {
			width = 2
		}
		return Part{Type: PartHour, Value: localizedNumericField(hourPatternValue(field, t, f.uses24Hour), width, digits)}, true
	case 'm':
		return Part{Type: PartMinute, Value: localizedNumericField(t.Minute, width, digits)}, true
	case 's':
		return Part{Type: PartSecond, Value: localizedNumericField(t.Second, width, digits)}, true
	case 'S':
		var buf [16]byte
		return Part{Type: PartFractionalSecond, Value: string(f.appendFractionalSecond(buf[:0], t.Nanosecond, width))}, true
	case 'a':
		if f.uses24Hour {
			return Part{}, false
		}
		return Part{Type: PartDayPeriod, Value: dayPeriodPatternName(f.gregorian, width, t)}, true
	case 'B', 'b':
		return Part{Type: PartDayPeriod, Value: flexibleDayPeriodPatternName(f.flexibleDayPeriodValue(t), f.gregorian, width, t)}, true
	case 'z':
		return Part{Type: PartTimeZoneName, Value: f.timeZonePatternName(width, t.Time)}, true
	case 'v':
		return Part{Type: PartTimeZoneName, Value: f.genericTimeZonePatternName(width, t.Time)}, true
	case 'Z', 'O', 'X', 'x':
		return Part{Type: PartTimeZoneName, Value: f.offsetTimeZonePatternName(t.Time)}, true
	}
	return Part{Type: PartLiteral, Value: strings.Repeat(string(field), width)}, true
}

func resolvedUses24HourTime(resolved ResolvedOptions) bool {
	if resolved.Hour12 != nil {
		return !*resolved.Hour12
	}
	if implied := hourCycleImpliesHour12(resolved.HourCycle); implied != nil {
		return !*implied
	}
	return false
}

func hourPatternValue(field rune, t localTime, uses24Hour bool) int {
	if uses24Hour {
		if field == 'k' && t.Hour == 0 {
			return 24
		}
		return t.Hour
	}
	switch field {
	case 'H':
		return t.Hour
	case 'K':
		return t.Hour % 12
	case 'k':
		if t.Hour == 0 {
			return 24
		}
		return t.Hour
	}
	hour := t.Hour % 12
	if hour == 0 {
		return 12
	}
	return hour
}

func fractionalSecondValue(nanosecond, width int) string {
	if width > 9 {
		width = 9
	}
	divisor := 1_000_000_000
	for range width {
		divisor /= 10
	}
	value := nanosecond / divisor
	out := strconv.Itoa(value)
	for len(out) < width {
		out = "0" + out
	}
	return out
}
