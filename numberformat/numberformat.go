package numberformat

import (
	"sync"

	cldrcurrency "github.com/agentable/go-intl/internal/cldr/currency"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
	"github.com/agentable/go-intl/internal/cldr/plural"
	"github.com/agentable/go-intl/internal/ecma402"
	ecma402nf "github.com/agentable/go-intl/internal/ecma402/numberformat"
	"github.com/agentable/go-intl/internal/localematcher"
	"github.com/agentable/go-intl/internal/numbering"
	pluralop "github.com/agentable/go-intl/internal/plural"
	"github.com/agentable/go-intl/locale"
)

// NumberFormat formats locale-sensitive numbers, currencies, units, percentages,
// and ranges. It is safe for concurrent use.
type NumberFormat struct {
	formatState decimalFormatState
}

type pluralRuleFunc func(pluralop.OperandsRecord) pluralop.Category

var numberLocaleMatcher = sync.OnceValue(func() *localematcher.Matcher {
	return localematcher.NewMatcher(cldrnumber.SupportedLocales(), cldrlocale.Maximize)
})

// New constructs a NumberFormat for a single BCP 47 locale tag (or empty string
// for the default locale).
func New(tag string, opts Options) (*NumberFormat, error) {
	locales, err := ecma402.ParseSingleLocale(tag)
	if err != nil {
		return nil, err
	}
	return NewForLocales(locales, opts)
}

// NewForLocales constructs a NumberFormat from a prioritized list of locales.
func NewForLocales(locales locale.List, opts Options) (*NumberFormat, error) {
	validationLocale := ecma402.ValidationLocale(locales)
	validationLocaleName := validationLocale.String()
	cfg := configFromOptions(opts)
	if err := cfg.validateBeforeDigits(validationLocaleName); err != nil {
		return nil, err
	}
	if cfg.style == CurrencyStyle {
		cfg.currency = ecma402.CanonicalCurrencyCode(cfg.currency)
	}
	resolvedDigits, err := resolveDigitOptions(cfg, validationLocaleName)
	if err != nil {
		return nil, err
	}
	if err := cfg.validateAfterDigits(validationLocaleName); err != nil {
		return nil, err
	}
	resolvedLocale, dataLocale, cldrLoc, unitLoc, numberingSystem := resolveLocale(locales, validationLocale, cfg)
	digitOptions := resolvedDigits.DigitOptions
	hasFracResolved := resolvedDigits.RoundingType != ecma402nf.RoundingTypeSignificantDigits
	minSig, maxSig := 0, 0
	if resolvedDigits.RoundingType != ecma402nf.RoundingTypeFractionDigits {
		minSig = digitOptions.MinimumSignificantDigits
		maxSig = digitOptions.MaximumSignificantDigits
	}
	resolved := ResolvedOptions{
		Locale:                   resolvedLocale,
		NumberingSystem:          numberingSystem,
		Style:                    cfg.style,
		MinimumIntegerDigits:     digitOptions.MinimumIntegerDigits,
		MinimumSignificantDigits: minSig,
		MaximumSignificantDigits: maxSig,
		UseGrouping:              cfg.useGrouping,
		Notation:                 cfg.notation,
		SignDisplay:              cfg.signDisplay,
		RoundingIncrement:        digitOptions.RoundingIncrement,
		RoundingMode:             RoundingMode(digitOptions.RoundingMode),
		RoundingPriority:         RoundingPriority(digitOptions.RoundingPriority),
		TrailingZeroDisplay:      TrailingZeroDisplay(digitOptions.TrailingZeroDisplay),
	}
	if cfg.style == CurrencyStyle {
		resolved.Currency = cfg.currency
		resolved.CurrencyDisplay = cfg.currencyDisplay
		resolved.CurrencySign = cfg.currencySign
	}
	if cfg.style == UnitStyle {
		resolved.Unit = cfg.unit
		resolved.UnitDisplay = cfg.unitDisplay
	}
	if cfg.notation == CompactNotation {
		resolved.CompactDisplay = cfg.compactDisplay
	}
	symbols := cldrLoc.NumberSymbols(numberingSystem)
	if resolved.Style == CurrencyStyle {
		if symbols.CurrencyDecimal != "" {
			symbols.Decimal = symbols.CurrencyDecimal
		}
		if symbols.CurrencyGroup != "" {
			symbols.Group = symbols.CurrencyGroup
		}
		if resolved.Notation == StandardNotation && resolved.CurrencyDisplay != CurrencyDisplayName {
			override := cldrcurrency.FormatFor(unitLoc, cfg.currency)
			if override.Decimal != "" {
				symbols.Decimal = override.Decimal
			}
			if override.Group != "" {
				symbols.Group = override.Group
			}
		}
	}
	grouping := resolveGrouping(cldrLoc, resolved)
	cardinalRule, err := plural.Rule(dataLocale, "cardinal")
	if err != nil {
		return nil, err
	}
	unitPatterns, err := resolveUnitPatterns(unitLoc, resolved, cardinalRule, resolvedLocale.String())
	if err != nil {
		return nil, err
	}
	compact, err := compactPatterns(cldrLoc, unitLoc, resolved)
	if err != nil {
		return nil, err
	}
	currency := currencyPatterns(cldrLoc, unitLoc, resolved, symbols)
	fastInt := resolved.Notation == StandardNotation &&
		digitOptions.RoundingIncrement == 1 &&
		digitOptions.MinimumSignificantDigits == 0 &&
		digitOptions.MaximumSignificantDigits == 0 &&
		(currency == nil || !currency.hasSpacing())
	return &NumberFormat{
		formatState: decimalFormatState{
			dataLocale:      dataLocale,
			resolved:        resolved,
			symbols:         symbols,
			digits:          numbering.NewDigitMapper(numberingSystem),
			grouping:        grouping,
			digitOptions:    resolvedDigits,
			cardinalRule:    cardinalRule,
			currencyLoc:     unitLoc,
			currency:        currency,
			unit:            unitPatterns,
			compact:         compact,
			percent:         percentPatterns(cldrLoc, resolved, symbols),
			hasFracResolved: hasFracResolved,
			fastInt:         fastInt,
		},
	}, nil
}

