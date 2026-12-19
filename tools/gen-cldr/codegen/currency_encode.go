package codegen

import (
	"maps"
	"slices"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
	"github.com/agentable/go-intl/tools/gen-cldr/extract"
)

var currencyPluralOrder = [...]string{"zero", "one", "two", "few", "many", "other"}

// encodeCurrencies indexes localized names by offset and length with per-locale
// deduplication and field presence masks. Fractions, supported codes, and sparse
// format overrides store strings inline so narrow queries never inflate _data.
func encodeCurrencies(input RuntimeInput, table *StringTable) (payloadOutput, error) {
	data := input.Currencies
	localeIndex := localeIndexMap(input.Locales)

	var fractions blobEncoder
	appendInlineStringKeyMap(&fractions, data.Fractions, func(f cldr.CurrencyFraction) {
		appendCurrencyFraction(&fractions, f)
	})

	locales := sortedLocaleKeys(data.Currencies)
	namesIndex, namesData, err := appendDeduplicatedLocaleBlobs(locales, localeIndex, func(e *blobEncoder, locale string) {
		encodeCurrencyNames(e, data.Currencies[locale], table)
	})
	if err != nil {
		return payloadOutput{}, err
	}

	var supported blobEncoder
	supported.appendInlineStringSlice(supportedCurrencyValues(data))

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

	return renderPayloadFiles("currency", table, true,
		payloadBlob{name: "_currencyFractionBlob", bytes: fractions.bytes()},
		payloadBlob{name: "_currencyNamesIndexBlob", bytes: namesIndex},
		payloadBlob{name: "_currencyNamesBlob", bytes: namesData, flate: true},
		payloadBlob{name: "_currencySupportedBlob", bytes: supported.bytes()},
		payloadBlob{name: "_currencyFormatBlob", bytes: overrides.bytes()},
	)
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

func encodeCurrencyNames(e *blobEncoder, currencies cldr.Currencies, table *StringTable) {
	appendStringRefKeyMap(e, currencies, table, func(names cldr.CurrencyNames) {
		appendCurrencyNames(e, names, table)
	})
}

func appendCurrencyNames(e *blobEncoder, names cldr.CurrencyNames, table *StringTable) {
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
	if names.Canonical != "" {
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
				e.appendStringRef(table.Add(names.Display[cat]))
			}
		}
	}
	if names.Canonical != "" {
		e.appendStringRef(table.Add(names.Canonical))
	}
	if names.Symbol != "" {
		e.appendStringRef(table.Add(names.Symbol))
	}
	if names.Narrow != "" {
		e.appendStringRef(table.Add(names.Narrow))
	}
}
