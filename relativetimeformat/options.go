package relativetimeformat

import (
	intl "github.com/agentable/go-intl"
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

// Options configures a [RelativeTimeFormat]. Zero values select ECMA-402
// defaults: BestFit locale matching, locale default numbering system,
// LongStyle, and NumericAlways.
type Options struct {
	LocaleMatcher   intl.LocaleMatcher
	NumberingSystem string
	Style           Style
	Numeric         Numeric
}

type config struct {
	localeMatcher   intl.LocaleMatcher
	numberingSystem string
	style           Style
	numeric         Numeric
}

func configFromOptions(opts Options) config {
	cfg := config{
		localeMatcher:   opts.LocaleMatcher,
		numberingSystem: opts.NumberingSystem,
		style:           opts.Style,
		numeric:         opts.Numeric,
	}
	if cfg.style == "" {
		cfg.style = LongStyle
	}
	if cfg.numeric == "" {
		cfg.numeric = NumericAlways
	}
	return cfg
}

func (cfg config) validateLocaleOptions(loc string) error {
	if err := ecma402.ValidateLocaleMatcher(owner, loc, cfg.localeMatcher); err != nil {
		return err
	}
	return ecma402.ValidateUnicodeTypeOption(owner, "numberingSystem", cfg.numberingSystem, loc)
}
