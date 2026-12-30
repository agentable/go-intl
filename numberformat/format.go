package numberformat

import (
	"slices"
	"strconv"
	"strings"

	pubdecimal "github.com/agentable/go-intl/decimal"
	cldrcurrency "github.com/agentable/go-intl/internal/cldr/currency"
	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
	"github.com/agentable/go-intl/internal/decimal"
	ecma402nf "github.com/agentable/go-intl/internal/ecma402/numberformat"
	"github.com/agentable/go-intl/internal/numbering"
	pluralop "github.com/agentable/go-intl/internal/plural"
)

// FormatInt formats a signed 64-bit integer.
func (f *NumberFormat) FormatInt(v int64) string {
	var out [128]byte
	return string(f.appendInt(out[:0], v))
}

// FormatFloat formats a float64 (preserving -0, NaN, and ±Infinity).
func (f *NumberFormat) FormatFloat(v float64) string {
	var out [128]byte
	return string(f.appendDecimal(out[:0], decimal.FromFloat64(v)))
}

// AppendFormat appends the formatted representation of v to dst.
func (f *NumberFormat) AppendFormat(dst []byte, v pubdecimal.Value) []byte {
	input := decimal.Input(v)
	state := &f.formatState
	if state.fastInt {
		if n, ok := input.Int64(); ok {
			return appendIntegerDirect(dst, n < 0, decimal.Int64Magnitude(n), state)
		}
		if u, ok := input.Uint64(); ok {
			return appendIntegerDirect(dst, false, u, state)
		}
	}
	return f.appendDecimal(dst, input.Decimal())
}

// Format formats an exact numeric value.
func (f *NumberFormat) Format(v pubdecimal.Value) string {
	var out [128]byte
	return string(f.AppendFormat(out[:0], v))
}

// FormatToParts formats an exact numeric value into ECMA-402 parts.
func (f *NumberFormat) FormatToParts(v pubdecimal.Value) []Part {
	parts := formatDecimalToPartsAppend(nil, decimal.Input(v).Decimal(), &f.formatState)
	if f.formatState.unit != nil {
		return joinUnitSpacing(parts)
	}
	return parts
}

func (f *NumberFormat) appendInt(dst []byte, v int64) []byte {
	state := &f.formatState
	if state.fastInt {
		return appendIntegerDirect(dst, v < 0, decimal.Int64Magnitude(v), state)
	}
	return f.appendDecimal(dst, decimal.FromInt64(v))
}

func (f *NumberFormat) appendDecimal(dst []byte, d decimal.Decimal) []byte {
	state := &f.formatState
	if state.resolved.Notation != StandardNotation && state.currency.hasSpacing() {
		var scratch [16]Part
		parts := formatDecimalToPartsAppend(scratch[:0], d, state)
		return appendPartsText(dst, parts)
	}
	return appendDecimalDirect(dst, d, state)
}

func appendPartsText(dst []byte, parts []Part) []byte {
	for _, p := range parts {
		dst = append(dst, p.Value...)
	}
	return dst
}

type decimalFormatState struct {
	dataLocale      string
	resolved        ResolvedOptions
	symbols         cldrnumber.NumberSymbols
	digits          numbering.DigitMapper
	grouping        digitGrouping
	digitOptions    ecma402nf.ResolvedDigitOptions
	cardinalRule    pluralRuleFunc
	currencyLoc     cldrcurrency.Locale
	currency        *currencyPatternSet
	unit            *unitPatternSet
	compact         *compactPatternSet
	percent         *percentPatternSet
	hasFracResolved bool
	fastInt         bool
}

func appendIntegerDirect(dst []byte, negative bool, mag uint64, state *decimalFormatState) []byte {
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
			category, _ = state.styleCategories(pluralop.GetUnsignedIntegerOperands(mag))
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
			category, _ = state.styleCategories(pluralop.GetBytesOperands(op, 0))
		}
	}
	var bodyBuf [96]byte
	body := appendGroupedDigits(bodyBuf[:0], intDigits, nil, fracZeros, state.grouping, state.symbols, state.digits)
	return appendStyleDirect(dst, sign, body, false, category, state)
}

