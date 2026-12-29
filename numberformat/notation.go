package numberformat

import (
	"fmt"
	"strconv"
	"strings"

	cldrcurrency "github.com/agentable/go-intl/internal/cldr/currency"
	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
	"github.com/agentable/go-intl/internal/decimal"
	ecma402nf "github.com/agentable/go-intl/internal/ecma402/numberformat"
	cldrpattern "github.com/agentable/go-intl/internal/pattern"
	pluralop "github.com/agentable/go-intl/internal/plural"
)

func formatCompactAppend(parts []Part, d decimal.Decimal, state *decimalFormatState) ([]Part, stylePluralOperand) {
	symbols := state.symbols
	resolved := state.resolved
	signDisplay := resolved.SignDisplay
	grouping := state.grouping
	digitOptions := state.digitOptions
	cardinalRule := state.cardinalRule
	compact := state.compact
	formatted, magnitude := ecma402nf.FormatCompact(d, digitOptions, compact.exponentForMagnitude)
	entry := compact.patternForMagnitude(magnitude)
	pat, exponent := entry.forValue(trimMinusBytes([]byte(formatted)), d.Negative(), cardinalRule)
	parts = appendDecimalParts(parts, formatted, grouping, symbols)
	parts = applySignDisplay(parts, d.Negative(), signDisplay, symbols)
	return pat.append(parts), stylePluralOperand{formatted: formatted, exponent: exponent, finite: true}
}

func (p *compactPatternEntry) forValue(unsigned []byte, negative bool, cardinalRule pluralRuleFunc) (compactAffixPattern, int) {
	if p == nil {
		return compactAffixPattern{}, 0
	}
	if !negative && p.exactOne.set && isCompactOne(unsigned) {
		return p.exactOne, p.exponent
	}
	category := cardinalRule(pluralop.GetBytesOperands(unsigned, p.exponent))
	return p.pattern(category), p.exponent
}

// Integer padding and visible fraction zeros do not affect an exact-one pattern.
func isCompactOne(unsigned []byte) bool {
	for len(unsigned) > 0 && unsigned[0] == '0' {
		unsigned = unsigned[1:]
	}
	if len(unsigned) == 0 || unsigned[0] != '1' {
		return false
	}
	if len(unsigned) == 1 {
		return true
	}
	if unsigned[1] != '.' {
		return false
	}
	for i := 2; i < len(unsigned); i++ {
		if unsigned[i] != '0' {
			return false
		}
	}
	return true
}

func formatScientificAppend(parts []Part, d decimal.Decimal, notation Notation, state *decimalFormatState) ([]Part, stylePluralOperand) {
	symbols := state.symbols
	resolved := state.resolved
	signDisplay := resolved.SignDisplay
	grouping := state.grouping
	digitOptions := state.digitOptions
	formatted, exponent, ok := ecma402nf.FormatScientific(d, digitOptions, notation == EngineeringNotation)
	if !ok {
		return append(parts, Part{Type: PartNaN, Value: symbols.NaN}), stylePluralOperand{}
	}
	parts = appendDecimalParts(parts, formatted, grouping, symbols)
	parts = applySignDisplay(parts, d.Negative(), signDisplay, symbols)
	parts = append(parts, Part{Type: PartExponentSeparator, Value: symbols.Exponential})
	pluralExponent := exponent
	if exponent < 0 {
		parts = appendBidiSymbol(parts, Part{Type: PartExponentMinusSign, Value: symbols.Minus})
		exponent = -exponent
	}
	exponentInteger := strconv.Itoa(exponent)
	parts = append(parts, Part{Type: PartExponentInteger, Value: exponentInteger})
	return parts, stylePluralOperand{formatted: formatted, exponent: pluralExponent, finite: true}
}

type compactPatternSet [cldrpattern.MaxCompactMagnitude + 1]*compactPatternEntry

type compactPatternEntry struct {
	exponent int
	patterns [numberPluralCategoryCount]compactAffixPattern
	exactOne compactAffixPattern
}

func compactPatterns(loc cldrnumber.Locale, currencyLoc cldrcurrency.Locale, opts ResolvedOptions, symbols cldrnumber.NumberSymbols) (*compactPatternSet, error) {
	if opts.Notation != CompactNotation {
		return nil, nil
	}
	display := string(opts.CompactDisplay)
	var currency Part
	if opts.Style == CurrencyStyle && opts.CurrencyDisplay != CurrencyDisplayName {
		currency = Part{Type: PartCurrency, Value: currencyDisplayValue(currencyLoc, opts, "other")}
	}
	for _, candidateDisplay := range []string{display, string(ShortCompactDisplay)} {
		for _, numberingSystem := range []string{opts.NumberingSystem, "latn"} {
			patterns, err := compileCompactPatternFamily(loc, opts, numberingSystem, candidateDisplay, currency, symbols)
			if err != nil || patterns != nil {
				return patterns, err
			}
		}
	}
	return nil, nil
}

