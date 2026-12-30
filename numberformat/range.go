package numberformat

import (
	"bytes"
	"strings"
	"unicode"
	"unicode/utf8"

	intl "github.com/agentable/go-intl"
	pubdecimal "github.com/agentable/go-intl/decimal"
	"github.com/agentable/go-intl/internal/cldr/plural"
	"github.com/agentable/go-intl/internal/decimal"
	ecma402nf "github.com/agentable/go-intl/internal/ecma402/numberformat"
)

// AppendFormatRange appends the formatted numeric range to dst.
// A NaN endpoint returns the original dst and the same error as [NumberFormat.FormatRange].
func (f *NumberFormat) AppendFormatRange(dst []byte, start, end pubdecimal.Value) ([]byte, error) {
	return appendNumberRangeText(dst, decimal.Input(start).Decimal(), decimal.Input(end).Decimal(), &f.formatState)
}

// FormatRange formats a numeric range. A NaN endpoint returns an empty string
// and an [intl.ErrInvalidValue] error. The [intl.Error] names the first invalid
// endpoint, "start" or "end".
func (f *NumberFormat) FormatRange(start, end pubdecimal.Value) (string, error) {
	var out [128]byte
	b, err := f.AppendFormatRange(out[:0], start, end)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// FormatRangeToParts formats a numeric range into ECMA-402 range parts.
// A NaN endpoint returns nil and the same error as [NumberFormat.FormatRange].
func (f *NumberFormat) FormatRangeToParts(start, end pubdecimal.Value) ([]RangePart, error) {
	return partitionNumberRange(decimal.Input(start).Decimal(), decimal.Input(end).Decimal(), &f.formatState)
}

func appendNumberRangeText(dst []byte, start, end decimal.Decimal, formatState *decimalFormatState) ([]byte, error) {
	if err := ecma402nf.ValidateRange(numberFormatOwner, formatState.resolved.Locale.String(), start, end); err != nil {
		return dst, err
	}
	// Fast path: standard decimal ranges whose rounded endpoints have no sign
	// produce no collapsible affixes, no leading sign, and no bidi literals.
	opts := formatState.resolved
	signed := opts.SignDisplay == AlwaysSignDisplay || opts.SignDisplay == AutoSignDisplay && (start.Negative() || end.Negative())
	if opts.Style == DecimalStyle && opts.Notation == StandardNotation && !signed {
		var sBuf, eBuf [64]byte
		if sBytes, ok := appendUnsignedStandardDecimal(sBuf[:0], start, formatState); ok {
			if eBytes, ok := appendUnsignedStandardDecimal(eBuf[:0], end, formatState); ok {
				if bytes.Equal(sBytes, eBytes) {
					dst = append(dst, formatState.symbols.ApproxSign...)
					return append(dst, sBytes...), nil
				}
				sign := formatState.symbols.RangeSign
				if sign == "" {
					sign = "–"
				}
				dst = append(dst, sBytes...)
				dst = append(dst, sign...)
				return append(dst, eBytes...), nil
			}
		}
	}

	var startBuf, endBuf [16]Part
	parts := formatRangeEndpoints(startBuf[:0], endBuf[:0], start, end, formatState)
	if parts.approximate {
		dst = append(dst, formatState.symbols.ApproxSign...)
		return appendPartsText(dst, parts.start), nil
	}
	dst = appendPartsText(dst, parts.prefix)
	dst = appendPartsText(dst, parts.start)
	dst = appendRangeSeparator(dst, parts.start, parts.end, formatState.symbols.RangeSign)
	dst = appendPartsText(dst, parts.end)
	return appendPartsText(dst, parts.suffix), nil
}

func appendUnsignedStandardDecimal(dst []byte, d decimal.Decimal, state *decimalFormatState) ([]byte, bool) {
	resolved := state.resolved
	symbols := state.symbols
	if d.IsInf() {
		if _, hasSign := displaySign(resolved.SignDisplay, d.Negative(), false, false); hasSign {
			return nil, false
		}
		return append(dst, symbols.Infinity...), true
	}
	var numBuf [64]byte
	formatted, _ := ecma402nf.FormatNumericAppend(numBuf[:0], d, state.digitOptions)
	unsigned := trimMinusBytes(formatted)
	if _, hasSign := displaySign(resolved.SignDisplay, d.Negative(), bytesAreZero(unsigned), false); hasSign {
		return nil, false
	}
	intPart, fracPart := splitDecimalBytes(unsigned)
	return appendGroupedDigits(dst, intPart, fracPart, 0, state.grouping, symbols, state.digits), true
}

func appendRangeSeparator(dst []byte, startParts, endParts []Part, sign string) []byte {
	if sign == "" {
		sign = "–"
	}
	startSign, _ := leadingSign(startParts)
	endSign, _ := leadingSign(endParts)
	// Separate a hyphen from an identical minus sign, as in "1% - -2%".
	touchingMinus := endSign.Type == PartMinusSign && endSign.Value == strings.TrimSpace(sign)
	if startSign.Type != "" || touchingMinus || (len(startParts) > 0 && startParts[0].Type == PartPercentSign) {
		first, _ := utf8.DecodeRuneInString(sign)
		if !unicode.IsSpace(first) {
			dst = append(dst, ' ')
		}
		dst = append(dst, sign...)
		last, _ := utf8.DecodeLastRuneInString(sign)
		if !unicode.IsSpace(last) {
			dst = append(dst, ' ')
		}
		return dst
	}
	return append(dst, sign...)
}

func partitionNumberRange(start, end decimal.Decimal, formatState *decimalFormatState) ([]RangePart, error) {
	if err := ecma402nf.ValidateRange(numberFormatOwner, formatState.resolved.Locale.String(), start, end); err != nil {
		return nil, err
	}
	var startBuf, endBuf [16]Part
	parts := formatRangeEndpoints(startBuf[:0], endBuf[:0], start, end, formatState)
	if formatState.unit != nil {
		parts.prefix = joinUnitSpacing(parts.prefix)
		parts.start = joinUnitSpacing(parts.start)
		parts.end = joinUnitSpacing(parts.end)
		parts.suffix = joinUnitSpacing(parts.suffix)
	}
	if parts.approximate {
		out := make([]RangePart, len(parts.start)+1)
		out[0] = RangePart{Type: PartApproximatelySign, Value: formatState.symbols.ApproxSign, Source: intl.Shared}
		fillRangeParts(out[1:], parts.start, intl.Shared)
		return out, nil
	}
	var sepBuf [32]byte
	sep := appendRangeSeparator(sepBuf[:0], parts.start, parts.end, formatState.symbols.RangeSign)
	out := make([]RangePart, len(parts.prefix)+len(parts.start)+1+len(parts.end)+len(parts.suffix))
	n := len(parts.prefix)
	fillRangeParts(out[:n], parts.prefix, intl.Shared)
	fillRangeParts(out[n:n+len(parts.start)], parts.start, intl.StartRange)
	n += len(parts.start)
	out[n] = RangePart{Type: PartLiteral, Value: string(sep), Source: intl.Shared}
	n++
	fillRangeParts(out[n:n+len(parts.end)], parts.end, intl.EndRange)
	n += len(parts.end)
	fillRangeParts(out[n:], parts.suffix, intl.Shared)
	return out, nil
}

type numberRangeParts struct {
	prefix, start, end, suffix []Part
	approximate                bool
}

func formatRangeEndpoints(startBuf, endBuf []Part, start, end decimal.Decimal, state *decimalFormatState) numberRangeParts {
	startNumber, startOperand := formatDecimalOperandToPartsAppend(startBuf, start, state)
	endNumber, endOperand := formatDecimalOperandToPartsAppend(endBuf, end, state)
	// Identify the magnitude's marks before a style adds its own literals.
	var keepLeading, keepTrailing bool
	if state.resolved.Notation == CompactNotation {
		keepLeading = hasLeadingCompactMark(startNumber) || hasLeadingCompactMark(endNumber)
		keepTrailing = hasTrailingCompactMark(startNumber) || hasTrailingCompactMark(endNumber)
	}
	startParts, startCategory := applyStylePattern(startNumber, startOperand, state)
	endParts, endCategory := applyStylePattern(endNumber, endOperand, state)
	if partValuesEqual(startParts, endParts) {
		return numberRangeParts{start: startParts, approximate: true}
	}
	original := numberRangeParts{start: startParts, end: endParts}
	var pluralPart PartType
	if styleUsesPluralCategory(state.resolved) {
		pluralPart = PartCurrency
		if state.unit != nil {
			pluralPart = PartUnit
		}
		category := plural.ResolveRange(state.dataLocale, startCategory, endCategory)
		// A unit word can express a quantity on its own. Applying that word
		// to both endpoints would erase the difference between them.
		if state.unit != nil && state.unit.pattern(category).omitNumber {
			return original
		}
		if startCategory != category {
			startParts = applyStylePatternForPlural(startNumber, category, state)
		}
		if endCategory != category {
			endParts = applyStylePatternForPlural(endNumber, category, state)
		}
	}
	var parts numberRangeParts
	parts.prefix, parts.start, parts.end, parts.suffix = collapseRangeEndpointParts(startParts, endParts, keepLeading, keepTrailing)
	// Only shared names take the range plural. A compound unit may
	// share its denominator while repeating the numerator.
	if pluralPart != "" && (containsPartType(parts.start, pluralPart) || containsPartType(parts.end, pluralPart)) {
		return original
	}
	return parts
}

func hasLeadingCompactMark(parts []Part) bool {
	// A complete compact currency pattern owns its leading mark.
	return len(parts) > 1 && parts[0].Type == PartLiteral && parts[1].Type == PartInteger &&
		strings.TrimFunc(parts[0].Value, isBidiSignMark) == "" && !containsPartType(parts, PartCurrency)
}

func hasTrailingCompactMark(parts []Part) bool {
	for i := 1; i < len(parts); i++ {
		if parts[i-1].Type == PartCompact && parts[i].Type == PartLiteral && strings.IndexFunc(parts[i].Value, isBidiSignMark) >= 0 {
			return true
		}
	}
	return false
}

func partValuesEqual(a, b []Part) bool {
	ai, ao := 0, 0
	bi, bo := 0, 0
	for {
		for ai < len(a) && ao == len(a[ai].Value) {
			ai++
			ao = 0
		}
		for bi < len(b) && bo == len(b[bi].Value) {
			bi++
			bo = 0
		}
		if ai == len(a) || bi == len(b) {
			return ai == len(a) && bi == len(b)
		}
		sa, sb := a[ai].Value[ao:], b[bi].Value[bo:]
		n := min(len(sa), len(sb))
		if sa[:n] != sb[:n] {
			return false
		}
		ao += n
		bo += n
	}
}

func fillRangeParts(out []RangePart, parts []Part, source intl.RangeSource) {
	for i, part := range parts {
		out[i] = RangePart{Type: part.Type, Value: part.Value, Source: source}
	}
}

func collapseRangeEndpointParts(startParts, endParts []Part, keepLeading, keepTrailing bool) (prefix, start, end, suffix []Part) {
	prefixCount := commonCollapsiblePrefixCount(startParts, endParts, keepLeading)
	suffixCount := compatibleCollapsibleSuffixCount(startParts[prefixCount:], endParts[prefixCount:], keepTrailing)
	// Currency spacing depends on the adjacent digit. If only one endpoint
	// needs it, keep both complete affixes, including accounting parentheses.
	if splitsCurrencySpacing(startParts, prefixCount, suffixCount) || splitsCurrencySpacing(endParts, prefixCount, suffixCount) {
		return nil, startParts, endParts, nil
	}
	prefixWidth := partWidth(startParts[:prefixCount])
	suffixWidth := partWidth(startParts[len(startParts)-suffixCount:])

	sharedPrefix := startParts[:prefixCount]
	sharedSuffix := endParts[len(endParts)-suffixCount:]
	// A single percent sign repeats on mixed-sign ranges ("-1% – 2%"),
	// so the paired form "-1–2%" stays distinct. A wider suffix such as
	// NBSP + % also collapses across zero and must keep both signs.
	pairedPercent := prefixWidth == 1 && suffixWidth == 1 && containsPartType(sharedSuffix, PartPercentSign)
	signed := prefixCount > 0 && isSignPart(sharedPrefix[0].Type)
	if prefixCount > 0 && suffixCount > 0 && prefixWidth+suffixWidth > 1 && (!signed || pairedPercent) {
		return sharedPrefix, startParts[prefixCount : len(startParts)-suffixCount], endParts[prefixCount : len(endParts)-suffixCount], sharedSuffix
	}
	if suffixWidth > 1 || containsPartType(sharedSuffix, PartUnit) {
		return nil, startParts[:len(startParts)-suffixCount], endParts[:len(endParts)-suffixCount], endParts[len(endParts)-suffixCount:]
	}
	if prefixWidth > 1 && !signed {
		return startParts[:prefixCount], startParts[prefixCount:], endParts[prefixCount:], nil
	}
	return nil, startParts, endParts, nil
}

func splitsCurrencySpacing(parts []Part, prefix, suffix int) bool {
	space := func(p Part) bool {
		return p.Type == PartLiteral && strings.IndexFunc(p.Value, unicode.IsSpace) >= 0 && strings.TrimFunc(p.Value, isAffixLiteral) == ""
	}
	end := len(parts) - suffix
	return prefix < end && (prefix > 0 && parts[prefix-1].Type == PartCurrency && space(parts[prefix]) ||
		suffix > 0 && parts[end].Type == PartCurrency && space(parts[end-1]))
}

func isSignPart(typ PartType) bool {
	return typ == PartMinusSign || typ == PartPlusSign
}

func containsPartType(parts []Part, typ PartType) bool {
	for _, part := range parts {
		if part.Type == typ {
			return true
		}
	}
	return false
}

func compatibleCollapsibleSuffixCount(startParts, endParts []Part, keepMarks bool) int {
	count := 0
	for count < len(startParts) && count < len(endParts) {
		i, j := len(startParts)-1-count, len(endParts)-1-count
		start, end := startParts[i], endParts[j]
		if isSignPart(start.Type) || isSignPart(end.Type) {
			// Keep the whole affix, including direction marks, with its sign.
			return 0
		}
		if !isCollapsibleRangePart(start.Type) || start.Type != end.Type {
			break
		}
		if start.Value != end.Value && start.Type != PartUnit && start.Type != PartCurrency {
			break
		}
		if keepMarks && start.Type == PartLiteral &&
			(i > 0 && startParts[i-1].Type == PartCompact || j > 0 && endParts[j-1].Type == PartCompact) &&
			strings.IndexFunc(start.Value, isBidiSignMark) >= 0 {
			break
		}
		count++
	}
	return count
}

func commonCollapsiblePrefixCount(startParts, endParts []Part, keepMarks bool) int {
	count := 0
	for count < len(startParts) && count < len(endParts) {
		start := startParts[count]
		end := endParts[count]
		if isSignPart(start.Type) || isSignPart(end.Type) {
			if count == 0 && start == end {
				return 1
			}
			return 0
		}
		if !isCollapsibleRangePart(start.Type) || start != end {
			break
		}
		if keepMarks && start.Type == PartLiteral && strings.TrimFunc(start.Value, isBidiSignMark) == "" {
			break
		}
		count++
	}
	return count
}

func partWidth(parts []Part) int {
	width := 0
	for _, part := range parts {
		width += utf8.RuneCountInString(part.Value)
	}
	return width
}

func isCollapsibleRangePart(typ PartType) bool {
	switch typ {
	case PartUnit, PartPercentSign, PartExponentSeparator, PartExponentMinusSign, PartCurrency, PartLiteral:
		return true
	case PartMinusSign, PartPlusSign, PartInteger, PartGroup, PartDecimal, PartFraction, PartNaN, PartInfinity, PartExponentInteger, PartCompact, PartApproximatelySign:
		return false
	}
	return false
}
