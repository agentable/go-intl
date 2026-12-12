package codegen

import (
	"maps"
	"slices"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
	"github.com/agentable/go-intl/tools/gen-cldr/extract"
)

// encodeCurrencies indexes localized names by offset and length. Fractions,
// supported codes and sparse format overrides each have an independent blob.
func encodeCurrencies(input RuntimeInput, table *StringTable) ([]byte, error) {
	data := input.Currencies
	localeIndex := localeIndexMap(input.Locales)

	var fractions blobEncoder
	appendStringRefKeyMap(&fractions, data.Fractions, table, func(f cldr.CurrencyFraction) {
		appendCurrencyFraction(&fractions, f)
	})

	var names, namesIndex blobEncoder
	locales := sortedLocaleKeys(data.Currencies)
	if err := namesIndex.appendLocaleDeltaRecords(locales, localeIndex, func(locale string) {
		start := len(names.bytes())
		encodeCurrencyNames(&names, data.Currencies[locale], table)
		namesIndex.appendStringRef(StringRef{start: uint32(start), length: uint32(len(names.bytes()) - start)})
	}); err != nil {
		return nil, err
	}

	var supported blobEncoder
	supportedCodes := supportedCurrencyValues(data)
	supported.appendStringRefSlice(supportedCodes, table)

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
		appendStringRefKeyMap(&overrides, formats[locale], table, func(names cldr.CurrencyNames) {
			overrides.appendStringRef(table.Add(names.Pattern))
			overrides.appendStringRef(table.Add(names.Decimal))
			overrides.appendStringRef(table.Add(names.Group))
		})
	}); err != nil {
		return nil, err
	}

	return renderPayloadFile("currency", table,
		payloadBlob{"_currencyFractionBlob", fractions.bytes()},
		payloadBlob{"_currencyNamesIndexBlob", namesIndex.bytes()},
		payloadBlob{"_currencyNamesBlob", names.bytes()},
		payloadBlob{"_currencySupportedBlob", supported.bytes()},
		payloadBlob{"_currencyFormatBlob", overrides.bytes()},
	)
}

// appendCurrencyFraction owns the default fraction-digit wire encoding for one
// currency fraction row.
func appendCurrencyFraction(e *blobEncoder, f cldr.CurrencyFraction) {
	e.appendUvarint(uint64(f.Digits))
}

// supportedCurrencyValues lists codes with a name in the selected CLDR profile.
// Fraction exceptions affect precision, not supported-values membership.
func supportedCurrencyValues(data extract.CurrencyData) []string {
	seen := map[string]bool{}
	for _, currencies := range data.Currencies {
		for code := range currencies {
			seen[code] = true
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

// encodeCurrencyNames serializes one locale's code -> currencyNames map: a
// sorted code map whose values are a display string-map plus the canonical,
// symbol, and narrow scalars. The decoder reads the names back in this exact
// order.
func encodeCurrencyNames(e *blobEncoder, currencies cldr.Currencies, table *StringTable) {
	appendStringRefKeyMap(e, currencies, table, func(names cldr.CurrencyNames) {
		appendCurrencyNames(e, names, table)
	})
}

// appendCurrencyNames owns the display/canonical/symbol/narrow wire order for
// one localized currency-name row.
func appendCurrencyNames(e *blobEncoder, names cldr.CurrencyNames, table *StringTable) {
	e.appendStringRefMap(names.Display, table)
	e.appendStringRef(table.Add(names.Canonical))
	e.appendStringRef(table.Add(names.Symbol))
	e.appendStringRef(table.Add(names.Narrow))
}