func compileCompactPatternFamily(loc cldrnumber.Locale, opts ResolvedOptions, numberingSystem, display string, currency Part, symbols cldrnumber.NumberSymbols) (*compactPatternSet, error) {
	patternFor := func(magnitude int, plural string) string {
		if currency.Type == PartCurrency {
			return loc.CurrencyCompactPattern(numberingSystem, display, magnitude, plural, false)
		}
		return loc.CompactPattern(numberingSystem, display, magnitude, plural)
	}
	var set compactPatternSet
	for magnitude := cldrpattern.MinCompactMagnitude; magnitude < len(set); magnitude++ {
		other := patternFor(magnitude, "other")
		if other == "" {
			set[magnitude] = set[magnitude-1]
			continue
		}
		entry := &compactPatternEntry{}
		for _, category := range numberPluralCategories {
			raw := patternFor(magnitude, category.String())
			if category != pluralop.Other && raw == other {
				continue
			}
			parsed, err := cldrpattern.ParseCompact(magnitude, raw)
			if err != nil {
				return nil, fmt.Errorf("numberformat: compact pattern locale %s numberingSystem %s display %s magnitude %d plural %s: %w", opts.Locale, numberingSystem, display, magnitude, category, err)
			}
			entry.patterns[category] = compileCompactAffixPattern(parsed, currency, symbols)
			if category == pluralop.Other {
				entry.exponent = parsed.Exponent
			}
		}
		if currency.Type != PartCurrency {
			if raw, ok := loc.ExactCompactPattern(numberingSystem, display, magnitude, "1"); ok {
				parsed, err := cldrpattern.ParseCompact(magnitude, raw)
				if err != nil {
					return nil, fmt.Errorf("numberformat: compact pattern locale %s numberingSystem %s display %s magnitude %d plural 1: %w", opts.Locale, numberingSystem, display, magnitude, err)
				}
				entry.exactOne = compileCompactAffixPattern(parsed, currency, symbols)
			}
		}
		set[magnitude] = entry
	}
	if set[len(set)-1] == nil {
		return nil, nil
	}
	return &set, nil
}

func (p *compactPatternSet) patternForMagnitude(magnitude int) *compactPatternEntry {
	if p == nil || magnitude < 0 {
		return nil
	}
	return p[min(magnitude, len(p)-1)]
}

func (p *compactPatternSet) exponentForMagnitude(magnitude int) (int, bool) {
	entry := p.patternForMagnitude(magnitude)
	if entry == nil {
		return 0, false
	}
	return entry.exponent, true
}

func (p *compactPatternEntry) pattern(plural pluralop.Category) compactAffixPattern {
	if int(plural) < len(p.patterns) {
		if pattern := p.patterns[plural]; pattern.set {
			return pattern
		}
	}
	return p.patterns[pluralop.Other]
}

type compactAffixPattern struct {
	unsigned    numberAffixPattern
	signed      *signedAffixPatterns
	hasNumber   bool
	hasCurrency bool
	set         bool
}

func compileCompactAffixPattern(pattern cldrpattern.CompactPattern, currency Part, symbols cldrnumber.NumberSymbols) compactAffixPattern {
	unsigned := compileCompactAffixes(pattern.CompactAffixes, currency, Part{})
	out := compactAffixPattern{
		unsigned:    unsigned,
		hasNumber:   pattern.HasNumber,
		hasCurrency: currency.Type == PartCurrency && (containsPartType(unsigned.prefix, PartCurrency) || containsPartType(unsigned.suffix, PartCurrency)),
		set:         true,
	}
	if pattern.Negative != nil && (out.hasCurrency || pattern.Negative.Minus >= 0) {
		// An explicit minus marks the slot for both signs. Accounting-style
		// negatives without a minus use the ordinary leading plus.
		plus := *pattern.Negative
		if plus.Minus < 0 {
			plus = pattern.CompactAffixes
		}
		out.signed = &signedAffixPatterns{
			unsigned: unsigned,
			negative: compileCompactAffixes(*pattern.Negative, currency, Part{Type: PartMinusSign, Value: symbols.Minus}),
			positive: compileCompactAffixes(plus, currency, Part{Type: PartPlusSign, Value: symbols.Plus}),
		}
	}
	return out
}

func compileCompactAffixes(affixes cldrpattern.CompactAffixes, currency, sign Part) numberAffixPattern {
	compile := func(text string, suffix bool) []Part {
		i := affixes.Minus
		if sign.Type == "" || i < 0 || affixes.MinusInSuffix != suffix {
			return compileCompactAffixParts(text, currency)
		}
		parts := compileCompactAffixParts(text[:i], currency)
		parts = appendBidiSymbol(parts, sign)
		return append(parts, compileCompactAffixParts(text[i+1:], currency)...)
	}
	prefix, suffix := compile(affixes.Prefix, false), compile(affixes.Suffix, true)
	if sign.Type == PartPlusSign && affixes.Minus < 0 {
		prefix = prependBidiSymbol(sign, prefix)
	}
	return numberAffixPattern{
		prefix: prefix, suffix: suffix,
		prefixText: partsText(prefix), suffixText: partsText(suffix),
	}
}

func (p compactAffixPattern) forSign(sign PartType) (numberAffixPattern, PartType) {
	if p.signed != nil {
		return p.signed.forSign(sign), ""
	}
	return p.unsigned, sign
}

func compileCompactAffixParts(text string, currency Part) []Part {
	if currency.Type != PartCurrency {
		return appendPatternTextParts(nil, text, PartCompact)
	}
	var parts []Part
	for {
		before, after, found := strings.Cut(text, "¤")
		parts = appendPatternTextParts(parts, before, PartCompact)
		if !found {
			return parts
		}
		parts = appendBidiSymbol(parts, currency)
		text = after
	}
}

func (p compactAffixPattern) append(parts []Part) []Part {
	if !p.set {
		return parts
	}
	sign, unsigned := splitLeadingSign(parts)
	if !p.hasNumber {
		unsigned = nil
	}
	affix, remaining := p.forSign(sign.Type)
	out := affix.append(unsigned)
	if remaining != "" {
		return prependBidiSymbol(sign, out)
	}
	return out
}
