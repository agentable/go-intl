package numberformat

import (
	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/ecma402"
	ecma402nf "github.com/agentable/go-intl/internal/ecma402/numberformat"
	"github.com/agentable/go-intl/internal/unitid"
)

const numberFormatOwner = "numberformat"

// ValidCurrencyCode reports whether code consists of three ASCII letters.
// The code need not appear in the supported currency list.
func ValidCurrencyCode(code string) bool {
	return ecma402.IsWellFormedCurrencyCode(code)
}

// ValidUnitIdentifier reports whether unit is a sanctioned simple unit
// or a pair of such units joined by "-per-".
func ValidUnitIdentifier(unit string) bool {
	return unitid.IsWellFormedUnitIdentifier(unit)
}

// Options configures a [NumberFormat]. Zero values select ECMA-402 defaults.
// Only MinimumFractionDigits and MaximumFractionDigits are pointers so an
// explicit 0 is distinct from omitted.
// RoundingIncrement greater than one requires fraction digit rounding
// with equal bounds. A conflicting strategy returns [intl.ErrRoundingTypeConflict].
type Options struct {
	Style                    Style
	Currency                 string
	CurrencyDisplay          CurrencyDisplay
	CurrencySign             CurrencySign
	Unit                     string
	UnitDisplay              UnitDisplay
	MinimumIntegerDigits     int
	MinimumFractionDigits    *int
	MaximumFractionDigits    *int
	MinimumSignificantDigits int
	MaximumSignificantDigits int
	RoundingIncrement        int
	RoundingPriority         RoundingPriority
	RoundingMode             RoundingMode
	TrailingZeroDisplay      TrailingZeroDisplay
	Notation                 Notation
	CompactDisplay           CompactDisplay
	UseGrouping              UseGrouping
	SignDisplay              SignDisplay
	LocaleMatcher            intl.LocaleMatcher
	NumberingSystem          string
}

// ValidateDigits checks only digit and rounding options. Style, Currency
// and Notation determine precision defaults just as they do in [New].
func (o Options) ValidateDigits() error {
	_, err := resolveDigitOptions(configFromOptions(o), "")
	return err
}

type config struct {
	style           Style
	currency        string
	currencyDisplay CurrencyDisplay
	currencySign    CurrencySign
	unit            string
	unitDisplay     UnitDisplay
	digits          ecma402nf.DigitOptionConfig
	notation        Notation
	compactDisplay  CompactDisplay
	useGrouping     UseGrouping
	signDisplay     SignDisplay
	localeMatcher   intl.LocaleMatcher
	numberingSystem string
}

func configFromOptions(opts Options) config {
	cfg := config{
		style:           opts.Style,
		currency:        opts.Currency,
		currencyDisplay: opts.CurrencyDisplay,
		currencySign:    opts.CurrencySign,
		unit:            opts.Unit,
		unitDisplay:     opts.UnitDisplay,
		digits:          ecma402nf.DefaultDigitOptionConfig(),
		notation:        opts.Notation,
		compactDisplay:  opts.CompactDisplay,
		useGrouping:     opts.UseGrouping,
		signDisplay:     opts.SignDisplay,
		localeMatcher:   opts.LocaleMatcher,
		numberingSystem: opts.NumberingSystem,
	}
	if cfg.style == "" {
		cfg.style = DecimalStyle
	}
	if cfg.style == CurrencyStyle && ValidCurrencyCode(cfg.currency) {
		cfg.currency = ecma402.CanonicalCurrencyCode(cfg.currency)
	}
	if cfg.currencyDisplay == "" {
		cfg.currencyDisplay = CurrencyDisplaySymbol
	}
	if cfg.currencySign == "" {
		cfg.currencySign = StandardCurrencySign
	}
	if cfg.unitDisplay == "" {
		cfg.unitDisplay = ShortUnitDisplay
	}
	if cfg.notation == "" {
		cfg.notation = StandardNotation
	}
	if cfg.compactDisplay == "" {
		cfg.compactDisplay = ShortCompactDisplay
	}
	if cfg.useGrouping == "" {
		if cfg.notation == CompactNotation {
			cfg.useGrouping = UseGroupingMin2
		} else {
			cfg.useGrouping = UseGroupingAuto
		}
	}
	if cfg.signDisplay == "" {
		cfg.signDisplay = AutoSignDisplay
	}
	cfg.digits.ApplyOverrides(ecma402nf.DigitOptionOverrides{
		MinimumIntegerDigits:     opts.MinimumIntegerDigits,
		MinimumFractionDigits:    opts.MinimumFractionDigits,
		MaximumFractionDigits:    opts.MaximumFractionDigits,
		MinimumSignificantDigits: opts.MinimumSignificantDigits,
		MaximumSignificantDigits: opts.MaximumSignificantDigits,
		RoundingIncrement:        opts.RoundingIncrement,
		RoundingPriority:         string(opts.RoundingPriority),
		RoundingMode:             string(opts.RoundingMode),
		TrailingZeroDisplay:      string(opts.TrailingZeroDisplay),
	})
	return cfg
}

var (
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
	if err := ecma402.ValidateLocaleMatcher(numberFormatOwner, locName, c.localeMatcher); err != nil {
		return err
	}
	if err := ecma402.ValidateUnicodeTypeOption(numberFormatOwner, "numberingSystem", c.numberingSystem, locName); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(numberFormatOwner, locName, "style", string(c.style), true, numberStyleValues[:]); err != nil {
		return err
	}
	if c.currency != "" && !ValidCurrencyCode(c.currency) {
		return ecma402.InvalidCurrencyCodeOptionError(numberFormatOwner, "currency", c.currency, locName)
	}
	if c.style == CurrencyStyle && c.currency == "" {
		return missingStyleOptionError("currency", `a currency code when style is "currency"`, locName)
	}
	if err := ecma402.ValidateStringOption(numberFormatOwner, locName, "currencyDisplay", string(c.currencyDisplay), true, numberCurrencyDisplayValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(numberFormatOwner, locName, "currencySign", string(c.currencySign), true, numberCurrencySignValues[:]); err != nil {
		return err
	}
	if c.unit != "" && !ValidUnitIdentifier(c.unit) {
		return ecma402.InvalidUnitIdentifierOptionError(numberFormatOwner, "unit", c.unit, locName)
	}
	if c.style == UnitStyle && c.unit == "" {
		return missingStyleOptionError("unit", `a sanctioned unit identifier when style is "unit"`, locName)
	}
	if err := ecma402.ValidateStringOption(numberFormatOwner, locName, "unitDisplay", string(c.unitDisplay), true, numberUnitDisplayValues[:]); err != nil {
		return err
	}
	return ecma402.ValidateStringOption(numberFormatOwner, locName, "notation", string(c.notation), true, numberNotationValues[:])
}

func (c config) validateAfterDigits(locName string) error {
	if err := ecma402.ValidateStringOption(numberFormatOwner, locName, "compactDisplay", string(c.compactDisplay), true, numberCompactDisplayValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(numberFormatOwner, locName, "useGrouping", string(c.useGrouping), true, numberUseGroupingValues[:]); err != nil {
		return err
	}
	return ecma402.ValidateStringOption(numberFormatOwner, locName, "signDisplay", string(c.signDisplay), true, numberSignDisplayValues[:])
}

func missingStyleOptionError(name, expected, loc string) error {
	return ecma402.InvalidOptionErrorExpected(numberFormatOwner, name, "", loc, expected, nil)
}
