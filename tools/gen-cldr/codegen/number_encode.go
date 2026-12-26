package codegen

import (
	"maps"
	"slices"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
	"github.com/agentable/go-intl/tools/gen-cldr/extract"
)

var numberSymbolFieldOrder = [...]func(cldr.NumberSymbols) string{
	func(s cldr.NumberSymbols) string { return s.Decimal },
	func(s cldr.NumberSymbols) string { return s.Group },
	func(s cldr.NumberSymbols) string { return s.Percent },
	func(s cldr.NumberSymbols) string { return s.Plus },
	func(s cldr.NumberSymbols) string { return s.Minus },
	func(s cldr.NumberSymbols) string { return s.NaN },
	func(s cldr.NumberSymbols) string { return s.Infinity },
	func(s cldr.NumberSymbols) string { return s.ApproxSign },
	func(s cldr.NumberSymbols) string { return s.RangeSign },
	func(s cldr.NumberSymbols) string { return s.PerMille },
	func(s cldr.NumberSymbols) string { return s.Exponential },
	func(s cldr.NumberSymbols) string { return s.SuperscriptingExponent },
	func(s cldr.NumberSymbols) string { return s.TimeSeparator },
	func(s cldr.NumberSymbols) string { return s.CurrencyDecimal },
	func(s cldr.NumberSymbols) string { return s.CurrencyGroup },
}

// encodeNumbers renders chunked inline-string number records with zero _data pool.
func encodeNumbers(input RuntimeInput) (payloadOutput, error) {
	data := input.Numbers
	localeIndex := localeIndexMap(input.Locales)

	locales := sortedLocaleKeys(data)
	index, main, err := appendChunkedLocaleBlobs(locales, localeIndex, func(e *blobEncoder, locale string) {
		encodeNumberLocale(e, data[locale])
	})
	if err != nil {
		return payloadOutput{}, err
	}

	var supported blobEncoder
	supported.appendInlineStringSlice(locales)

	var numberingSystems blobEncoder
	numberingSystems.appendInlineStringSlice(numberingSystemExtras(data))

	return renderPayloadFiles("number",
		payloadBlob{name: "_numberIndexBlob", bytes: index},
		payloadBlob{name: "_numberBlob", bytes: main, chunked: true},
		payloadBlob{name: "_numberSupportedBlob", bytes: supported.bytes()},
		payloadBlob{name: "_numberingSystemBlob", bytes: numberingSystems.bytes()},
	)
}

func encodeNumberLocale(e *blobEncoder, n cldr.Numbers) {
	e.appendInlineString(n.DefaultNumberingSystem)
	e.appendUvarint(uint64(n.MinimumGroupingDigits))
	encodeNumberSymbols(e, n.Symbols)
	e.appendInlineStringMap(n.DecimalPatterns)
	e.appendInlineStringMap(n.PercentPatterns)
	e.appendInlineStringMap(n.ScientificPatterns)
	encodeCurrencyPatterns(e, n.CurrencyPatterns)
	encodeCurrencySpacing(e, n.CurrencySpacing)
	encodeCurrencyNamePatterns(e, n.CurrencyNamePatterns)
	encodeCompactPatterns(e, n.CompactPatterns)
	encodeCompactPatterns(e, n.CurrencyCompactPatterns)
}

func encodeNumberSymbols(e *blobEncoder, symbols map[string]cldr.NumberSymbols) {
	appendInlineStringKeyMap(e, symbols, func(s cldr.NumberSymbols) {
		for _, field := range numberSymbolFieldOrder {
			e.appendInlineString(field(s))
		}
	})
}

func encodeCurrencyPatterns(e *blobEncoder, values map[string]map[string]string) {
	appendInlineStringKeyMap(e, values, func(signPatterns map[string]string) {
		e.appendInlineStringMap(signPatterns)
	})
}

func encodeCurrencySpacing(e *blobEncoder, values map[string]cldr.CurrencySpacing) {
	appendInlineStringKeyMap(e, values, func(spacing cldr.CurrencySpacing) {
		e.appendInlineString(spacing.BeforeCurrency)
		e.appendInlineString(spacing.AfterCurrency)
	})
}

func encodeCurrencyNamePatterns(e *blobEncoder, values map[string]map[string]string) {
	appendInlineStringKeyMap(e, values, func(pluralPatterns map[string]string) {
		e.appendInlineStringMap(pluralPatterns)
	})
}

func encodeCompactPatterns(e *blobEncoder, values map[string]map[string]map[int]map[string]string) {
	appendInlineStringKeyMap(e, values, func(displays map[string]map[int]map[string]string) {
		appendInlineStringKeyMap(e, displays, func(exps map[int]map[string]string) {
			encodeCompactExponentPatterns(e, exps)
		})
	})
}

func encodeCompactExponentPatterns(e *blobEncoder, exps map[int]map[string]string) {
	expKeys := slices.Sorted(maps.Keys(exps))
	e.appendUvarint(uint64(len(expKeys)))
	for _, exp := range expKeys {
		e.appendUvarint(uint64(exp))
		e.appendInlineStringMap(exps[exp])
	}
}

func numberingSystemExtras(numbers extract.Numbers) []string {
	seen := map[string]bool{}
	for _, data := range numbers {
		if data.DefaultNumberingSystem != "" {
			seen[data.DefaultNumberingSystem] = true
		}
		for numberingSystem := range data.Symbols {
			seen[numberingSystem] = true
		}
	}
	return slices.Sorted(maps.Keys(seen))
}
