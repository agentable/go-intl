package numberformat

import (
	"github.com/agentable/go-intl/internal/ecma402"
	ecma402nf "github.com/agentable/go-intl/internal/ecma402/numberformat"
)

const numberFormatOwner = "numberformat"

type Options struct {
	Style                    *string
	Currency                 *string
	CurrencyDisplay          *string
	CurrencySign             *string
	Unit                     *string
	UnitDisplay              *string
	MinimumIntegerDigits     *int
	MinimumFractionDigits    *int
	MaximumFractionDigits    *int
	MinimumSignificantDigits *int
	MaximumSignificantDigits *int
	RoundingIncrement        *int
	RoundingPriority         *string
	RoundingMode             *string
	TrailingZeroDisplay      *string
	Notation                 *string
	CompactDisplay           *string
	UseGrouping              *string
	SignDisplay              *string
	LocaleMatcher            *string
	NumberingSystem          *string
}

// IsWellFormedCurrencyCode reports whether currency is three ASCII letters.
// It accepts lowercase and unknown codes. Use it to validate a supplied code
// before observing subsequent options in a JavaScript embedding.
func IsWellFormedCurrencyCode(currency string) bool {
	return ecma402.IsWellFormedCurrencyCode(currency)
}

// IsWellFormedUnitIdentifier reports whether unit is a sanctioned simple
// unit or a compound of two sanctioned units separated by "-per-".
func IsWellFormedUnitIdentifier(unit string) bool {
	return ecma402.IsWellFormedUnitIdentifier(unit)
}

type config struct {
	style              string
	currency           string
	hasCurrency        bool
	currencyDisplay    string
	currencySign       string
	unit               string
	hasUnit            bool
	unitDisplay        string
	digits             ecma402nf.DigitOptionConfig
	notation           string
	compactDisplay     string
	useGrouping        string
	signDisplay        string
	localeMatcher      string
	hasLocaleMatcher   bool
	numberingSystem    string
	hasNumberingSystem bool
}

func defaultConfig() config {
	return config{
		style:           string(DecimalStyle),
		currencyDisplay: string(CurrencyDisplaySymbol),
		currencySign:    string(StandardCurrencySign),
		unitDisplay:     string(ShortUnitDisplay),
		digits:          ecma402nf.DefaultDigitOptionConfig(),
		notation:        string(StandardNotation),
		compactDisplay:  string(ShortCompactDisplay),
		useGrouping:     string(UseGroupingAuto),
		signDisplay:     string(AutoSignDisplay),
		localeMatcher:   string(BestFitLocaleMatcher),
	}
}

func applyOptions(cfg *config, opts Options) {
	ecma402.ApplyOption(&cfg.style, opts.Style)
	ecma402.ApplyOptionInput(&cfg.currency, &cfg.hasCurrency, opts.Currency)
	ecma402.ApplyOption(&cfg.currencyDisplay, opts.CurrencyDisplay)
	ecma402.ApplyOption(&cfg.currencySign, opts.CurrencySign)
	ecma402.ApplyOptionInput(&cfg.unit, &cfg.hasUnit, opts.Unit)
	ecma402.ApplyOption(&cfg.unitDisplay, opts.UnitDisplay)
	cfg.digits.ApplyOverrides(ecma402nf.DigitOptionOverrides{
		MinimumIntegerDigits:     opts.MinimumIntegerDigits,
		MinimumFractionDigits:    opts.MinimumFractionDigits,
		MaximumFractionDigits:    opts.MaximumFractionDigits,
		MinimumSignificantDigits: opts.MinimumSignificantDigits,
		MaximumSignificantDigits: opts.MaximumSignificantDigits,
		RoundingIncrement:        opts.RoundingIncrement,
		RoundingPriority:         opts.RoundingPriority,
		RoundingMode:             opts.RoundingMode,
		TrailingZeroDisplay:      opts.TrailingZeroDisplay,
	})
	ecma402.ApplyOption(&cfg.notation, opts.Notation)
	ecma402.ApplyOption(&cfg.compactDisplay, opts.CompactDisplay)
	ecma402.ApplyOption(&cfg.useGrouping, opts.UseGrouping)
	ecma402.ApplyOption(&cfg.signDisplay, opts.SignDisplay)
	ecma402.ApplyOptionInput(&cfg.localeMatcher, &cfg.hasLocaleMatcher, opts.LocaleMatcher)
	ecma402.ApplyOptionInput(&cfg.numberingSystem, &cfg.hasNumberingSystem, opts.NumberingSystem)
}

