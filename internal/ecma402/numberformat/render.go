package ecma402nf

import (
	"strings"

	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
	"github.com/agentable/go-intl/internal/decimal"
	"github.com/agentable/go-intl/internal/numbering"
)

// DigitGrouping describes primary/secondary group sizes and the minimum digits
// required before inserting group separators.
type DigitGrouping struct {
	Primary   int
	Secondary int
	Minimum   int
}

// Part is a localized numeric formatting part shared by decimal consumers
// without pulling in currency or unit CLDR payloads.
type Part struct {
	Type  string
	Value string
}

// DefaultDecimalOptions returns the default ECMA-402 decimal digit options
// (minimumIntegerDigits=1, minimumFractionDigits=0, maximumFractionDigits=3,
// halfExpand rounding).
func DefaultDecimalOptions() ResolvedDigitOptions {
	return ResolvedDigitOptions{
		DigitOptions: DigitOptions{
			MinimumIntegerDigits:  1,
			MinimumFractionDigits: 0,
			MaximumFractionDigits: 3,
			RoundingIncrement:     1,
			RoundingMode:          decimal.RoundHalfExpand,
			RoundingPriority:      "auto",
			TrailingZeroDisplay:   "auto",
		},
		RoundingType: RoundingTypeFractionDigits,
	}
}

// ResolveGrouping resolves integer grouping parameters from a CLDR pattern and
// ECMA-402 useGrouping value ("false", "auto", "min2", "always").
func ResolveGrouping(loc cldrnumber.Locale, pattern, useGrouping string) DigitGrouping {
	grouping := GroupingFromPattern(pattern)
	switch useGrouping {
	case "false":
		grouping.Minimum = 0
	case "auto":
		grouping.Minimum = loc.MinimumGroupingDigits()
	case "min2":
		grouping.Minimum = max(2, loc.MinimumGroupingDigits())
	case "always":
	}
	return grouping
}

// GroupingFromPattern parses primary/secondary group widths from a CLDR number
// pattern.
func GroupingFromPattern(pattern string) DigitGrouping {
	grouping := DigitGrouping{Primary: 3, Secondary: 3, Minimum: 1}
	positive, _, _ := strings.Cut(pattern, ";")
	start, end := NumberPatternBounds(positive)
	if start < 0 {
		return grouping
	}
	numberPattern := positive[start:end]
	integerPattern, _, _ := strings.Cut(numberPattern, ".")
	lastComma := strings.LastIndexByte(integerPattern, ',')
	if lastComma >= 0 {
		grouping.Primary = len(integerPattern) - lastComma - 1
		if prevComma := strings.LastIndexByte(integerPattern[:lastComma], ','); prevComma >= 0 {
			grouping.Secondary = lastComma - prevComma - 1
		}
	}
	if grouping.Primary <= 0 {
		grouping.Primary = 3
	}
	if grouping.Secondary <= 0 {
		grouping.Secondary = grouping.Primary
	}
	return grouping
}

// NumberPatternBounds returns the start/end byte indices of the `#0,.` core in
// a CLDR number subpattern, or (-1, -1) if absent.
func NumberPatternBounds(pattern string) (int, int) {
	start := strings.IndexAny(pattern, "#0")
	if start < 0 {
		return -1, -1
	}
	end := start
	for end < len(pattern) && strings.ContainsRune("#0,.", rune(pattern[end])) {
		end++
	}
	return start, end
}

// SeparatorCount returns the number of group separators for an integer with
// digits characters.
func (g DigitGrouping) SeparatorCount(digits int) int {
	if g.Minimum <= 0 || digits < g.Primary+g.Minimum {
		return 0
	}
	remaining := digits - g.Primary
	return (remaining + g.Secondary - 1) / g.Secondary
}

// AppendGroupedDigits appends localized, grouped integer and optional fraction
// digits to dst without allocating.
func AppendGroupedDigits(dst, intDigits, fracDigits []byte, trailingZeros int, grouping DigitGrouping, symbols cldrnumber.NumberSymbols, digits numbering.DigitMapper) []byte {
	if grouping.SeparatorCount(len(intDigits)) == 0 {
		dst = digits.AppendLocalizedBytes(dst, intDigits)
	} else {
		rem := len(intDigits) - grouping.Primary
		firstLen := rem % grouping.Secondary
		if firstLen == 0 {
			firstLen = grouping.Secondary
		}
		pos := firstLen
		dst = digits.AppendLocalizedBytes(dst, intDigits[:pos])
		for len(intDigits)-pos > grouping.Primary {
			dst = append(dst, symbols.Group...)
			dst = digits.AppendLocalizedBytes(dst, intDigits[pos:pos+grouping.Secondary])
			pos += grouping.Secondary
		}
		dst = append(dst, symbols.Group...)
		dst = digits.AppendLocalizedBytes(dst, intDigits[pos:])
	}
	if len(fracDigits) > 0 {
		dst = append(dst, symbols.Decimal...)
		dst = digits.AppendLocalizedBytes(dst, fracDigits)
	} else if trailingZeros > 0 {
		dst = append(dst, symbols.Decimal...)
		for range trailingZeros {
			dst = digits.AppendInt(dst, 0)
		}
	}
	return dst
}

