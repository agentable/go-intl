package currency

import (
	"sync"

	"github.com/agentable/go-intl/internal/cldr/codec"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
)

// Locale is the shared CLDR locale handle used by the currency index.
type Locale = cldrlocale.Locale

// Data holds the fraction-digit metadata for one currency code.
type Data struct{ DefaultDigits int }

// Format holds the explicit pattern and separators of a currency-specific row.
// Empty fields use the locale-wide standard pattern and symbols.
type Format struct{ Pattern, Decimal, Group string }

const (
	pluralZero  = 0
	pluralOne   = 1
	pluralTwo   = 2
	pluralFew   = 3
	pluralMany  = 4
	pluralOther = 5
)

// currencyNames holds the per-locale display forms in a fixed [6]string array
// (eliminating 307 map allocations per locale) plus canonical, symbol, narrow.
type currencyNames struct {
	display                   [6]string
	canonical, symbol, narrow string
}

var (
	fractionOnce sync.Once
	fractions    map[string]Data

	namesByLocale = codec.NewLazyLocaleTable[Locale, map[string]currencyNames](
		_currencyNamesIndexBlob,
		_currencyNamesBlob.Get,
		_data.Get,
		decodeLocaleCurrencies,
	)

	formatsOnce sync.Once
	formats     map[Locale]map[string]Format

	supported = codec.NewLazyInlineStrings(_currencySupportedBlob)
)

func loadFractions() {
	r := codec.NewReader(_currencyFractionBlob)
	fractions = codec.InlineStringKeyMap[Data](&r, decodeCurrencyFractionData)
}

func decodeCurrencyFractionData(r *codec.Reader) Data {
	return Data{DefaultDigits: int(r.Uvarint())}
}

func decodeLocaleCurrencies(r *codec.Reader, pool string) map[string]currencyNames {
	return codec.StringRefKeyMap[currencyNames](r, pool, func(r *codec.Reader) currencyNames {
		return decodeCurrencyNames(r, pool)
	})
}

func decodeCurrencyNames(r *codec.Reader, pool string) currencyNames {
	mask := r.Byte()
	var out currencyNames
	if mask&(1<<0) != 0 {
		pluralMask := r.Byte()
		for i := range 6 {
			if pluralMask&(1<<i) != 0 {
				out.display[i] = r.StringRef(pool)
			}
		}
	}
	if mask&(1<<1) != 0 {
		out.canonical = r.StringRef(pool)
	}
	if mask&(1<<2) != 0 {
		out.symbol = r.StringRef(pool)
	}
	if mask&(1<<3) != 0 {
		out.narrow = r.StringRef(pool)
	}
	return out
}

func loadFormats() {
	r := codec.NewReader(_currencyFormatBlob)
	formats = codec.Uint16DeltaMap[Locale, map[string]Format](&r, func(r *codec.Reader) map[string]Format {
		return codec.InlineStringKeyMap[Format](r, func(r *codec.Reader) Format {
			return Format{
				Pattern: r.InlineString(),
				Decimal: r.InlineString(),
				Group:   r.InlineString(),
			}
		})
	})
}
