package numberformat

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	cldrcurrency "github.com/agentable/go-intl/internal/cldr/currency"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
	cldrunit "github.com/agentable/go-intl/internal/cldr/unit"
	pluralop "github.com/agentable/go-intl/internal/plural"
)

func applyCurrencyPatternForPlural(parts []Part, plural pluralop.Category, resolved ResolvedOptions, currencyLoc cldrcurrency.Locale, currency *currencyPatternSet) []Part {
	if containsPartType(parts, PartCurrency) || currency == nil {
		return parts
	}
	if resolved.CurrencyDisplay == CurrencyDisplayName {
		name := currencyDisplayValue(currencyLoc, resolved, plural.String())
		return currency.name.pattern(plural).append(parts, name)
	}
	sign, unsigned := splitLeadingSign(parts)
	return currency.patterns.forSign(sign.Type).append(unsigned)
}

func applyUnitPatternForPlural(parts []Part, plural pluralop.Category, unit *unitPatternSet) []Part {
	if unit == nil {
		return parts
	}
	return unit.pattern(plural).append(parts)
}

func currencyDisplayValue(loc cldrcurrency.Locale, opts ResolvedOptions, plural string) string {
	code := opts.Currency
	switch opts.CurrencyDisplay {
	case CurrencyDisplayCode:
		return code
	case CurrencyDisplayName:
		if name := cldrcurrency.DisplayName(loc, code, plural); name != "" {
			return name
		}
	case CurrencyDisplayNarrowSymbol:
		if symbol := cldrcurrency.NarrowSymbol(loc, code); symbol != "" {
			return symbol
		}
	case CurrencyDisplaySymbol:
		if symbol := cldrcurrency.Symbol(loc, code); symbol != "" {
			return symbol
		}
	default:
	}
	return code
}

func pluralCategory(cardinalRule pluralRuleFunc, formatted string) pluralop.Category {
	return pluralCategoryWithExponent(cardinalRule, formatted, 0)
}

func pluralCategoryForNotation(cardinalRule pluralRuleFunc, formatted string, exponent int) pluralop.Category {
	if exponent == 0 {
		return cardinalRule(pluralop.GetOperands(formatted, 0))
	}
	return cardinalRule(pluralop.GetShiftedBytesOperands([]byte(formatted), exponent))
}

func pluralCategoryWithExponent(cardinalRule pluralRuleFunc, formatted string, exponent int) pluralop.Category {
	ops := pluralop.GetOperands(formatted, exponent)
	return cardinalRule(ops)
}

const numberPluralCategoryCount = int(pluralop.Other) + 1

var numberPluralCategories = [...]pluralop.Category{
	pluralop.Zero,
	pluralop.One,
	pluralop.Two,
	pluralop.Few,
	pluralop.Many,
	pluralop.Other,
}

type signedAffixPatterns struct {
	unsigned, negative, positive numberAffixPattern
}

func compileSignedAffixPatterns(pattern string, currency Part, symbols cldrnumber.NumberSymbols) signedAffixPatterns {
	positive, negative, hasNegative := strings.Cut(pattern, ";")
	if !hasNegative {
		negative = "-" + positive
	}
	plus := "+" + positive
	if strings.Contains(negative, "-") {
		plus = strings.ReplaceAll(negative, "-", "+")
	}
	return signedAffixPatterns{
		unsigned: compileNumberAffixPattern(positive, currency, symbols),
		negative: compileNumberAffixPattern(negative, currency, symbols),
		positive: compileNumberAffixPattern(plus, currency, symbols),
	}
}

func (p signedAffixPatterns) forSign(sign PartType) numberAffixPattern {
	switch sign {
	case PartMinusSign:
		return p.negative
	case PartPlusSign:
		return p.positive
	default:
		return p.unsigned
	}
}

func (p signedAffixPatterns) append(parts []Part) []Part {
	sign, number := splitLeadingSign(parts)
	return p.forSign(sign.Type).append(number)
}

type currencyPatternSet struct {
	patterns signedAffixPatterns
	name     currencyNamePatternSet
	spacing  cldrnumber.CurrencySpacing
}