var (
	numberLocaleMatcherValues = [...]string{
		string(LookupLocaleMatcher),
		string(BestFitLocaleMatcher),
	}
	numberStyleValues = [...]string{
		string(DecimalStyle),
		string(PercentStyle),
		string(CurrencyStyle),
		string(UnitStyle),
	}
	numberCurrencyDisplayValues = [...]string{
		string(CurrencyDisplayCode),
		string(CurrencyDisplaySymbol),
		string(CurrencyDisplayNarrowSymbol),
		string(CurrencyDisplayName),
	}
	numberCurrencySignValues = [...]string{
		string(StandardCurrencySign),
		string(AccountingCurrencySign),
	}
	numberUnitDisplayValues = [...]string{
		string(ShortUnitDisplay),
		string(NarrowUnitDisplay),
		string(LongUnitDisplay),
	}
	numberNotationValues = [...]string{
		string(StandardNotation),
		string(ScientificNotation),
		string(EngineeringNotation),
		string(CompactNotation),
	}
	numberCompactDisplayValues = [...]string{
		string(ShortCompactDisplay),
		string(LongCompactDisplay),
	}
	numberUseGroupingValues = [...]string{
		string(UseGroupingMin2),
		string(UseGroupingAuto),
		string(UseGroupingAlways),
		string(UseGroupingFalse),
	}
	numberSignDisplayValues = [...]string{
		string(AutoSignDisplay),
		string(AlwaysSignDisplay),
		string(ExceptZeroSignDisplay),
		string(NegativeSignDisplay),
		string(NeverSignDisplay),
	}
)

func (c config) validateBeforeDigits(locName string) error {
	if err := ecma402.ValidateStringOption(numberFormatOwner, locName, "localeMatcher", c.localeMatcher, c.hasLocaleMatcher, numberLocaleMatcherValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateUnicodeTypeOptionInput(numberFormatOwner, "numberingSystem", c.numberingSystem, locName, c.hasNumberingSystem); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(numberFormatOwner, locName, "style", c.style, true, numberStyleValues[:]); err != nil {
		return err
	}
	if c.hasCurrency && !IsWellFormedCurrencyCode(c.currency) {
		return ecma402.InvalidCurrencyCodeOptionError(numberFormatOwner, "currency", c.currency, locName)
	}
	if c.style == string(CurrencyStyle) && !c.hasCurrency {
		return missingStyleOptionError("currency", `a currency code when style is "currency"`, locName)
	}
	if err := ecma402.ValidateStringOption(numberFormatOwner, locName, "currencyDisplay", c.currencyDisplay, true, numberCurrencyDisplayValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(numberFormatOwner, locName, "currencySign", c.currencySign, true, numberCurrencySignValues[:]); err != nil {
		return err
	}
	if c.hasUnit && !IsWellFormedUnitIdentifier(c.unit) {
		return ecma402.InvalidUnitIdentifierOptionError(numberFormatOwner, "unit", c.unit, locName)
	}
	if c.style == string(UnitStyle) && !c.hasUnit {
		return missingStyleOptionError("unit", `a sanctioned unit identifier when style is "unit"`, locName)
	}
	if err := ecma402.ValidateStringOption(numberFormatOwner, locName, "unitDisplay", c.unitDisplay, true, numberUnitDisplayValues[:]); err != nil {
		return err
	}
	return ecma402.ValidateStringOption(numberFormatOwner, locName, "notation", c.notation, true, numberNotationValues[:])
}

func (c config) validateAfterDigits(locName string) error {
	if err := ecma402.ValidateStringOption(numberFormatOwner, locName, "compactDisplay", c.compactDisplay, true, numberCompactDisplayValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(numberFormatOwner, locName, "useGrouping", c.useGrouping, true, numberUseGroupingValues[:]); err != nil {
		return err
	}
	return ecma402.ValidateStringOption(numberFormatOwner, locName, "signDisplay", c.signDisplay, true, numberSignDisplayValues[:])
}

func missingStyleOptionError(name, expected, loc string) error {
	return ecma402.InvalidOptionErrorExpected(numberFormatOwner, name, "", loc, expected, nil)
}
