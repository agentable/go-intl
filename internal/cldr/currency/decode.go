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

// currencyNames holds the per-locale display map keyed by plural category plus
// the canonical, symbol, and narrow scalars.
type currencyNames struct {
	display                   map[string]string
	canonical, symbol, narrow string
}

type namesRecord struct {
	once  sync.Once
	blob  string
	codes map[string]currencyNames
}

var (
	// The fraction table and the per-locale names map decode independently: a
	// CurrencyDigits call must not force the much larger names decode, and a
	// name/symbol lookup must not force the fraction decode.
	fractionOnce sync.Once
	fractions    map[string]Data

	namesOnce sync.Once
	byLocale  map[Locale]*namesRecord

	formatsOnce sync.Once
	formats     map[Locale]map[string]Format
)

func loadFractions() {
	r := codec.NewReader(_currencyFractionBlob)
	fractions = codec.StringRefKeyMap[Data](&r, _data, decodeCurrencyFractionData)
}

func decodeCurrencyFractionData(r *codec.Reader) Data {
	return Data{
		DefaultDigits: int(r.Uvarint()),
	}
}

func loadNamesIndex() {
	r := codec.NewReader(_currencyNamesIndexBlob)
	byLocale = codec.Uint16DeltaMap[Locale, *namesRecord](&r, func(r *codec.Reader) *namesRecord {
		return &namesRecord{blob: r.StringRef(_currencyNamesBlob)}
	})
}

func (record *namesRecord) decode() {
	r := codec.NewReader(record.blob)
	record.codes = codec.StringRefKeyMap[currencyNames](&r, _data, decodeCurrencyNames)
}

func decodeCurrencyNames(r *codec.Reader) currencyNames {
	return currencyNames{
		display:   r.StringRefMap(_data),
		canonical: r.StringRef(_data),
		symbol:    r.StringRef(_data),
		narrow:    r.StringRef(_data),
	}
}

var supported = codec.NewLazyStrings(_currencySupportedBlob, _data)

func loadFormats() {
	r := codec.NewReader(_currencyFormatBlob)
	formats = codec.Uint16DeltaMap[Locale, map[string]Format](&r, func(r *codec.Reader) map[string]Format {
		return codec.StringRefKeyMap[Format](r, _data, func(r *codec.Reader) Format {
			return Format{Pattern: r.StringRef(_data), Decimal: r.StringRef(_data), Group: r.StringRef(_data)}
		})
	})
}