func currencyPatterns(loc cldrnumber.Locale, currencyLoc cldrcurrency.Locale, opts ResolvedOptions, symbols cldrnumber.NumberSymbols) *currencyPatternSet {
	if opts.Style != CurrencyStyle {
		return nil
	}
	if opts.CurrencyDisplay == CurrencyDisplayName {
		var patterns currencyNamePatternSet
		for _, category := range numberPluralCategories {
			patterns[category] = compileCurrencyNamePattern(loc.CurrencyNamePattern(opts.NumberingSystem, category.String()))
		}
		return &currencyPatternSet{name: patterns}
	}
	pattern := loc.CurrencyPattern(opts.NumberingSystem, string(opts.CurrencySign))
	if opts.Notation == StandardNotation {
		if override := cldrcurrency.FormatFor(currencyLoc, opts.Currency); override != (cldrcurrency.Format{}) {
			// A currency-specific row replaces the complete style pattern,
			// including accounting; absent patterns use the locale's latn standard.
			pattern = loc.CurrencyPattern("latn", "standard")
			if override.Pattern != "" {
				pattern = override.Pattern
			}
		}
	}
	affix := Part{Type: PartCurrency, Value: currencyDisplayValue(currencyLoc, opts, "other")}
	set := &currencyPatternSet{
		patterns: compileSignedAffixPatterns(pattern, affix, symbols),
		spacing:  loc.CurrencySpacing(opts.NumberingSystem),
	}
	first, _ := utf8.DecodeRuneInString(affix.Value)
	last, _ := utf8.DecodeLastRuneInString(affix.Value)
	if unicode.IsSymbol(first) || unicode.Is(unicode.Z, first) {
		set.spacing.BeforeCurrency = ""
	}
	if unicode.IsSymbol(last) || unicode.Is(unicode.Z, last) {
		set.spacing.AfterCurrency = ""
	}
	return set
}

func (p *currencyPatternSet) hasSpacing() bool {
	return p != nil && (p.spacing.BeforeCurrency != "" || p.spacing.AfterCurrency != "")
}

// applySpacing checks localized digits: hanidec characters do not match Nd.
// Existing pattern literals and non-finite values retain their own boundaries.
func (p *currencyPatternSet) applySpacing(parts []Part) []Part {
	if !p.hasSpacing() {
		return parts
	}
	for i, part := range parts {
		if part.Type != PartCurrency {
			continue
		}
		before, after := false, false
		if i > 0 && p.spacing.BeforeCurrency != "" {
			r, _ := utf8.DecodeLastRuneInString(parts[i-1].Value)
			before = unicode.IsDigit(r)
		}
		if i+1 < len(parts) && p.spacing.AfterCurrency != "" {
			r, _ := utf8.DecodeRuneInString(parts[i+1].Value)
			after = unicode.IsDigit(r)
		}
		if !before && !after {
			return parts
		}
		out := make([]Part, 0, len(parts)+2)
		out = append(out, parts[:i]...)
		if before {
			out = appendLiteral(out, p.spacing.BeforeCurrency)
		}
		out = append(out, part)
		if after {
			out = appendLiteral(out, p.spacing.AfterCurrency)
		}
		return append(out, parts[i+1:]...)
	}
	return parts
}

type currencyNamePattern struct {
	prefix, between, suffix string
	currencyFirst           bool
}

type currencyNamePatternSet [numberPluralCategoryCount]currencyNamePattern

func (p currencyNamePatternSet) pattern(plural pluralop.Category) currencyNamePattern {
	if int(plural) < len(p) {
		return p[plural]
	}
	return p[pluralop.Other]
}

func compileCurrencyNamePattern(pattern string) currencyNamePattern {
	numberIndex := strings.Index(pattern, "{0}")
	currencyIndex := strings.Index(pattern, "{1}")
	if currencyIndex < numberIndex {
		prefix, rest, _ := strings.Cut(pattern, "{1}")
		between, suffix, _ := strings.Cut(rest, "{0}")
		return currencyNamePattern{prefix: prefix, between: between, suffix: suffix, currencyFirst: true}
	}
	prefix, rest, _ := strings.Cut(pattern, "{0}")
	between, suffix, _ := strings.Cut(rest, "{1}")
	return currencyNamePattern{prefix: prefix, between: between, suffix: suffix}
}