// AppendGroupedNumber appends an ASCII formatted numeric slice (as emitted by
// FormatNumericAppend, optionally starting with '-') to dst using localized
// minus sign, grouping, decimal separator, and digits.
func AppendGroupedNumber(dst, formatted []byte, grouping DigitGrouping, symbols cldrnumber.NumberSymbols, digits numbering.DigitMapper) []byte {
	unsigned := formatted
	if len(unsigned) > 0 && unsigned[0] == '-' {
		dst = append(dst, symbols.Minus...)
		unsigned = unsigned[1:]
	}
	intPart, fracPart := splitDecimalBytes(unsigned)
	return AppendGroupedDigits(dst, intPart, fracPart, 0, grouping, symbols, digits)
}

// AppendDecimalParts partitions an ASCII formatted numeric slice (as emitted
// by FormatNumericAppend, optionally starting with '-') into localized parts,
// splitting leading/trailing bidi marks on the minus sign into literal parts.
func AppendDecimalParts(parts []Part, formatted []byte, grouping DigitGrouping, symbols cldrnumber.NumberSymbols, digits numbering.DigitMapper) []Part {
	unsigned := formatted
	negative := false
	if len(unsigned) > 0 && unsigned[0] == '-' {
		negative = true
		unsigned = unsigned[1:]
	}
	if negative {
		parts = appendBidiSymbol(parts, "minusSign", symbols.Minus)
	}
	intBytes, fracBytes := splitDecimalBytes(unsigned)
	var localized string
	var intStr, fracStr string
	if digits.IsASCII() {
		localized = string(unsigned)
		intStr = localized[:len(intBytes)]
		if len(fracBytes) > 0 {
			fracStr = localized[len(intBytes)+1:]
		}
	} else {
		var buf [96]byte
		out := digits.AppendLocalizedBytes(buf[:0], intBytes)
		intLen := len(out)
		if len(fracBytes) > 0 {
			out = digits.AppendLocalizedBytes(out, fracBytes)
		}
		localized = string(out)
		intStr = localized[:intLen]
		if len(fracBytes) > 0 {
			fracStr = localized[intLen:]
		}
	}

	groupCount := grouping.SeparatorCount(len(intBytes))
	if groupCount == 0 {
		parts = append(parts, Part{Type: "integer", Value: intStr})
	} else {
		// Map ASCII digit offsets to byte offsets in intStr (each localized digit
		// has constant byte width per numbering system).
		digitWidth := len(intStr) / len(intBytes)
		rem := len(intBytes) - grouping.Primary
		firstLen := rem % grouping.Secondary
		if firstLen == 0 {
			firstLen = grouping.Secondary
		}
		pos := firstLen
		parts = append(parts, Part{Type: "integer", Value: intStr[:pos*digitWidth]})
		for len(intBytes)-pos > grouping.Primary {
			next := pos + grouping.Secondary
			parts = append(parts,
				Part{Type: "group", Value: symbols.Group},
				Part{Type: "integer", Value: intStr[pos*digitWidth : next*digitWidth]},
			)
			pos = next
		}
		parts = append(parts,
			Part{Type: "group", Value: symbols.Group},
			Part{Type: "integer", Value: intStr[pos*digitWidth:]},
		)
	}
	if len(fracBytes) > 0 {
		parts = append(parts,
			Part{Type: "decimal", Value: symbols.Decimal},
			Part{Type: "fraction", Value: fracStr},
		)
	}
	return parts
}

func splitDecimalBytes(b []byte) (intPart, fracPart []byte) {
	for i, c := range b {
		if c == '.' {
			return b[:i], b[i+1:]
		}
	}
	return b, nil
}

func appendBidiSymbol(parts []Part, typ, value string) []Part {
	coreWithSuffix := strings.TrimLeftFunc(value, isBidiSignMark)
	core := strings.TrimRightFunc(coreWithSuffix, isBidiSignMark)
	if lead := value[:len(value)-len(coreWithSuffix)]; lead != "" {
		parts = append(parts, Part{Type: "literal", Value: lead})
	}
	parts = append(parts, Part{Type: typ, Value: core})
	if trail := coreWithSuffix[len(core):]; trail != "" {
		parts = append(parts, Part{Type: "literal", Value: trail})
	}
	return parts
}

func isBidiSignMark(r rune) bool {
	return r == '\u061c' || r == '\u200e' || r == '\u200f'
}
