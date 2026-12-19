// Hand-written decode layer for the number domain. Number records decode once
// per locale via codec.LazyLocaleTable; narrow indexes use inline strings.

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
	compact                      compactPatternsByNumberingSystem
	currencyCompact              compactPatternsByNumberingSystem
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
	byLocale = codec.NewLazyLocaleTable[Locale, numberData](
		_numberIndexBlob,
		_numberBlob.Get,
		_data.Get,
		decodeNumberLocale,
	)

	numberingSystemOnce       sync.Once
	supportedNumberingSystems []string

	supported = codec.NewLazyInlineStrings(_numberSupportedBlob)
)

func decodeNumberLocale(r *codec.Reader, pool string) numberData {
	return numberData{
		defaultNumberingSystem: r.StringRef(pool),
		minimumGroupingDigits:  int(r.Uvarint()),
		symbols:                decodeNumberSymbols(r, pool),
		decimal:                numberPatternsByNumberingSystem(r.StringRefMap(pool)),
		percent:                numberPatternsByNumberingSystem(r.StringRefMap(pool)),
		scientific:             numberPatternsByNumberingSystem(r.StringRefMap(pool)),
		currency:               decodeCurrencyPatterns(r, pool),
		currencySpacing:        codec.StringRefKeyMap[CurrencySpacing](r, pool, func(r *codec.Reader) CurrencySpacing { return decodeCurrencySpacing(r, pool) }),
		currencyName:           decodeCurrencyNamePatterns(r, pool),
		compact:                decodeCompactPatterns(r, pool),
		currencyCompact:        decodeCompactPatterns(r, pool),
	}
}

func decodeNumberSymbols(r *codec.Reader, pool string) numberSymbolsByNumberingSystem {
	return codec.StringRefKeyMap[NumberSymbols](r, pool, func(r *codec.Reader) NumberSymbols {
		return NumberSymbols{
			Decimal:                r.StringRef(pool),
			Group:                  r.StringRef(pool),
			Percent:                r.StringRef(pool),
			Plus:                   r.StringRef(pool),
			Minus:                  r.StringRef(pool),
			NaN:                    r.StringRef(pool),
			Infinity:               r.StringRef(pool),
			ApproxSign:             r.StringRef(pool),
			RangeSign:              r.StringRef(pool),
			PerMille:               r.StringRef(pool),
			Exponential:            r.StringRef(pool),
			SuperscriptingExponent: r.StringRef(pool),
			TimeSeparator:          r.StringRef(pool),
			CurrencyDecimal:        r.StringRef(pool),
			CurrencyGroup:          r.StringRef(pool),
		}
	})
}

func decodeCurrencyPatterns(r *codec.Reader, pool string) currencyPatternsByNumberingSystem {
	return codec.StringRefKeyMap[currencySignPatterns](r, pool, func(r *codec.Reader) currencySignPatterns {
		return currencySignPatterns(r.StringRefMap(pool))
	})
}

func decodeCurrencySpacing(r *codec.Reader, pool string) CurrencySpacing {
	return CurrencySpacing{BeforeCurrency: r.StringRef(pool), AfterCurrency: r.StringRef(pool)}
}

func decodeCurrencyNamePatterns(r *codec.Reader, pool string) currencyNamePatternsByNumberingSystem {
	return codec.StringRefKeyMap[currencyNamePluralPatterns](r, pool, func(r *codec.Reader) currencyNamePluralPatterns {
		return currencyNamePluralPatterns(r.StringRefMap(pool))
	})
}

func decodeCompactPatterns(r *codec.Reader, pool string) compactPatternsByNumberingSystem {
	return codec.StringRefKeyMap[compactDisplayPatterns](r, pool, func(r *codec.Reader) compactDisplayPatterns {
		displayCount := r.Uvarint()
		displays := make(compactDisplayPatterns, displayCount)
		for range displayCount {
			display := r.StringRef(pool)
			displays[display] = decodeCompactExponents(r, pool)
		}
		return displays
	})
}

func decodeCompactExponents(r *codec.Reader, pool string) compactExponentPatterns {
	exponentCount := r.Uvarint()
	exponents := make(compactExponentPatterns, exponentCount)
	for range exponentCount {
		exponent := int(r.Uvarint())
		exponents[exponent] = compactPluralPatterns(r.StringRefMap(pool))
	}
	return exponents
}

func loadNumberingSystemExtras() {
	supportedNumberingSystems = mergeSupportedNumberingSystems(decodeNumberingSystemExtras())
}

func decodeNumberingSystemExtras() []string {
	r := codec.NewReader(_numberingSystemBlob)
	return r.InlineStringSlice()
}
