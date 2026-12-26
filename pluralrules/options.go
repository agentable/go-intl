package pluralrules

import (
	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/ecma402"
	ecma402nf "github.com/agentable/go-intl/internal/ecma402/numberformat"
)

const pluralRulesOwner = "pluralrules"

// Type selects cardinal or ordinal plural rules.
type Type string

// Notation selects standard, scientific, engineering, or compact notation.
type Notation string

// CompactDisplay selects short or long compact notation display.
type CompactDisplay string

// RoundingMode selects an ECMA-402 rounding mode.
type RoundingMode string

// RoundingPriority selects how fraction and significant digits interact.
type RoundingPriority string

// TrailingZeroDisplay controls trailing zero stripping.
type TrailingZeroDisplay string

const (
	// Cardinal selects plural categories for quantities such as "1 item".
	Cardinal Type = "cardinal"
	// Ordinal selects plural categories for ordinals such as "1st".
	Ordinal Type = "ordinal"

	StandardNotation    Notation = "standard"
	ScientificNotation  Notation = "scientific"
	EngineeringNotation Notation = "engineering"
	CompactNotation     Notation = "compact"

	ShortCompactDisplay CompactDisplay = "short"
	LongCompactDisplay  CompactDisplay = "long"

	CeilRoundingMode       RoundingMode = "ceil"
	FloorRoundingMode      RoundingMode = "floor"
	ExpandRoundingMode     RoundingMode = "expand"
	TruncRoundingMode      RoundingMode = "trunc"
	HalfCeilRoundingMode   RoundingMode = "halfCeil"
	HalfFloorRoundingMode  RoundingMode = "halfFloor"
	HalfExpandRoundingMode RoundingMode = "halfExpand"
	HalfTruncRoundingMode  RoundingMode = "halfTrunc"
	HalfEvenRoundingMode   RoundingMode = "halfEven"

	AutoRoundingPriority          RoundingPriority = "auto"
	MorePrecisionRoundingPriority RoundingPriority = "morePrecision"
	LessPrecisionRoundingPriority RoundingPriority = "lessPrecision"

	AutoTrailingZeroDisplay           TrailingZeroDisplay = "auto"
	StripIfIntegerTrailingZeroDisplay TrailingZeroDisplay = "stripIfInteger"
)

var pluralRuleTypeValues = [...]string{
	string(Cardinal),
	string(Ordinal),
}

func (t Type) String() string {
	if t == "" {
		return string(Cardinal)
	}
	return string(t)
}

func (t Type) MarshalText() ([]byte, error) {
	return []byte(t.String()), nil
}

// Options configures PluralRules construction.
//
// Zero values select ECMA-402 defaults. Only MinimumFractionDigits and
// MaximumFractionDigits are pointers so an explicit 0 is distinct from omitted.
// RoundingIncrement greater than one requires fraction digit rounding
// with equal bounds. A conflicting strategy returns [intl.ErrRoundingTypeConflict].
type Options struct {
	LocaleMatcher            intl.LocaleMatcher
	Type                     Type
	MinimumIntegerDigits     int
	MinimumFractionDigits    *int
	MaximumFractionDigits    *int
	MinimumSignificantDigits int
	MaximumSignificantDigits int
	RoundingIncrement        int
	RoundingMode             RoundingMode
	RoundingPriority         RoundingPriority
	TrailingZeroDisplay      TrailingZeroDisplay
	Notation                 Notation
	CompactDisplay           CompactDisplay
}

type config struct {
	typ            string
	localeMatcher  intl.LocaleMatcher
	digits         ecma402nf.DigitOptionConfig
	notation       string
	compactDisplay string
}

func configFromOptions(opts Options) config {
	cfg := config{
		typ:            string(Cardinal),
		localeMatcher:  opts.LocaleMatcher,
		digits:         ecma402nf.DefaultDigitOptionConfig(),
		notation:       string(StandardNotation),
		compactDisplay: string(ShortCompactDisplay),
	}
	if opts.Type != "" {
		cfg.typ = string(opts.Type)
	}
	cfg.digits.ApplyOverrides(ecma402nf.DigitOptionOverrides{
		MinimumIntegerDigits:     opts.MinimumIntegerDigits,
		MinimumFractionDigits:    opts.MinimumFractionDigits,
		MaximumFractionDigits:    opts.MaximumFractionDigits,
		MinimumSignificantDigits: opts.MinimumSignificantDigits,
		MaximumSignificantDigits: opts.MaximumSignificantDigits,
		RoundingIncrement:        opts.RoundingIncrement,
		RoundingMode:             string(opts.RoundingMode),
		RoundingPriority:         string(opts.RoundingPriority),
		TrailingZeroDisplay:      string(opts.TrailingZeroDisplay),
	})
	if opts.Notation != "" {
		cfg.notation = string(opts.Notation)
	}
	if opts.CompactDisplay != "" {
		cfg.compactDisplay = string(opts.CompactDisplay)
	}
	return cfg
}

func (c config) validate(locName string) error {
	if err := ecma402.ValidateLocaleMatcher(pluralRulesOwner, locName, c.localeMatcher); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(pluralRulesOwner, locName, "type", c.typ, true, pluralRuleTypeValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(pluralRulesOwner, locName, "notation", c.notation, true, ecma402nf.NotationValues[:]); err != nil {
		return err
	}
	return ecma402.ValidateStringOption(pluralRulesOwner, locName, "compactDisplay", c.compactDisplay, true, ecma402nf.CompactDisplayValues[:])
}
