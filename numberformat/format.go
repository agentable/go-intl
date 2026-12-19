package numberformat

import (
	"strconv"

	cldrcurrency "github.com/agentable/go-intl/internal/cldr/currency"
	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
	"github.com/agentable/go-intl/internal/decimal"
	"github.com/agentable/go-intl/internal/ecma402"
	ecma402nf "github.com/agentable/go-intl/internal/ecma402/numberformat"
	"github.com/agentable/go-intl/internal/numbering"
	pluralop "github.com/agentable/go-intl/internal/plural"
)

// Format formats a numeric value.
func (f *NumberFormat) Format(v Value) string {
	state := &f.formatState
	if state.fastInt && (v.numeric.Kind == ecma402.NumericValueInt64 || v.numeric.Kind == ecma402.NumericValueUint64) {
		return formatIntegerDirect(v.numeric, state)
	}
	if state.currency.hasSpacing() {
		var scratch [16]Part
		return partsText(formatDecimalToPartsAppend(scratch[:0], v.numeric.ToDecimal(), state))
	}
	return formatDecimalDirect(v.numeric.ToDecimal(), state)
}

// FormatToParts formats a numeric value into ECMA-402 parts.
func (f *NumberFormat) FormatToParts(v Value) []Part {
	return formatDecimalToPartsAppend(nil, v.numeric.ToDecimal(), &f.formatState)
}

type decimalFormatState struct {
	dataLocale   string
	resolved     ResolvedOptions
	symbols      cldrnumber.NumberSymbols
	digits       numbering.DigitMapper
	grouping     digitGrouping
	digitOptions ecma402nf.ResolvedDigitOptions
	cardinalRule pluralRuleFunc
	currencyLoc  cldrcurrency.Locale
	currency     currencyPatternSet
	unit         unitPatternSet
	compact      compactPatternSet
	percent      percentPatternSet
	fastInt      bool
}

func formatIntegerDirect(numeric ecma402.NumericValue, state *decimalFormatState) string {
	var negative bool
	var mag uint64
	if numeric.Kind == ecma402.NumericValueInt64 {
		negative = numeric.Int64 < 0
		mag = ecma402.Int64Magnitude(numeric.Int64)
	} else {
		mag = numeric.Uint64
	}
	var digitBuf [32]byte
	intDigits := strconv.AppendUint(digitBuf[:0], mag, 10)
	if state.resolved.Style == PercentStyle && mag != 0 {
		intDigits = append(intDigits, '0', '0')
	}
	minInt := state.digitOptions.MinimumIntegerDigits
	var paddedBuf [48]byte
	if len(intDigits) < minInt {
		var padded []byte
		if minInt <= len(paddedBuf) {
			padded = paddedBuf[:minInt]
		} else {
			padded = make([]byte, minInt)
		}
		pad := minInt - len(intDigits)
		for i := range pad {
			padded[i] = '0'
		}
		copy(padded[pad:], intDigits)
		intDigits = padded
	}
	fracZeros := 0
	if minFrac := state.digitOptions.MinimumFractionDigits; minFrac > 0 && state.resolved.TrailingZeroDisplay != StripIfIntegerTrailingZeroDisplay {
		fracZeros = minFrac
	}
	sign, hasSign := displaySign(state.resolved.SignDisplay, negative, mag == 0, false)
	if !hasSign {
		sign = ""
	}
	category := pluralop.Other
	if styleUsesPluralCategory(state.resolved) {
		if fracZeros == 0 {
			category = state.cardinalRule(pluralop.GetUnsignedIntegerOperands(mag))
		} else {
			var opBuf [64]byte
			op := opBuf[:0]
			if len(intDigits)+1+fracZeros > len(opBuf) {
				op = make([]byte, 0, len(intDigits)+1+fracZeros)
			}
			op = append(op, intDigits...)
			op = append(op, '.')
			for range fracZeros {
				op = append(op, '0')
			}
			category = state.cardinalRule(pluralop.GetBytesOperands(op, 0))
		}
	}
	var bodyBuf [96]byte
	body := appendGroupedDigits(bodyBuf[:0], intDigits, nil, fracZeros, state.grouping, state.symbols, state.digits)
	var out [128]byte
	return string(appendStyleDirect(out[:0], sign, body, false, category, state))
}

