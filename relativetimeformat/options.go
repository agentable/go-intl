package relativetimeformat

import (
	"github.com/agentable/go-intl/internal/ecma402"
)

const owner = "relativetimeformat"

var (
	styleValues = [...]string{
		string(LongStyle),
		string(ShortStyle),
		string(NarrowStyle),
	}
	numericValues = [...]string{
		string(NumericAlways),
		string(NumericAuto),
	}
)

type Options struct {
	LocaleMatcher   *string
	NumberingSystem *string
	Style           *string
	Numeric         *string
}

type config struct {
	localeMatcher      string
	hasLocaleMatcher   bool
	numberingSystem    string
	hasNumberingSystem bool
	style              string
	numeric            string
}

func defaultConfig() config {
	return config{
		localeMatcher: string(BestFitLocaleMatcher),
		style:         string(LongStyle),
		numeric:       string(NumericAlways),
	}
}

func applyOptions(cfg *config, opts Options) {
	ecma402.ApplyOptionInput(&cfg.localeMatcher, &cfg.hasLocaleMatcher, opts.LocaleMatcher)
	ecma402.ApplyOptionInput(&cfg.numberingSystem, &cfg.hasNumberingSystem, opts.NumberingSystem)
	ecma402.ApplyOption(&cfg.style, opts.Style)
	ecma402.ApplyOption(&cfg.numeric, opts.Numeric)
}

func (cfg config) validateLocaleOptions(loc string) error {
	if err := ecma402.ValidateStringOptions(
		owner,
		loc,
		ecma402.LocaleMatcherOptionInput(cfg.localeMatcher, cfg.hasLocaleMatcher),
	); err != nil {
		return err
	}
	return ecma402.ValidateUnicodeTypeOptionInput(owner, "numberingSystem", cfg.numberingSystem, loc, cfg.hasNumberingSystem)
}

func styleOption(value string) ecma402.StringOption {
	return ecma402.RequiredStringOption("style", value, styleValues[:]...)
}

func numericOption(value string) ecma402.StringOption {
	return ecma402.RequiredStringOption("numeric", value, numericValues[:]...)
}