func appendDecimalDirect(dst []byte, d decimal.Decimal, state *decimalFormatState) []byte {
	resolved := state.resolved
	symbols := state.symbols
	if d.IsNaN() {
		sign, hasSign := displaySign(resolved.SignDisplay, false, false, true)
		if !hasSign {
			sign = ""
		}
		return appendStyleDirect(dst, sign, []byte(symbols.NaN), false, pluralop.Other, state)
	}
	if d.IsInf() {
		sign, hasSign := displaySign(resolved.SignDisplay, d.Negative(), false, false)
		if !hasSign {
			sign = ""
		}
		return appendStyleDirect(dst, sign, []byte(symbols.Infinity), false, pluralop.Other, state)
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
		// Prefer the caller's buffer when it has more room than the scratch buffer.
		if resolved.Style == DecimalStyle && cap(dst)-len(dst) > len(bodyBuf) {
			dst = append(dst, signValue(sign, symbols)...)
			return appendGroupedDigits(dst, intPart, fracPart, 0, state.grouping, symbols, state.digits)
		}
		body = appendGroupedDigits(bodyBuf[:0], intPart, fracPart, 0, state.grouping, symbols, state.digits)
	case CompactNotation:
		var magnitude int
		formatted, magnitude = ecma402nf.FormatCompactAppend(numBuf[:0], d, state.digitOptions, state.compact.exponentForMagnitude)
		entry := state.compact.patternForMagnitude(magnitude)
		unsigned := trimMinusBytes(formatted)
		var cp compactAffixPattern
		cp, pluralExp = entry.forValue(unsigned, d.Negative(), state.cardinalRule)
		s, hasSign := displaySign(resolved.SignDisplay, d.Negative(), bytesAreZero(unsigned), false)
		if hasSign {
			sign = s
		}
		if cp.set {
			var affix numberAffixPattern
			affix, sign = cp.forSign(sign)
			body = append(bodyBuf[:0], affix.prefixText...)
			if cp.hasNumber {
				intPart, fracPart := splitDecimalBytes(unsigned)
				body = appendGroupedDigits(body, intPart, fracPart, 0, state.grouping, symbols, state.digits)
			}
			body = append(body, affix.suffixText...)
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
			return appendStyleDirect(dst, "", []byte(symbols.NaN), false, pluralop.Other, state)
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
		category, _ = state.styleCategories(pluralop.GetShiftedBytesOperands(formatted, pluralExp))
	}
	return appendStyleDirect(dst, sign, body, hasCurrency, category, state)
}

func appendStyleDirect(dst []byte, sign PartType, body []byte, hasCurrency bool, category pluralop.Category, state *decimalFormatState) []byte {
	signText := signValue(sign, state.symbols)
	switch state.resolved.Style {
	case DecimalStyle:
		dst = append(dst, signText...)
		return append(dst, body...)
	case PercentStyle:
		p := state.percent.forSign(sign)
		dst = append(dst, p.prefixText...)
		dst = append(dst, body...)
		return append(dst, p.suffixText...)
	case CurrencyStyle:
		if hasCurrency {
			dst = append(dst, signText...)
			return append(dst, body...)
		}
		if state.resolved.CurrencyDisplay == CurrencyDisplayName {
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
		p := state.currency.patterns.forSign(sign)
		dst = append(dst, p.prefixText...)
		if n := len(p.prefix); n > 0 && p.prefix[n-1].Type == PartCurrency {
			dst = append(dst, state.currency.spaceAfterCurrency(body)...)
		}
		dst = append(dst, body...)
		if len(p.suffix) > 0 && p.suffix[0].Type == PartCurrency {
			dst = append(dst, state.currency.spaceBeforeCurrency(body)...)
		}
		return append(dst, p.suffixText...)
	case UnitStyle:
		p := state.unit.pattern(category)
		dst = append(dst, p.prefixText...)
		dst = append(dst, signText...)
		if !p.omitNumber {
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
		// Reserve at least the grouped integer before appending small groups.
		dst = slices.Grow(dst, len(intDigits)+groupCount*len(symbols.Group))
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
	parts, _ = applyStylePattern(parts, operand, state)
	return parts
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

func (o stylePluralOperand) operands() pluralop.OperandsRecord {
	if o.exponent == 0 {
		return pluralop.GetOperands(o.formatted, 0)
	}
	return pluralop.GetShiftedBytesOperands([]byte(o.formatted), o.exponent)
}

func applyStylePattern(parts []Part, operand stylePluralOperand, state *decimalFormatState) ([]Part, pluralop.Category) {
	pattern, cardinal := pluralop.Other, pluralop.Other
	if operand.finite && styleUsesPluralCategory(state.resolved) {
		pattern, cardinal = state.styleCategories(operand.operands())
	}
	return applyStylePatternForPlural(parts, pattern, state), cardinal
}

func styleUsesPluralCategory(resolved ResolvedOptions) bool {
	return resolved.Style == UnitStyle ||
		(resolved.Style == CurrencyStyle && resolved.CurrencyDisplay == CurrencyDisplayName)
}

// A word meaning one or two cannot convey every value in its plural category.
// Keep the cardinal category for ranges even when the unit needs a numeric pattern.
func (state *decimalFormatState) styleCategories(operands pluralop.OperandsRecord) (pattern, cardinal pluralop.Category) {
	cardinal = state.cardinalRule(operands)
	if state.unit == nil || !state.unit.pattern(cardinal).omitNumber {
		return cardinal, cardinal
	}
	if cardinal == pluralop.One && operands.N.Equal(1) || cardinal == pluralop.Two && operands.N.Equal(2) {
		return cardinal, cardinal
	}
	return pluralop.Other, cardinal
}

// applyStylePatternForPlural preserves the input partition for range plural selection.
func applyStylePatternForPlural(parts []Part, plural pluralop.Category, state *decimalFormatState) []Part {
	resolved := state.resolved
	style := resolved.Style
	if style == PercentStyle && state.percent != nil {
		parts = state.percent.append(parts, state.symbols)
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
	unsigned := withoutLeadingSign(parts)
	sign, ok := displaySign(signDisplay, negative, numericPartsAreZero(unsigned), false)
	if !ok {
		return unsigned
	}
	// appendDecimalParts already emitted a plain minus sign. Direction
	// marks still need separate literal parts.
	if len(parts) > len(unsigned) && parts[0].Type == sign && strings.IndexFunc(parts[0].Value, isBidiSignMark) < 0 {
		return parts
	}
	return prependBidiSymbol(Part{Type: sign, Value: signValue(sign, symbols)}, unsigned)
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
	if sign == PartMinusSign {
		return symbols.Minus
	}
	return ""
}

func localizeParts(parts []Part, digits numbering.DigitMapper) []Part {
	if digits.IsASCII() {
		return parts
	}
	isDigits := func(typ PartType) bool {
		return typ == PartInteger || typ == PartFraction || typ == PartExponentInteger
	}
	var buf [96]byte
	out := buf[:0]
	digitCount := 0
	for i := range parts {
		if isDigits(parts[i].Type) {
			digitCount += len(parts[i].Value)
			out = digits.AppendLocalized(out, parts[i].Value)
		}
	}
	if digitCount == 0 {
		return parts
	}
	// Each ASCII digit maps to the same UTF-8 width within a numbering system.
	width := len(out) / digitCount
	backing := string(out)
	for i := range parts {
		if isDigits(parts[i].Type) {
			n := len(parts[i].Value) * width
			parts[i].Value = backing[:n]
			backing = backing[n:]
		}
	}
	return parts
}