func formatDecimalDirect(d decimal.Decimal, state *decimalFormatState) string {
	resolved := state.resolved
	symbols := state.symbols
	var out [128]byte
	if d.IsNaN() {
		sign, hasSign := displaySign(resolved.SignDisplay, false, false, true)
		if !hasSign {
			sign = ""
		}
		return string(appendStyleDirect(out[:0], sign, []byte(symbols.NaN), false, pluralop.Other, state))
	}
	if d.IsInf() {
		sign, hasSign := displaySign(resolved.SignDisplay, d.Negative(), false, false)
		if !hasSign {
			sign = ""
		}
		return string(appendStyleDirect(out[:0], sign, []byte(symbols.Infinity), false, pluralop.Other, state))
	}
	if resolved.Style == PercentStyle {
		d = decimal.Scale10(d, 2)
	}

	var numBuf [64]byte
	var bodyBuf [112]byte
	var formatted []byte
	var body []byte
	var sign PartType
	var hasCurrency bool
	pluralExp := 0

	switch resolved.Notation {
	case StandardNotation:
		formatted, _ = ecma402nf.FormatNumericAppend(numBuf[:0], d, state.digitOptions)
		unsigned := trimMinusBytes(formatted)
		s, hasSign := displaySign(resolved.SignDisplay, d.Negative(), bytesAreZero(unsigned), false)
		if hasSign {
			sign = s
		}
		intPart, fracPart := splitDecimalBytes(unsigned)
		body = appendGroupedDigits(bodyBuf[:0], intPart, fracPart, 0, state.grouping, symbols, state.digits)
	case CompactNotation:
		var magnitude int
		formatted, magnitude = ecma402nf.FormatCompactAppend(numBuf[:0], d, state.digitOptions, state.compact.exponentForMagnitude)
		entry, _ := state.compact.patternForMagnitude(magnitude)
		unsigned := trimMinusBytes(formatted)
		var cp compactAffixPattern
		if entry.patterns[pluralop.Other].set {
			cat := state.cardinalRule(pluralop.GetBytesOperands(unsigned, entry.exponent))
			cp = entry.pattern(cat)
		}
		s, hasSign := displaySign(resolved.SignDisplay, d.Negative(), bytesAreZero(unsigned), false)
		if hasSign {
			sign = s
		}
		pluralExp = entry.exponent
		if cp.set {
			body = append(bodyBuf[:0], cp.prefixText...)
			if cp.hasNumber {
				intPart, fracPart := splitDecimalBytes(unsigned)
				body = appendGroupedDigits(body, intPart, fracPart, 0, state.grouping, symbols, state.digits)
			}
			body = append(body, cp.suffixText...)
			hasCurrency = cp.hasCurrency
		} else {
			intPart, fracPart := splitDecimalBytes(unsigned)
			body = appendGroupedDigits(bodyBuf[:0], intPart, fracPart, 0, state.grouping, symbols, state.digits)
		}
	case ScientificNotation, EngineeringNotation:
		var exp int
		var ok bool
		formatted, exp, ok = ecma402nf.FormatScientificAppend(numBuf[:0], d, state.digitOptions, resolved.Notation == EngineeringNotation)
		if !ok {
			return string(appendStyleDirect(out[:0], "", []byte(symbols.NaN), false, pluralop.Other, state))
		}
		unsigned := trimMinusBytes(formatted)
		s, hasSign := displaySign(resolved.SignDisplay, d.Negative(), bytesAreZero(unsigned), false)
		if hasSign {
			sign = s
		}
		pluralExp = exp
		intPart, fracPart := splitDecimalBytes(unsigned)
		body = appendGroupedDigits(bodyBuf[:0], intPart, fracPart, 0, state.grouping, symbols, state.digits)
		body = append(body, symbols.Exponential...)
		if exp < 0 {
			body = append(body, symbols.Minus...)
			exp = -exp
		}
		body = state.digits.AppendInt(body, exp)
	}

	category := pluralop.Other
	if styleUsesPluralCategory(resolved) {
		category = state.cardinalRule(pluralop.GetShiftedBytesOperands(formatted, pluralExp))
	}
	return string(appendStyleDirect(out[:0], sign, body, hasCurrency, category, state))
}