func (p currencyNamePattern) append(number []Part, name string) []Part {
	out := make([]Part, 0, len(number)+4)
	out = appendLiteral(out, p.prefix)
	if p.currencyFirst {
		out = append(out, Part{Type: PartCurrency, Value: name})
		out = appendLiteral(out, p.between)
		out = append(out, number...)
	} else {
		out = append(out, number...)
		out = appendLiteral(out, p.between)
		out = append(out, Part{Type: PartCurrency, Value: name})
	}
	return appendLiteral(out, p.suffix)
}

func appendLiteral(parts []Part, value string) []Part {
	if value == "" {
		return parts
	}
	return append(parts, Part{Type: PartLiteral, Value: value})
}

func prependBidiSymbol(part Part, parts []Part) []Part {
	return append(appendBidiSymbol(nil, part), parts...)
}

func appendBidiSymbol(parts []Part, part Part) []Part {
	value := part.Value
	coreWithSuffix := strings.TrimLeftFunc(value, isBidiSignMark)
	core := strings.TrimRightFunc(coreWithSuffix, isBidiSignMark)
	parts = appendLiteral(parts, value[:len(value)-len(coreWithSuffix)])
	parts = append(parts, Part{Type: part.Type, Value: core})
	return appendLiteral(parts, coreWithSuffix[len(core):])
}

func isBidiSignMark(r rune) bool {
	return r == '\u061c' || r == '\u200e' || r == '\u200f'
}

type numberAffixPattern struct {
	prefix     []Part
	suffix     []Part
	prefixText string
	suffixText string
}

func compileNumberAffixPattern(pattern string, currency Part, symbols cldrnumber.NumberSymbols) numberAffixPattern {
	start, end := numberPatternBounds(pattern)
	if start < 0 {
		prefix := compileAffixLiteral(pattern, currency, symbols)
		if len(prefix) == 0 && currency.Type == PartCurrency {
			prefix = []Part{currency}
		}
		return numberAffixPattern{prefix: prefix, prefixText: partsText(prefix)}
	}
	prefix := compileAffixLiteral(pattern[:start], currency, symbols)
	suffix := compileAffixLiteral(pattern[end:], currency, symbols)
	return numberAffixPattern{
		prefix:     prefix,
		suffix:     suffix,
		prefixText: partsText(prefix),
		suffixText: partsText(suffix),
	}
}

func (p numberAffixPattern) append(parts []Part) []Part {
	return joinPatternParts(p.prefix, parts, p.suffix)
}

func compileAffixLiteral(text string, currency Part, symbols cldrnumber.NumberSymbols) []Part {
	var out []Part
	var literal strings.Builder
	flush := func() {
		if literal.Len() == 0 {
			return
		}
		if n := len(out); n > 0 && out[n-1].Type == PartLiteral {
			out[n-1].Value += literal.String()
		} else {
			out = append(out, Part{Type: PartLiteral, Value: literal.String()})
		}
		literal.Reset()
	}
	appendMergedBidi := func(part Part) {
		value := part.Value
		coreWithSuffix := strings.TrimLeftFunc(value, isBidiSignMark)
		core := strings.TrimRightFunc(coreWithSuffix, isBidiSignMark)
		if lead := value[:len(value)-len(coreWithSuffix)]; lead != "" {
			literal.WriteString(lead)
		}
		flush()
		out = append(out, Part{Type: part.Type, Value: core})
		if trail := coreWithSuffix[len(core):]; trail != "" {
			literal.WriteString(trail)
		}
	}
	for _, r := range text {
		switch r {
		case '¤':
			if currency.Type == PartCurrency {
				appendMergedBidi(currency)
				continue
			}
			literal.WriteRune(r)
		case '%':
			appendMergedBidi(Part{Type: PartPercentSign, Value: symbols.Percent})
		case '-':
			appendMergedBidi(Part{Type: PartMinusSign, Value: symbols.Minus})
		case '+':
			appendMergedBidi(Part{Type: PartPlusSign, Value: symbols.Plus})
		default:
			literal.WriteRune(r)
		}
	}
	flush()
	return out
}

