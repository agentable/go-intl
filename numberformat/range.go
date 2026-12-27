package numberformat

import (
	"bytes"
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
	if formatState.resolved.Style == DecimalStyle && formatState.resolved.Notation == StandardNotation {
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
	startNumberParts, startOperand := formatDecimalOperandToPartsAppend(startBuf[:0], start, formatState)
	endNumberParts, endOperand := formatDecimalOperandToPartsAppend(endBuf[:0], end, formatState)
	startParts := applyStylePattern(startNumberParts, startOperand, formatState)
	endParts := applyStylePattern(endNumberParts, endOperand, formatState)
	if partValuesEqual(startParts, endParts) {
		dst = append(dst, formatState.symbols.ApproxSign...)
		for _, p := range startParts {
			dst = append(dst, p.Value...)
		}
		return dst, nil
	}
	if styleUsesPluralCategory(formatState.resolved) {
		category := plural.ResolveRange(
			formatState.dataLocale,
			stylePluralCategory(startOperand, formatState.cardinalRule),
			stylePluralCategory(endOperand, formatState.cardinalRule),
		)
		startParts = applyStylePatternForPlural(startNumberParts, category, formatState)
		endParts = applyStylePatternForPlural(endNumberParts, category, formatState)
	}
	prefix, startParts, endParts, suffix := collapseRangeEndpointParts(startParts, endParts)
	for _, p := range prefix {
		dst = append(dst, p.Value...)
	}
	for _, p := range startParts {
		dst = append(dst, p.Value...)
	}
	dst = appendRangeSeparator(dst, startParts, formatState.symbols.RangeSign)
	for _, p := range endParts {
		dst = append(dst, p.Value...)
	}
	for _, p := range suffix {
		dst = append(dst, p.Value...)
	}
	return dst, nil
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

func appendRangeSeparator(dst []byte, startParts []Part, sign string) []byte {
	if sign == "" {
		sign = "–"
	}
	leadingSign, _ := splitLeadingSign(startParts)
	if leadingSign.Type != "" || (len(startParts) > 0 && startParts[0].Type == PartPercentSign) {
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
	startNumberParts, startOperand := formatDecimalOperandToPartsAppend(startBuf[:0], start, formatState)
	endNumberParts, endOperand := formatDecimalOperandToPartsAppend(endBuf[:0], end, formatState)
	startParts := applyStylePattern(startNumberParts, startOperand, formatState)
	endParts := applyStylePattern(endNumberParts, endOperand, formatState)
	if partValuesEqual(startParts, endParts) {
		out := make([]RangePart, len(startParts)+1)
		out[0] = RangePart{Type: PartApproximatelySign, Value: formatState.symbols.ApproxSign, Source: intl.Shared}
		fillRangeParts(out[1:], startParts, intl.Shared)
		return out, nil
	}
	if styleUsesPluralCategory(formatState.resolved) {
		category := plural.ResolveRange(
			formatState.dataLocale,
			stylePluralCategory(startOperand, formatState.cardinalRule),
			stylePluralCategory(endOperand, formatState.cardinalRule),
		)
		startParts = applyStylePatternForPlural(startNumberParts, category, formatState)
		endParts = applyStylePatternForPlural(endNumberParts, category, formatState)
	}
	prefix, startParts, endParts, suffix := collapseRangeEndpointParts(startParts, endParts)
	var sepBuf [32]byte
	sep := appendRangeSeparator(sepBuf[:0], startParts, formatState.symbols.RangeSign)
	out := make([]RangePart, len(prefix)+len(startParts)+1+len(endParts)+len(suffix))
	n := len(prefix)
	fillRangeParts(out[:n], prefix, intl.Shared)
	fillRangeParts(out[n:n+len(startParts)], startParts, intl.StartRange)
	n += len(startParts)
	out[n] = RangePart{Type: PartLiteral, Value: string(sep), Source: intl.Shared}
	n++
	fillRangeParts(out[n:n+len(endParts)], endParts, intl.EndRange)
	n += len(endParts)
	fillRangeParts(out[n:], suffix, intl.Shared)
	return out, nil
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

func collapseRangeEndpointParts(startParts, endParts []Part) (prefix, start, end, suffix []Part) {
	prefixCount := commonCollapsiblePrefixCount(startParts, endParts)
	suffixCount := compatibleCollapsibleSuffixCount(startParts[prefixCount:], endParts[prefixCount:])
	prefixWidth := partWidth(startParts[:prefixCount])
	suffixWidth := partWidth(startParts[len(startParts)-suffixCount:])

	sharedPrefix := startParts[:prefixCount]
	sharedSuffix := endParts[len(endParts)-suffixCount:]
	// A single percent sign repeats on mixed-sign ranges ("-1% – 2%"),
	// so the paired form "-1–2%" stays distinct. A wider suffix such as
	// NBSP + % also collapses across zero and must keep both signs.
	pairedPercent := prefixWidth == 1 && suffixWidth == 1 && containsPartType(sharedSuffix, PartPercentSign)
	signed := prefixCount > 0 && isRangeSign(sharedPrefix[0].Type)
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

func isRangeSign(typ PartType) bool {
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

func compatibleCollapsibleSuffixCount(startParts, endParts []Part) int {
	count := 0
	for count < len(startParts) && count < len(endParts) {
		start := startParts[len(startParts)-1-count]
		end := endParts[len(endParts)-1-count]
		if isRangeSign(start.Type) || isRangeSign(end.Type) {
			// Keep the whole affix, including direction marks, with its sign.
			return 0
		}
		if !isCollapsibleRangePart(start.Type) || start.Type != end.Type {
			break
		}
		if start.Value != end.Value && start.Type != PartUnit && start.Type != PartCurrency {
			break
		}
		count++
	}
	return count
}

func commonCollapsiblePrefixCount(startParts, endParts []Part) int {
	count := 0
	for count < len(startParts) && count < len(endParts) {
		start := startParts[count]
		end := endParts[count]
		if isRangeSign(start.Type) || isRangeSign(end.Type) {
			if count == 0 && start == end {
				return 1
			}
			return 0
		}
		if !isCollapsibleRangePart(start.Type) || start != end {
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