func appendStyleDirect(dst []byte, sign PartType, body []byte, hasCurrency bool, category pluralop.Category, state *decimalFormatState) []byte {
	signText := ""
	if sign != "" {
		signText = signValue(sign, state.symbols)
	}
	switch state.resolved.Style {
	case DecimalStyle:
		dst = append(dst, signText...)
		return append(dst, body...)
	case PercentStyle:
		var p numberAffixPattern
		switch sign {
		case PartMinusSign:
			p = state.percent.negative
		case PartPlusSign:
			p = state.percent.positive
		default:
			p = state.percent.unsigned
		}
		dst = append(dst, p.prefixText...)
		dst = append(dst, body...)
		return append(dst, p.suffixText...)
	case CurrencyStyle:
		if hasCurrency {
			dst = append(dst, signText...)
			return append(dst, body...)
		}
		if ecma402.ResolvedScalarValue(state.resolved.CurrencyDisplay) == CurrencyDisplayName {
			p := state.currency.name.pattern(category)
			name := currencyDisplayValue(state.currencyLoc, state.resolved, category.String())
			dst = append(dst, p.prefix...)
			if p.currencyFirst {
				dst = append(dst, name...)
				dst = append(dst, p.between...)
				dst = append(dst, signText...)
				dst = append(dst, body...)
			} else {
				dst = append(dst, signText...)
				dst = append(dst, body...)
				dst = append(dst, p.between...)
				dst = append(dst, name...)
			}
			return append(dst, p.suffix...)
		}
		p, consumedSign := state.currency.pattern(sign == PartMinusSign)
		if sign != "" && !consumedSign {
			dst = append(dst, signText...)
		}
		dst = append(dst, p.prefixText...)
		dst = append(dst, body...)
		return append(dst, p.suffixText...)
	case UnitStyle:
		p := state.unit.pattern(category)
		dst = append(dst, p.prefixText...)
		if !p.omitNumber {
			dst = append(dst, signText...)
			dst = append(dst, body...)
		}
		return append(dst, p.suffixText...)
	default:
		dst = append(dst, signText...)
		return append(dst, body...)
	}
}

