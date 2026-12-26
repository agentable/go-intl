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
	var pat compactAffixPattern
	var exponent int
	if entry != nil {
		pat = compactPatternForFormatted(entry, formatted, d.Negative(), cardinalRule)
		exponent = entry.exponent
	}
	parts = appendDecimalParts(parts, formatted, grouping, symbols)
	parts = applySignDisplay(parts, d.Negative(), signDisplay, symbols)
	return pat.append(parts), stylePluralOperand{formatted: formatted, exponent: exponent, finite: true}
}

func compactPatternForFormatted(entry *compactPatternEntry, formatted string, negative bool, cardinalRule pluralRuleFunc) compactAffixPattern {
	if entry == nil || !entry.patterns[pluralop.Other].set {
		return compactAffixPattern{}
	}
	unsigned := strings.TrimPrefix(formatted, "-")
	if !negative && entry.exactOne.set && stringEqualOne(unsigned) {
		return entry.exactOne
	}
	category := pluralCategoryWithExponent(cardinalRule, unsigned, entry.exponent)
	return entry.pattern(category)
}

func stringEqualOne(unsigned string) bool {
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

func bytesEqualOne(unsigned []byte) bool {
	if len(unsigned) == 0 || unsigned[0] != '1' {
		return false
	}
	if len(unsigned) == 1 {
		return true
	}
	if unsigned[1] != '.' {
		return false
	}
	for _, b := range unsigned[2:] {
		if b != '0' {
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

type compactPatternSet struct {
	entries   []compactPatternEntry
	byMag     [ecma402nf.MaxCompactMagnitude + 1]*compactPatternEntry
	exponents [ecma402nf.MaxCompactMagnitude + 1]int8
}

type compactPatternEntry struct {
	magnitude, exponent int
	patterns            [numberPluralCategoryCount]compactAffixPattern
	exactOne            compactAffixPattern
}

func compactPatterns(loc cldrnumber.Locale, currencyLoc cldrcurrency.Locale, opts ResolvedOptions) (*compactPatternSet, error) {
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
			patterns, err := compileCompactPatternFamily(loc, opts, numberingSystem, candidateDisplay, currency)
			if err != nil || patterns != nil {
				return patterns, err
			}
		}
	}
	return nil, nil
}

func compileCompactPatternFamily(loc cldrnumber.Locale, opts ResolvedOptions, numberingSystem, display string, currency Part) (*compactPatternSet, error) {
	patternFor := func(magnitude int, plural string) string {
		if currency.Type == PartCurrency {
			return loc.CurrencyCompactPattern(numberingSystem, display, magnitude, plural, false)
		}
		return loc.CompactPattern(numberingSystem, display, magnitude, plural)
	}
	entries := make([]compactPatternEntry, 0, ecma402nf.MaxCompactMagnitude-ecma402nf.MinCompactMagnitude+1)
	for exponent := ecma402nf.MaxCompactMagnitude; exponent >= ecma402nf.MinCompactMagnitude; exponent-- {
		other := patternFor(exponent, "other")
		if other == "" {
			continue
		}
		entry := compactPatternEntry{
			magnitude: exponent,
		}
		for _, category := range numberPluralCategories {
			raw := patternFor(exponent, category.String())
			parsed, err := cldrpattern.ParseCompact(exponent, raw)
			if err != nil {
				return nil, fmt.Errorf("numberformat: compact pattern locale %s numberingSystem %s display %s magnitude %d plural %s: %w", opts.Locale, numberingSystem, display, exponent, category, err)
			}
			entry.patterns[category] = compileCompactAffixPattern(parsed, currency)
			if category == pluralop.Other {
				entry.exponent = parsed.Exponent
			}
		}
		if currency.Type != PartCurrency {
			if raw, ok := loc.ExactCompactPattern(numberingSystem, display, exponent, "1"); ok {
				parsed, err := cldrpattern.ParseCompact(exponent, raw)
				if err != nil {
					return nil, fmt.Errorf("numberformat: compact pattern locale %s numberingSystem %s display %s magnitude %d plural 1: %w", opts.Locale, numberingSystem, display, exponent, err)
				}
				entry.exactOne = compileCompactAffixPattern(parsed, currency)
			}
		}
		entries = append(entries, entry)
	}
	if len(entries) == 0 {
		return nil, nil
	}
	set := &compactPatternSet{entries: entries}
	for mag := range len(set.byMag) {
		set.exponents[mag] = -1
		for i := range set.entries {
			if mag >= set.entries[i].magnitude {
				set.byMag[mag] = &set.entries[i]
				set.exponents[mag] = int8(set.entries[i].exponent) // #nosec G115 -- compact exponent is bounded by CLDR magnitude <= 15.
				break
			}
		}
	}
	return set, nil
}

func (p *compactPatternSet) patternForMagnitude(magnitude int) *compactPatternEntry {
	if p == nil || magnitude < 0 {
		return nil
	}
	if magnitude >= len(p.byMag) {
		magnitude = len(p.byMag) - 1
	}
	return p.byMag[magnitude]
}

func (p *compactPatternSet) exponentForMagnitude(magnitude int) (int, bool) {
	if p == nil || magnitude < 0 {
		return 0, false
	}
	if magnitude >= len(p.exponents) {
		magnitude = len(p.exponents) - 1
	}
	exp := p.exponents[magnitude]
	if exp < 0 {
		return 0, false
	}
	return int(exp), true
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
	prefix      []Part
	suffix      []Part
	prefixText  string
	suffixText  string
	hasNumber   bool
	hasCurrency bool
	set         bool
}

func compileCompactAffixPattern(pattern cldrpattern.CompactPattern, currency Part) compactAffixPattern {
	prefix := compileCompactAffixParts(pattern.Prefix, currency)
	suffix := compileCompactAffixParts(pattern.Suffix, currency)
	return compactAffixPattern{
		prefix:      prefix,
		suffix:      suffix,
		prefixText:  partsText(prefix),
		suffixText:  partsText(suffix),
		hasNumber:   pattern.HasNumber,
		hasCurrency: currency.Type == PartCurrency && (containsPartType(prefix, PartCurrency) || containsPartType(suffix, PartCurrency)),
		set:         true,
	}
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
	out := joinPatternParts(p.prefix, unsigned, p.suffix)
	if sign.Type != "" {
		return prependBidiSymbol(sign, out)
	}
	return out
}
