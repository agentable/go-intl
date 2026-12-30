package numberformat

import (
	"fmt"
	"slices"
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

func (p signedAffixPatterns) append(parts []Part, symbols cldrnumber.NumberSymbols) []Part {
	sign, end := leadingSign(parts)
	// The compact prefix can start with its own direction mark. Only move
	// the literal emitted by appendBidiSymbol for the sign itself.
	if end > 0 && end < len(parts) && parts[end].Type == PartLiteral {
		value := signValue(sign.Type, symbols)
		suffix := value[len(strings.TrimRightFunc(value, isBidiSignMark)):]
		if suffix != "" && parts[end].Value == suffix {
			end++
		}
	}
	return p.forSign(sign.Type).append(parts[end:])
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

// Check the localized boundary. In particular, hanidec digits are not Nd.
func (p *currencyPatternSet) spaceAfterCurrency(next []byte) string {
	if p.spacing.AfterCurrency != "" {
		if r, _ := utf8.DecodeRune(next); unicode.IsDigit(r) {
			return p.spacing.AfterCurrency
		}
	}
	return ""
}

func (p *currencyPatternSet) spaceBeforeCurrency(prev []byte) string {
	if p.spacing.BeforeCurrency != "" {
		if r, _ := utf8.DecodeLastRune(prev); unicode.IsDigit(r) {
			return p.spacing.BeforeCurrency
		}
	}
	return ""
}

func (p *currencyPatternSet) applySpacing(parts []Part) []Part {
	if !p.hasSpacing() {
		return parts
	}
	for i, part := range parts {
		if part.Type != PartCurrency {
			continue
		}
		var before, after string
		if i > 0 {
			before = p.spaceBeforeCurrency([]byte(parts[i-1].Value))
		}
		if i+1 < len(parts) {
			after = p.spaceAfterCurrency([]byte(parts[i+1].Value))
		}
		if before == "" && after == "" {
			return parts
		}
		out := make([]Part, 0, len(parts)+2)
		out = append(out, parts[:i]...)
		out = appendLiteral(out, before)
		out = append(out, part)
		out = appendLiteral(out, after)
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
		out = appendBidiSymbol(out, Part{Type: PartCurrency, Value: name})
		out = appendLiteral(out, p.between)
		out = append(out, number...)
	} else {
		out = append(out, number...)
		out = appendLiteral(out, p.between)
		out = appendBidiSymbol(out, Part{Type: PartCurrency, Value: name})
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
	denominatorPattern := denominatorPatterns[cardinalRule(pluralop.GetIntegerOperands(1))]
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

func isAffixLiteral(r rune) bool {
	return unicode.IsSpace(r) || isBidiSignMark(r)
}

// A compact number and its unit can each contribute to one separator.
// In ranges, combine literals only after assigning them to the same source.
func joinUnitSpacing(parts []Part) []Part {
	for i := 1; i < len(parts); i++ {
		if parts[i-1].Type != PartLiteral || parts[i].Type != PartLiteral {
			continue
		}
		beforeUnit := i+1 < len(parts) && parts[i+1].Type == PartUnit
		afterUnit := i >= 2 && parts[i-2].Type == PartUnit
		if (beforeUnit || afterUnit) && strings.TrimFunc(parts[i-1].Value, isAffixLiteral) == "" && strings.TrimFunc(parts[i].Value, isAffixLiteral) == "" {
			parts[i-1].Value += parts[i].Value
			return slices.Delete(parts, i, i+1)
		}
	}
	return parts
}

func appendCompoundUnitPrefix(parts []Part, text string) []Part {
	unitText := strings.TrimRightFunc(text, isAffixLiteral)
	if unitText != "" {
		parts = append(parts, Part{Type: PartUnit, Value: unitText})
	}
	return appendLiteral(parts, text[len(unitText):])
}

func appendCompoundUnitSuffix(parts []Part, text string) []Part {
	unitText := strings.TrimLeftFunc(text, isAffixLiteral)
	parts = appendLiteral(parts, text[:len(text)-len(unitText)])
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

// leadingSign finds the sign without joining it to adjacent direction marks.
func leadingSign(parts []Part) (Part, int) {
	i := 0
	for i < len(parts) && parts[i].Type == PartLiteral && strings.TrimFunc(parts[i].Value, isBidiSignMark) == "" {
		i++
	}
	if i == len(parts) || !isSignPart(parts[i].Type) {
		return Part{}, 0
	}
	return parts[i], i + 1
}

// splitLeadingSign moves adjacent bidi literals with the sign when a style
// program supplies the corresponding affix.
func splitLeadingSign(parts []Part) (Part, []Part) {
	sign, end := leadingSign(parts)
	if end == 0 {
		return Part{}, parts
	}
	for end < len(parts) && parts[end].Type == PartLiteral && strings.TrimFunc(parts[end].Value, isBidiSignMark) == "" {
		end++
	}
	if end > 1 {
		sign.Value = partsText(parts[:end])
	}
	return sign, parts[end:]
}

func appendPatternTextParts(parts []Part, text string, typ PartType) []Part {
	for text != "" {
		trimmed := strings.TrimLeftFunc(text, isAffixLiteral)
		if len(trimmed) != len(text) {
			parts = append(parts, Part{Type: PartLiteral, Value: text[:len(text)-len(trimmed)]})
			text = trimmed
			continue
		}
		idx := strings.IndexFunc(text, isAffixLiteral)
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