func resolveLocale(locales locale.List, fallback locale.Locale, cfg config) (locale.Locale, string, cldrnumber.Locale, cldrlocale.Locale, string) {
	var optBuf [1]ecma402.UnicodeExtensionOption
	resolution := ecma402.ResolveConstructorLocale(ecma402.ConstructorLocaleOptions{
		Locales:               locales,
		Fallback:              fallback,
		LocaleMatcher:         cfg.localeMatcher,
		Matcher:               numberLocaleMatcher(),
		RelevantExtensionKeys: ecma402.NumberingSystemExtensionKeys(),
		OptionValues:          ecma402.NumberingSystemExtensionOptions(&optBuf, cfg.numberingSystem),
		LocaleData:            cldrnumber.NumberLocaleData{},
	})
	cldrLoc := ecma402.ResolveDataLocale(resolution, cldrnumber.ResolveLocale)
	unitLoc := ecma402.ResolveDataLocale(resolution, cldrlocale.ResolveLocale)
	numberingSystem := resolution.Extension(ecma402.UnicodeExtensionKeyNumberingSystem)
	if numberingSystem == "" {
		numberingSystem = cldrLoc.DefaultNumberingSystem()
	}
	return resolution.Locale, ecma402.ResolveDataLocaleTag(resolution), cldrLoc, unitLoc, numberingSystem
}

func resolveDigitOptions(cfg config, validationLocaleName string) (ecma402nf.ResolvedDigitOptions, error) {
	mnfdDefault, mxfdDefault := digitDefaults(cfg)
	digits, invalid, failed := ecma402nf.SetNumberFormatDigitOptions(cfg.digits, mnfdDefault, mxfdDefault, string(cfg.notation))
	if failed {
		return digits, ecma402nf.InvalidDigitOptionError(numberFormatOwner, invalid, validationLocaleName)
	}
	return digits, nil
}

func digitDefaults(cfg config) (minimumFractionDigits, maximumFractionDigits int) {
	if cfg.style == CurrencyStyle && cfg.notation == StandardNotation {
		currency := cldrcurrency.Digits(cfg.currency)
		return currency.DefaultDigits, currency.DefaultDigits
	}
	if cfg.style == PercentStyle {
		return 0, 0
	}
	return 0, 3
}
