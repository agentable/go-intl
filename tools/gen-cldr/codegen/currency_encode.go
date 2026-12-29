package codegen

import (
	"maps"
	"slices"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
	"github.com/agentable/go-intl/tools/gen-cldr/extract"
)

var currencyPluralOrder = [...]string{"zero", "one", "two", "few", "many", "other"}

// encodeCurrencies stores localized names in chunked inline-string flate blocks
// with parent-identical delta stripping and field presence masks, eliminating
// the monolithic _data pool.
func encodeCurrencies(input RuntimeInput) (payloadOutput, error) {
	data := input.Currencies
	localeIndex := localeIndexMap(input.Locales)

	var fractions blobEncoder
	appendInlineStringKeyMap(&fractions, data.Fractions, func(f cldr.CurrencyFraction) {
		appendCurrencyFraction(&fractions, f)
	})

	supportedCodes := supportedCurrencyValues(data)
	codeIndex := keyIndexMap(supportedCodes)

	locales := sortedLocaleKeys(data.Currencies)
	namesIndex, namesData, err := appendChunkedLocaleBlobs(locales, localeIndex, func(e *blobEncoder, locale string) {
		cur := data.Currencies[locale]
		var parentPlusOne uint64
		if parentTag, ok := immediateParentIn(locale, data.Currencies); ok {
			parent := data.Currencies[parentTag]
			if currencyMapIsSuperset(cur, parent) {
				if pidx, ok := localeIndex[parentTag]; ok {
					parentPlusOne = pidx + 1
					cur = stripParentIdenticalCurrencies(cur, parent)
				}
			}
		}
		e.appendUvarint(parentPlusOne)
		encodeCurrencyNames(e, cur, codeIndex)
	})
	if err != nil {
		return payloadOutput{}, err
	}

	var supported blobEncoder
	supported.appendInlineStringSlice(supportedCodes)

	formats := make(map[string]cldr.Currencies)
	for locale, currencies := range data.Currencies {
		for code, names := range currencies {
			if names.Pattern == "" && names.Decimal == "" && names.Group == "" {
				continue
			}
			if formats[locale] == nil {
				formats[locale] = make(cldr.Currencies)
			}
			formats[locale][code] = names
		}
	}
	var overrides blobEncoder
	if err := overrides.appendLocaleDeltaRecords(sortedLocaleKeys(formats), localeIndex, func(locale string) {
		appendInlineStringKeyMap(&overrides, formats[locale], func(names cldr.CurrencyNames) {
			overrides.appendInlineString(names.Pattern)
			overrides.appendInlineString(names.Decimal)
			overrides.appendInlineString(names.Group)
		})
	}); err != nil {
		return payloadOutput{}, err
	}

	return renderPayloadFiles("currency",
		payloadBlob{name: "_currencyFractionBlob", bytes: fractions.bytes()},
		payloadBlob{name: "_currencyNamesIndexBlob", bytes: namesIndex},
		payloadBlob{name: "_currencyNamesBlob", bytes: namesData, chunked: true},
		payloadBlob{name: "_currencySupportedBlob", bytes: supported.bytes()},
		payloadBlob{name: "_currencyFormatBlob", bytes: overrides.bytes()},
	)
}

func currencyMapIsSuperset(child, parent cldr.Currencies) bool {
	for code := range parent {
		if _, ok := child[code]; !ok {
			return false
		}
	}
	return true
}

func stripParentIdenticalCurrencies(child, parent cldr.Currencies) cldr.Currencies {
	var out cldr.Currencies
	for code, cur := range child {
		if p, ok := parent[code]; ok && currencyNamesEqual(cur, p) {
			continue
		}
		if out == nil {
			out = make(cldr.Currencies)
		}
		out[code] = cur
	}
	return out
}

func currencyNamesEqual(a, b cldr.CurrencyNames) bool {
	if a.HasCanonical != b.HasCanonical || a.Canonical != b.Canonical || a.Symbol != b.Symbol || a.Narrow != b.Narrow {
		return false
	}
	for _, cat := range currencyPluralOrder {
		if a.Display[cat] != b.Display[cat] {
			return false
		}
	}
	return true
}

func appendCurrencyFraction(e *blobEncoder, f cldr.CurrencyFraction) {
	e.appendUvarint(uint64(f.Digits))
}

func supportedCurrencyValues(data extract.CurrencyData) []string {
	seen := map[string]bool{}
	for _, currencies := range data.Currencies {
		for code := range currencies {
			seen[code] = true
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

func encodeCurrencyNames(e *blobEncoder, currencies cldr.Currencies, codeIndex map[string]uint64) {
	appendIndexedKeyMap(e, currencies, codeIndex, func(names cldr.CurrencyNames) {
		appendCurrencyNames(e, names)
	})
}

func appendCurrencyNames(e *blobEncoder, names cldr.CurrencyNames) {
	var pluralMask uint8
	for i, cat := range currencyPluralOrder {
		if names.Display[cat] != "" {
			pluralMask |= 1 << i
		}
	}
	var mask uint8
	if pluralMask != 0 {
		mask |= 1 << 0
	}
	if names.HasCanonical {
		mask |= 1 << 1
	}
	if names.Symbol != "" {
		mask |= 1 << 2
	}
	if names.Narrow != "" {
		mask |= 1 << 3
	}
	e.buf = append(e.buf, mask)
	if pluralMask != 0 {
		e.buf = append(e.buf, pluralMask)
		for i, cat := range currencyPluralOrder {
			if pluralMask&(1<<i) != 0 {
				e.appendInlineString(names.Display[cat])
			}
		}
	}
	if names.HasCanonical {
		e.appendInlineString(names.Canonical)
	}
	if names.Symbol != "" {
		e.appendInlineString(names.Symbol)
	}
	if names.Narrow != "" {
		e.appendInlineString(names.Narrow)
	}
}
