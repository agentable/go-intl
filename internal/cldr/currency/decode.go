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
	hasCanonical              bool
}

type localeCurrencyRecord struct {
	hasParent bool
	parent    Locale
	codes     map[string]currencyNames
}

var (
	fractionOnce sync.Once
	fractions    map[string]Data

	codesOnce sync.Once
	codes     []string

	namesOnce     sync.Once
	namesByLocale *codec.LazyLocaleTable[Locale, localeCurrencyRecord]

	formatsOnce sync.Once
	formats     map[Locale]map[string]Format
)

// Keep references to the embedded currency tables out of package init so
// programs that only list units can omit the tables entirely.
func sharedCodes() []string {
	codesOnce.Do(func() {
		r := codec.NewReader(_currencySupportedBlob.Get())
		codes = r.InlineStringSlice()
	})
	return codes
}

func loadNames() {
	namesByLocale = codec.NewLazyChunkedLocaleTable[Locale, localeCurrencyRecord](
		_currencyNamesIndexBlob,
		_currencyNamesBlob.Chunk,
		decodeLocaleCurrencies,
	)
}

func loadFractions() {
	r := codec.NewReader(_currencyFractionBlob.Get())
	fractions = codec.InlineStringKeyMap[Data](&r, decodeCurrencyFractionData)
}

func decodeCurrencyFractionData(r *codec.Reader) Data {
	return Data{DefaultDigits: int(r.Uvarint())}
}

func decodeLocaleCurrencies(r *codec.Reader) localeCurrencyRecord {
	parentPlusOne := r.Uvarint()
	rec := localeCurrencyRecord{
		codes: codec.IndexedKeyMap[currencyNames](r, sharedCodes(), decodeCurrencyNames),
	}
	if parentPlusOne > 0 {
		rec.hasParent = true
		rec.parent = Locale((parentPlusOne - 1) & 0xFFFF)
	}
	return rec
}

func decodeCurrencyNames(r *codec.Reader) currencyNames {
	mask := r.Byte()
	var out currencyNames
	if mask&(1<<0) != 0 {
		pluralMask := r.Byte()
		for i := range 6 {
			if pluralMask&(1<<i) != 0 {
				out.display[i] = r.InlineString()
			}
		}
	}
	if mask&(1<<1) != 0 {
		out.canonical = r.InlineString()
		out.hasCanonical = true
	}
	if mask&(1<<2) != 0 {
		out.symbol = r.InlineString()
	}
	if mask&(1<<3) != 0 {
		out.narrow = r.InlineString()
	}
	return out
}

func loadFormats() {
	r := codec.NewReader(_currencyFormatBlob.Get())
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
