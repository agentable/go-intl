package datetimeformat

import (
	"strings"
	"unicode/utf8"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/pattern"
)

func compileDateTimeProgram(text string) pattern.Pattern {
	patternParts, err := pattern.Partition(text)
	if err != nil {
		return pattern.Pattern{{Type: pattern.Literal, Value: normalizePatternLiteral(text)}}
	}
	for i := range patternParts {
		if patternParts[i].Type == pattern.Literal {
			patternParts[i].Value = normalizeConnectorLiteral(patternParts[i].Value)
		}
	}
	return patternParts
}

func interpolateParts(pat pattern.Pattern, dateParts, timeParts []Part) []Part {
	parts := make([]Part, 0, len(dateParts)+len(timeParts)+len(pat))
	for _, part := range pat {
		switch part.Type {
		case "0":
			parts = append(parts, timeParts...)
		case "1":
			parts = append(parts, dateParts...)
		case pattern.Literal:
			parts = appendLiteralPart(parts, part.Value)
		default:
			parts = appendLiteralPart(parts, "{"+part.Type+"}")
		}
	}
	return parts
}

func interpolateRangeParts(pat pattern.Pattern, dateParts, timeParts []RangePart) []RangePart {
	parts := make([]RangePart, 0, len(dateParts)+len(timeParts)+len(pat))
	for _, part := range pat {
		switch part.Type {
		case "0":
			parts = append(parts, timeParts...)
		case "1":
			parts = append(parts, dateParts...)
		case pattern.Literal:
			parts = appendRangeLiteralPart(parts, part.Value, intl.Shared)
		default:
			parts = appendRangeLiteralPart(parts, "{"+part.Type+"}", intl.Shared)
		}
	}
	return parts
}

func normalizeConnectorLiteral(pat string) string {
	var literal strings.Builder
	for pat != "" {
		if pat[0] == '\'' {
			value, rest := consumeQuotedPatternLiteral(pat)
			literal.WriteString(value)
			pat = rest
			continue
		}
		_, size := utf8.DecodeRuneInString(pat)
		literal.WriteString(pat[:size])
		pat = pat[size:]
	}
	return normalizePatternLiteral(literal.String())
}