type unitPatternSet [numberPluralCategoryCount]simpleUnitPattern

func resolveUnitPatterns(loc cldrlocale.Locale, opts ResolvedOptions, cardinalRule pluralRuleFunc, localeName string) (*unitPatternSet, error) {
	if opts.Style != UnitStyle {
		return nil, nil
	}
	unit := opts.Unit
	width := string(opts.UnitDisplay)
	numerator, denominator, compound := strings.Cut(unit, "-per-")
	if !compound {
		out := simpleUnitPatterns(loc, unit, width)
		return &out, nil
	}
	if directPatterns, ok := generatedUnitPatterns(loc, unit, width); ok {
		out := compileCompoundUnitPatternSet(directPatterns)
		return &out, nil
	}
	numeratorPatterns, ok := generatedUnitPatterns(loc, numerator, width)
	if !ok {
		return nil, missingUnitPatternError(localeName, numerator, width)
	}

	var out unitPatternSet
	if perUnit := cldrunit.PerUnitPattern(loc, denominator, width); perUnit != "" {
		for _, category := range numberPluralCategories {
			pattern := strings.Replace(perUnit, "{0}", numeratorPatterns[category], 1)
			out[category] = compileCompoundUnitPattern(pattern)
		}
		return &out, nil
	}

	denominatorPatterns, ok := generatedUnitPatterns(loc, denominator, width)
	if !ok {
		return nil, missingUnitPatternError(localeName, denominator, width)
	}
	compoundPattern := cldrunit.CompoundUnitPattern(loc, width)
	if compoundPattern == "" {
		return nil, fmt.Errorf("numberformat: compound unit pattern missing for locale %q and width %q", localeName, width)
	}
	denominatorPattern := denominatorPatterns[pluralCategory(cardinalRule, "1")]
	denominatorText := strings.TrimSpace(strings.Replace(denominatorPattern, "{0}", "", 1))
	for _, category := range numberPluralCategories {
		pattern := strings.Replace(compoundPattern, "{0}", numeratorPatterns[category], 1)
		pattern = strings.Replace(pattern, "{1}", denominatorText, 1)
		out[category] = compileCompoundUnitPattern(pattern)
	}
	return &out, nil
}

func simpleUnitPatterns(loc cldrlocale.Locale, unit, width string) unitPatternSet {
	other := cldrunit.UnitPattern(loc, unit, width, "other")
	if other == "" {
		other = defaultUnitPattern(unit)
	}
	var out unitPatternSet
	for _, category := range numberPluralCategories {
		pattern := cldrunit.UnitPattern(loc, unit, width, category.String())
		if pattern == "" {
			pattern = other
		}
		out[category] = compileCompoundUnitPattern(pattern)
	}
	return out
}

func generatedUnitPatterns(loc cldrlocale.Locale, unit, width string) ([numberPluralCategoryCount]string, bool) {
	other := cldrunit.UnitPattern(loc, unit, width, "other")
	if other == "" {
		return [numberPluralCategoryCount]string{}, false
	}
	var out [numberPluralCategoryCount]string
	for _, category := range numberPluralCategories {
		pattern := cldrunit.UnitPattern(loc, unit, width, category.String())
		if pattern == "" {
			pattern = other
		}
		out[category] = pattern
	}
	return out, true
}

func compileCompoundUnitPatternSet(patterns [numberPluralCategoryCount]string) unitPatternSet {
	var out unitPatternSet
	for _, category := range numberPluralCategories {
		out[category] = compileCompoundUnitPattern(patterns[category])
	}
	return out
}

func missingUnitPatternError(localeName, unit, width string) error {
	return fmt.Errorf("numberformat: unit pattern missing for locale %q, unit %q, and width %q", localeName, unit, width)
}

func defaultUnitPattern(unit string) string {
	var b strings.Builder
	b.Grow(len("{0} ") + len(unit))
	b.WriteString("{0} ")
	b.WriteString(unit)
	return b.String()
}

