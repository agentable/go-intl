// Hand-written decode layer for the number domain. Number records decode once
// per locale from chunked inline-string blocks.

package number

import (
	"sync"

	"github.com/agentable/go-intl/internal/cldr/codec"
)

// Locale is the number-domain locale handle.
type Locale uint16

// NumberSymbols holds the locale's numbering-system symbols in wire order.
type NumberSymbols struct {
	Decimal, Group, Percent, Plus, Minus, NaN, Infinity, ApproxSign, RangeSign, PerMille, Exponential, SuperscriptingExponent, TimeSeparator string
	CurrencyDecimal, CurrencyGroup                                                                                                           string
}

// CurrencySpacing carries insertion text for currency spacing rules.
type CurrencySpacing struct {
	BeforeCurrency, AfterCurrency string
}

type numberData struct {
	defaultNumberingSystem       string
	minimumGroupingDigits        int
	symbols                      numberSymbolsByNumberingSystem
	decimal, percent, scientific numberPatternsByNumberingSystem
	currency                     currencyPatternsByNumberingSystem
	currencySpacing              map[string]CurrencySpacing
	currencyName                 currencyNamePatternsByNumberingSystem
	loadCompact                  func() compactPatterns
}

type compactPatterns struct {
	decimal, currency compactPatternsByNumberingSystem
}

type numberSymbolsByNumberingSystem map[string]NumberSymbols
type numberPatternsByNumberingSystem map[string]string

type currencyPatternsByNumberingSystem map[string]currencySignPatterns
type currencySignPatterns map[string]string

type currencyNamePatternsByNumberingSystem map[string]currencyNamePluralPatterns
type currencyNamePluralPatterns map[string]string

type compactPatternsByNumberingSystem map[string]compactDisplayPatterns
type compactDisplayPatterns map[string]compactExponentPatterns
type compactExponentPatterns map[int]compactPluralPatterns
type compactPluralPatterns map[string]string

var (
	byLocale = codec.NewLazyChunkedLocaleTable[Locale, numberData](
		_numberIndexBlob,
		_numberBlob.Chunk,
		decodeNumberLocale,
	)

	numberingSystemOnce       sync.Once
	supportedNumberingSystems []string

	supported = codec.NewLazyInlineStrings(_numberSupportedBlob)
)

func decodeNumberLocale(r *codec.Reader) numberData {
	data := numberData{
		defaultNumberingSystem: r.InlineString(),
		minimumGroupingDigits:  int(r.Uvarint()),
		symbols:                decodeNumberSymbols(r),
		decimal:                numberPatternsByNumberingSystem(r.InlineStringMap()),
		percent:                numberPatternsByNumberingSystem(r.InlineStringMap()),
		scientific:             numberPatternsByNumberingSystem(r.InlineStringMap()),
		currency:               decodeCurrencyPatterns(r),
		currencySpacing:        codec.InlineStringKeyMap[CurrencySpacing](r, decodeCurrencySpacing),
		currencyName:           decodeCurrencyNamePatterns(r),
	}
	// The two compact tables occupy the tail of this locale's record.
	// Keep an independent cursor so standard formats never build their maps.
	tail := *r
	data.loadCompact = sync.OnceValue(func() compactPatterns {
		return compactPatterns{
			decimal:  decodeCompactPatterns(&tail),
			currency: decodeCompactPatterns(&tail),
		}
	})
	return data
}

func decodeNumberSymbols(r *codec.Reader) numberSymbolsByNumberingSystem {
	return codec.InlineStringKeyMap[NumberSymbols](r, func(r *codec.Reader) NumberSymbols {
		return NumberSymbols{
			Decimal:                r.InlineString(),
			Group:                  r.InlineString(),
			Percent:                r.InlineString(),
			Plus:                   r.InlineString(),
			Minus:                  r.InlineString(),
			NaN:                    r.InlineString(),
			Infinity:               r.InlineString(),
			ApproxSign:             r.InlineString(),
			RangeSign:              r.InlineString(),
			PerMille:               r.InlineString(),
			Exponential:            r.InlineString(),
			SuperscriptingExponent: r.InlineString(),
			TimeSeparator:          r.InlineString(),
			CurrencyDecimal:        r.InlineString(),
			CurrencyGroup:          r.InlineString(),
		}
	})
}

func decodeCurrencyPatterns(r *codec.Reader) currencyPatternsByNumberingSystem {
	return codec.InlineStringKeyMap[currencySignPatterns](r, func(r *codec.Reader) currencySignPatterns {
		return currencySignPatterns(r.InlineStringMap())
	})
}

func decodeCurrencySpacing(r *codec.Reader) CurrencySpacing {
	return CurrencySpacing{BeforeCurrency: r.InlineString(), AfterCurrency: r.InlineString()}
}

func decodeCurrencyNamePatterns(r *codec.Reader) currencyNamePatternsByNumberingSystem {
	return codec.InlineStringKeyMap[currencyNamePluralPatterns](r, func(r *codec.Reader) currencyNamePluralPatterns {
		return currencyNamePluralPatterns(r.InlineStringMap())
	})
}

func decodeCompactPatterns(r *codec.Reader) compactPatternsByNumberingSystem {
	return codec.InlineStringKeyMap[compactDisplayPatterns](r, func(r *codec.Reader) compactDisplayPatterns {
		displayCount := r.Uvarint()
		displays := make(compactDisplayPatterns, displayCount)
		for range displayCount {
			display := r.InlineString()
			displays[display] = decodeCompactExponents(r)
		}
		return displays
	})
}

func decodeCompactExponents(r *codec.Reader) compactExponentPatterns {
	exponentCount := r.Uvarint()
	exponents := make(compactExponentPatterns, exponentCount)
	for range exponentCount {
		exponent := int(r.Uvarint())
		exponents[exponent] = compactPluralPatterns(r.InlineStringMap())
	}
	return exponents
}

func loadNumberingSystemExtras() {
	supportedNumberingSystems = mergeSupportedNumberingSystems(decodeNumberingSystemExtras())
}

func decodeNumberingSystemExtras() []string {
	r := codec.NewReader(_numberingSystemBlob.Get())
	return r.InlineStringSlice()
}