func appendGroupedDigits(dst, intDigits, fracDigits []byte, trailingZeros int, grouping digitGrouping, symbols cldrnumber.NumberSymbols, digits numbering.DigitMapper) []byte {
	groupCount := grouping.separatorCount(len(intDigits))
	if groupCount == 0 {
		dst = digits.AppendLocalizedBytes(dst, intDigits)
	} else {
		rem := len(intDigits) - grouping.primary
		firstLen := rem % grouping.secondary
		if firstLen == 0 {
			firstLen = grouping.secondary
		}
		pos := firstLen
		dst = digits.AppendLocalizedBytes(dst, intDigits[:pos])
		for len(intDigits)-pos > grouping.primary {
			dst = append(dst, symbols.Group...)
			dst = digits.AppendLocalizedBytes(dst, intDigits[pos:pos+grouping.secondary])
			pos += grouping.secondary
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

func trimMinusBytes(b []byte) []byte {
	if len(b) > 0 && b[0] == '-' {
		return b[1:]
	}
	return b
}

func splitDecimalBytes(b []byte) (intPart, fracPart []byte) {
	for i, c := range b {
		if c == '.' {
			return b[:i], b[i+1:]
		}
	}
	return b, nil
}

func bytesAreZero(b []byte) bool {
	sawDigit := false
	for _, c := range b {
		if c < '0' || c > '9' {
			continue
		}
		sawDigit = true
		if c != '0' {
			return false
		}
	}
	return sawDigit
}

func formatDecimalToPartsAppend(parts []Part, d decimal.Decimal, state *decimalFormatState) []Part {
	parts, operand := formatDecimalOperandToPartsAppend(parts, d, state)
	return applyStylePattern(parts, operand, state)
}

func formatDecimalOperandToPartsAppend(parts []Part, d decimal.Decimal, state *decimalFormatState) ([]Part, stylePluralOperand) {
	resolved := state.resolved
	style := resolved.Style
	notation := resolved.Notation
	signDisplay := resolved.SignDisplay
	symbols := state.symbols
	grouping := state.grouping
	digitOptions := state.digitOptions
	if d.IsNaN() {
		parts = applySpecialSignDisplay(append(parts, Part{Type: PartNaN, Value: symbols.NaN}), false, true, signDisplay, symbols)
		return parts, stylePluralOperand{}
	}
	if d.IsInf() {
		parts = applySpecialSignDisplay(append(parts, Part{Type: PartInfinity, Value: symbols.Infinity}), d.Negative(), false, signDisplay, symbols)
		return parts, stylePluralOperand{}
	}
	if style == PercentStyle {
		d = decimal.Scale10(d, 2)
	}
	var operand stylePluralOperand
	switch notation {
	case ScientificNotation, EngineeringNotation:
		parts, operand = formatScientificAppend(parts, d, notation, state)
	case CompactNotation:
		parts, operand = formatCompactAppend(parts, d, state)
	case StandardNotation:
		result := ecma402nf.FormatNumericToString(d, digitOptions)
		parts = appendDecimalParts(parts, result.Formatted, grouping, symbols)
		parts = applySignDisplay(parts, d.Negative(), signDisplay, symbols)
		operand = stylePluralOperand{formatted: result.Formatted, finite: true}
	}
	return parts, operand
}

type stylePluralOperand struct {
	formatted string
	exponent  int
	finite    bool
}

func applyStylePattern(parts []Part, operand stylePluralOperand, state *decimalFormatState) []Part {
	category := pluralop.Other
	if styleUsesPluralCategory(state.resolved) {
		category = stylePluralCategory(operand, state.cardinalRule)
	}
	return applyStylePatternForPlural(parts, category, state)
}

func styleUsesPluralCategory(resolved ResolvedOptions) bool {
	return resolved.Style == UnitStyle ||
		(resolved.Style == CurrencyStyle && ecma402.ResolvedScalarValue(resolved.CurrencyDisplay) == CurrencyDisplayName)
}

func stylePluralCategory(operand stylePluralOperand, cardinalRule pluralRuleFunc) pluralop.Category {
	if !operand.finite {
		return pluralop.Other
	}
	return pluralCategoryForNotation(cardinalRule, operand.formatted, operand.exponent)
}

// applyStylePatternForPlural preserves the input partition for range plural selection.
func applyStylePatternForPlural(parts []Part, plural pluralop.Category, state *decimalFormatState) []Part {
	resolved := state.resolved
	style := resolved.Style
	if style == PercentStyle {
		parts = state.percent.append(parts)
	}
	if style == CurrencyStyle {
		parts = applyCurrencyPatternForPlural(parts, plural, resolved, state.currencyLoc, state.currency)
		return state.currency.applySpacing(localizeParts(parts, state.digits))
	}
	if style == UnitStyle {
		return localizeParts(applyUnitPatternForPlural(parts, plural, state.unit), state.digits)
	}
	return localizeParts(parts, state.digits)
}

func applySpecialSignDisplay(parts []Part, negative bool, nan bool, signDisplay SignDisplay, symbols cldrnumber.NumberSymbols) []Part {
	sign, ok := displaySign(signDisplay, negative, false, nan)
	if !ok {
		return parts
	}
	return prependBidiSymbol(Part{Type: sign, Value: signValue(sign, symbols)}, parts)
}

func applySignDisplay(parts []Part, negative bool, signDisplay SignDisplay, symbols cldrnumber.NumberSymbols) []Part {
	parts = withoutLeadingSign(parts)
	zero := numericPartsAreZero(parts)
	sign, ok := displaySign(signDisplay, negative, zero, false)
	if !ok {
		return parts
	}
	return prependBidiSymbol(Part{Type: sign, Value: signValue(sign, symbols)}, parts)
}

func displaySign(signDisplay SignDisplay, negative, zero, nan bool) (PartType, bool) {
	if nan {
		if signDisplay == AlwaysSignDisplay {
			return PartPlusSign, true
		}
		return "", false
	}
	switch signDisplay {
	case AlwaysSignDisplay:
		if negative {
			return PartMinusSign, true
		}
		return PartPlusSign, true
	case ExceptZeroSignDisplay:
		if zero {
			return "", false
		}
		if negative {
			return PartMinusSign, true
		}
		return PartPlusSign, true
	case NegativeSignDisplay:
		return PartMinusSign, negative && !zero
	case NeverSignDisplay:
		return "", false
	case AutoSignDisplay:
	}
	return PartMinusSign, negative
}

func withoutLeadingSign(parts []Part) []Part {
	if len(parts) == 0 {
		return parts
	}
	if parts[0].Type == PartMinusSign || parts[0].Type == PartPlusSign {
		return parts[1:]
	}
	return parts
}

func numericPartsAreZero(parts []Part) bool {
	sawDigit := false
	for _, part := range parts {
		if part.Type != PartInteger && part.Type != PartFraction {
			continue
		}
		for _, r := range part.Value {
			if r < '0' || r > '9' {
				continue
			}
			sawDigit = true
			if r != '0' {
				return false
			}
		}
	}
	return sawDigit
}

func signValue(sign PartType, symbols cldrnumber.NumberSymbols) string {
	if sign == PartPlusSign {
		return symbols.Plus
	}
	return symbols.Minus
}

func localizeParts(parts []Part, digits numbering.DigitMapper) []Part {
	if digits.IsASCII() {
		return parts
	}
	var scratch [64]byte
	for i := range parts {
		switch parts[i].Type {
		case PartInteger, PartFraction, PartExponentInteger:
			parts[i].Value = string(digits.AppendLocalized(scratch[:0], parts[i].Value))
		case PartGroup, PartDecimal, PartCurrency, PartPercentSign, PartMinusSign, PartPlusSign, PartNaN, PartInfinity, PartUnit, PartLiteral, PartExponentSeparator, PartExponentMinusSign, PartCompact, PartApproximatelySign:
		}
	}
	return parts
}