func (p *unitPatternSet) pattern(plural pluralop.Category) simpleUnitPattern {
	if int(plural) < len(p) {
		return p[plural]
	}
	return p[pluralop.Other]
}

type simpleUnitPattern struct {
	prefix     []Part
	suffix     []Part
	prefixText string
	suffixText string
	omitNumber bool
}

func compileCompoundUnitPattern(pattern string) simpleUnitPattern {
	before, after, ok := strings.Cut(pattern, "{0}")
	if !ok {
		return simpleUnitPattern{
			suffix:     []Part{{Type: PartUnit, Value: pattern}},
			suffixText: pattern,
			omitNumber: true,
		}
	}
	return simpleUnitPattern{
		prefix:     appendCompoundUnitPrefix(nil, before),
		suffix:     appendCompoundUnitSuffix(nil, after),
		prefixText: before,
		suffixText: after,
	}
}

func appendCompoundUnitPrefix(parts []Part, text string) []Part {
	unitText := strings.TrimRightFunc(text, unicode.IsSpace)
	if unitText != "" {
		parts = append(parts, Part{Type: PartUnit, Value: unitText})
	}
	if spaces := text[len(unitText):]; spaces != "" {
		parts = append(parts, Part{Type: PartLiteral, Value: spaces})
	}
	return parts
}

func appendCompoundUnitSuffix(parts []Part, text string) []Part {
	unitText := strings.TrimLeftFunc(text, unicode.IsSpace)
	if spaces := text[:len(text)-len(unitText)]; spaces != "" {
		parts = append(parts, Part{Type: PartLiteral, Value: spaces})
	}
	if unitText != "" {
		parts = append(parts, Part{Type: PartUnit, Value: unitText})
	}
	return parts
}

func (p simpleUnitPattern) append(parts []Part) []Part {
	if p.omitNumber {
		// Keep the sign and its bidi literals as separate parts.
		_, body := splitLeadingSign(parts)
		parts = parts[:len(parts)-len(body)]
	}
	return joinPatternParts(p.prefix, parts, p.suffix)
}

// splitLeadingSign consumes only the leading sign partition. Its bidi literals
// move with the sign when a style program supplies the corresponding affix.
func splitLeadingSign(parts []Part) (Part, []Part) {
	i := 0
	for i < len(parts) && parts[i].Type == PartLiteral && strings.TrimFunc(parts[i].Value, isBidiSignMark) == "" {
		i++
	}
	if i == len(parts) || (parts[i].Type != PartMinusSign && parts[i].Type != PartPlusSign) {
		return Part{}, parts
	}
	sign := parts[i]
	end := i + 1
	for end < len(parts) && parts[end].Type == PartLiteral && strings.TrimFunc(parts[end].Value, isBidiSignMark) == "" {
		end++
	}
	sign.Value = partsText(parts[:end])
	return sign, parts[end:]
}

func appendPatternTextParts(parts []Part, text string, typ PartType) []Part {
	isLiteral := func(r rune) bool {
		return unicode.IsSpace(r) || typ == PartCompact && isBidiSignMark(r)
	}
	for text != "" {
		trimmed := strings.TrimLeftFunc(text, isLiteral)
		if len(trimmed) != len(text) {
			parts = append(parts, Part{Type: PartLiteral, Value: text[:len(text)-len(trimmed)]})
			text = trimmed
			continue
		}
		idx := strings.IndexFunc(text, isLiteral)
		if idx < 0 {
			return append(parts, Part{Type: typ, Value: text})
		}
		if idx > 0 {
			parts = append(parts, Part{Type: typ, Value: text[:idx]})
		}
		text = text[idx:]
	}
	return parts
}

func joinPatternParts(prefix, parts, suffix []Part) []Part {
	if len(prefix)+len(suffix) == 0 {
		return parts
	}
	out := make([]Part, len(prefix)+len(parts)+len(suffix))
	n := copy(out, prefix)
	n += copy(out[n:], parts)
	copy(out[n:], suffix)
	return out
}

func numberPatternBounds(pattern string) (int, int) {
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
