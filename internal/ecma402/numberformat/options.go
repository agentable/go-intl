package ecma402nf

import (
	"slices"
	"strconv"
	"strings"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/decimal"
	"github.com/agentable/go-intl/internal/ecma402"
)

// RoundingType names the ECMA-402 rounding branch selected for digit options.
type RoundingType string

const (
	// RoundingTypeFractionDigits rounds with fraction digit bounds.
	RoundingTypeFractionDigits RoundingType = "fractionDigits"
	// RoundingTypeSignificantDigits rounds with significant digit bounds.
	RoundingTypeSignificantDigits RoundingType = "significantDigits"
	// RoundingTypeMorePrecision chooses the more precise fraction/significant result.
	RoundingTypeMorePrecision RoundingType = "morePrecision"
	// RoundingTypeLessPrecision chooses the less precise fraction/significant result.
	RoundingTypeLessPrecision RoundingType = "lessPrecision"
)

const (
	notationStandard    = "standard"
	notationScientific  = "scientific"
	notationEngineering = "engineering"
	notationCompact     = "compact"

	compactDisplayShort = "short"
	compactDisplayLong  = "long"

	roundingPriorityAuto          = "auto"
	roundingPriorityMorePrecision = "morePrecision"
	roundingPriorityLessPrecision = "lessPrecision"

	trailingZeroDisplayAuto           = "auto"
	trailingZeroDisplayStripIfInteger = "stripIfInteger"
)

var (
	NotationValues = [...]string{
		notationStandard,
		notationScientific,
		notationEngineering,
		notationCompact,
	}
	CompactDisplayValues = [...]string{
		compactDisplayShort,
		compactDisplayLong,
	}
	roundingPriorityValues = [...]string{
		roundingPriorityAuto,
		roundingPriorityMorePrecision,
		roundingPriorityLessPrecision,
	}
	trailingZeroDisplayValues = [...]string{
		trailingZeroDisplayAuto,
		trailingZeroDisplayStripIfInteger,
	}
)

// DigitOptionConfig carries caller-normalized digit options before
// SetNumberFormatDigitOptions resolves ECMA-402 defaults.
type DigitOptionConfig struct {
	MinimumIntegerDigits     int
	MinimumFractionDigits    int
	MaximumFractionDigits    int
	MinimumSignificantDigits int
	MaximumSignificantDigits int
	RoundingIncrement        int
	RoundingMode             string
	RoundingPriority         string
	TrailingZeroDisplay      string

	HasMinimumFractionDigits    bool
	HasMaximumFractionDigits    bool
	HasMinimumSignificantDigits bool
	HasMaximumSignificantDigits bool
}

// DigitOptionOverrides carries caller-provided digit options using Go zero
// values for 1-based integers and string enums, and *int only for
// MinimumFractionDigits / MaximumFractionDigits where 0 is distinct from omitted.
type DigitOptionOverrides struct {
	MinimumIntegerDigits     int
	MinimumFractionDigits    *int
	MaximumFractionDigits    *int
	MinimumSignificantDigits int
	MaximumSignificantDigits int
	RoundingIncrement        int
	RoundingMode             string
	RoundingPriority         string
	TrailingZeroDisplay      string
}

// DefaultDigitOptionConfig returns the shared ECMA-402 digit option defaults
// used by NumberFormat-family constructors before style-specific defaults apply.
func DefaultDigitOptionConfig() DigitOptionConfig {
	return DigitOptionConfig{
		MinimumIntegerDigits:  1,
		MinimumFractionDigits: 0,
		MaximumFractionDigits: 3,
		RoundingIncrement:     1,
		RoundingMode:          string(decimal.RoundHalfExpand),
		RoundingPriority:      roundingPriorityAuto,
		TrailingZeroDisplay:   trailingZeroDisplayAuto,
	}
}

// ApplyOverrides applies caller-provided digit options while preserving
// omitted-vs-zero state for fraction digits.
func (c *DigitOptionConfig) ApplyOverrides(opts DigitOptionOverrides) {
	if opts.MinimumIntegerDigits != 0 {
		c.MinimumIntegerDigits = opts.MinimumIntegerDigits
	}
	if opts.MinimumFractionDigits != nil {
		c.MinimumFractionDigits = *opts.MinimumFractionDigits
		c.HasMinimumFractionDigits = true
	}
	if opts.MaximumFractionDigits != nil {
		c.MaximumFractionDigits = *opts.MaximumFractionDigits
		c.HasMaximumFractionDigits = true
	}
	if opts.MinimumSignificantDigits != 0 {
		c.MinimumSignificantDigits = opts.MinimumSignificantDigits
		c.HasMinimumSignificantDigits = true
	}
	if opts.MaximumSignificantDigits != 0 {
		c.MaximumSignificantDigits = opts.MaximumSignificantDigits
		c.HasMaximumSignificantDigits = true
	}
	if opts.RoundingIncrement != 0 {
		c.RoundingIncrement = opts.RoundingIncrement
	}
	if opts.RoundingMode != "" {
		c.RoundingMode = opts.RoundingMode
	}
	if opts.RoundingPriority != "" {
		c.RoundingPriority = opts.RoundingPriority
	}
	if opts.TrailingZeroDisplay != "" {
		c.TrailingZeroDisplay = opts.TrailingZeroDisplay
	}
}

// ResolvedDigitOptions is the fully resolved digit state and selected rounding
// branch.
type ResolvedDigitOptions struct {
	DigitOptions
	RoundingType RoundingType
}

// ResolvedDigitProperties carries digit resolved-option properties whose
// ECMA-402 visibility depends on the selected rounding branch.
type ResolvedDigitProperties struct {
	MinimumFractionDigits    *int
	MaximumFractionDigits    *int
	MinimumSignificantDigits int
	MaximumSignificantDigits int
}

// ResolvedProperties returns the digit resolved-option properties visible for
// this resolved digit state.
func (d ResolvedDigitOptions) ResolvedProperties() ResolvedDigitProperties {
	switch d.RoundingType {
	case RoundingTypeFractionDigits:
		return ResolvedDigitProperties{
			MinimumFractionDigits: new(d.MinimumFractionDigits),
			MaximumFractionDigits: new(d.MaximumFractionDigits),
		}
	case RoundingTypeSignificantDigits:
		return ResolvedDigitProperties{
			MinimumSignificantDigits: d.MinimumSignificantDigits,
			MaximumSignificantDigits: d.MaximumSignificantDigits,
		}
	default:
		return ResolvedDigitProperties{
			MinimumFractionDigits:    new(d.MinimumFractionDigits),
			MaximumFractionDigits:    new(d.MaximumFractionDigits),
			MinimumSignificantDigits: d.MinimumSignificantDigits,
			MaximumSignificantDigits: d.MaximumSignificantDigits,
		}
	}
}

// CanUseIntegerOperands reports whether integer numeric bridges can bypass
// decimal operand construction for Intl.PluralRules without changing selected
// categories.
func (d ResolvedDigitOptions) CanUseIntegerOperands(notation string) bool {
	return notation == notationStandard &&
		d.RoundingType == RoundingTypeFractionDigits &&
		d.MinimumFractionDigits == 0 &&
		d.RoundingIncrement == 1 &&
		d.RoundingPriority == roundingPriorityAuto
}

// InvalidDigitOption identifies the ECMA-402 digit option that failed validation.
type InvalidDigitOption struct {
	Name     string
	Value    string
	Expected string
	cause    error
}

// InvalidDigitOptionError returns an invalid-option error for a failed shared
// NumberFormat digit option.
func InvalidDigitOptionError(owner string, invalid InvalidDigitOption, loc string) error {
	return ecma402.InvalidOptionErrorExpected(owner, invalid.Name, invalid.Value, loc, invalid.Expected, invalid.cause)
}

// SetNumberFormatDigitOptions resolves ECMA-402 digit options for NumberFormat
// and PluralRules.
func SetNumberFormatDigitOptions(in DigitOptionConfig, mnfdDefault, mxfdDefault int, notation string) (ResolvedDigitOptions, InvalidDigitOption, bool) {
	roundingMode, invalid, failed := validateDigitConfig(in)
	if failed {
		return ResolvedDigitOptions{}, invalid, true
	}
	if in.RoundingIncrement != 1 {
		mxfdDefault = mnfdDefault
	}

	out := ResolvedDigitOptions{
		DigitOptions: DigitOptions{
			MinimumIntegerDigits: in.MinimumIntegerDigits,
			RoundingIncrement:    in.RoundingIncrement,
			RoundingMode:         roundingMode,
			TrailingZeroDisplay:  in.TrailingZeroDisplay,
		},
	}

	hasSd := in.HasMinimumSignificantDigits || in.HasMaximumSignificantDigits
	hasFd := in.HasMinimumFractionDigits || in.HasMaximumFractionDigits
	needSd, needFd := true, true
	if in.RoundingPriority == roundingPriorityAuto {
		needSd = hasSd
		if hasSd || (!hasFd && notation == notationCompact) {
			needFd = false
		}
	}

	if needSd {
		if inv, bad := checkIntRange("minimumSignificantDigits", in.MinimumSignificantDigits, 1, 21, in.HasMinimumSignificantDigits); bad {
			return ResolvedDigitOptions{}, inv, true
		}
		if inv, bad := checkIntRange("maximumSignificantDigits", in.MaximumSignificantDigits, 1, 21, in.HasMaximumSignificantDigits); bad {
			return ResolvedDigitOptions{}, inv, true
		}
		if hasSd {
			out.MinimumSignificantDigits = in.MinimumSignificantDigits
			if !in.HasMinimumSignificantDigits {
				out.MinimumSignificantDigits = 1
			}
			out.MaximumSignificantDigits = in.MaximumSignificantDigits
			if !in.HasMaximumSignificantDigits {
				out.MaximumSignificantDigits = 21
			}
			if out.MinimumSignificantDigits > out.MaximumSignificantDigits {
				return ResolvedDigitOptions{}, invalidDigitOption(
					"maximumSignificantDigits",
					strconv.Itoa(out.MaximumSignificantDigits),
					"greater than or equal to minimumSignificantDigits",
				), true
			}
		} else {
			out.MinimumSignificantDigits = 1
			out.MaximumSignificantDigits = 21
		}
	}
	if needFd {
		if inv, bad := checkIntRange("minimumFractionDigits", in.MinimumFractionDigits, 0, 100, in.HasMinimumFractionDigits); bad {
			return ResolvedDigitOptions{}, inv, true
		}
		if inv, bad := checkIntRange("maximumFractionDigits", in.MaximumFractionDigits, 0, 100, in.HasMaximumFractionDigits); bad {
			return ResolvedDigitOptions{}, inv, true
		}
		if hasFd {
			mnfd, hasMnfd := in.MinimumFractionDigits, in.HasMinimumFractionDigits
			mxfd, hasMxfd := in.MaximumFractionDigits, in.HasMaximumFractionDigits
			switch {
			case !hasMnfd:
				mnfd = min(mnfdDefault, mxfd)
			case !hasMxfd:
				mxfd = max(mxfdDefault, mnfd)
			case mnfd > mxfd:
				return ResolvedDigitOptions{}, invalidDigitOption(
					"maximumFractionDigits",
					strconv.Itoa(mxfd),
					"greater than or equal to minimumFractionDigits",
				), true
			}
			out.MinimumFractionDigits = mnfd
			out.MaximumFractionDigits = mxfd
		} else {
			out.MinimumFractionDigits = mnfdDefault
			out.MaximumFractionDigits = mxfdDefault
		}
	}

	switch {
	case !needSd && !needFd:
		out.MinimumFractionDigits = 0
		out.MaximumFractionDigits = 0
		out.MinimumSignificantDigits = 1
		out.MaximumSignificantDigits = 2
		out.RoundingType = RoundingTypeMorePrecision
		out.RoundingPriority = roundingPriorityMorePrecision
	case in.RoundingPriority == roundingPriorityMorePrecision:
		out.RoundingType = RoundingTypeMorePrecision
		out.RoundingPriority = roundingPriorityMorePrecision
	case in.RoundingPriority == roundingPriorityLessPrecision:
		out.RoundingType = RoundingTypeLessPrecision
		out.RoundingPriority = roundingPriorityLessPrecision
	case hasSd:
		out.RoundingType = RoundingTypeSignificantDigits
		out.RoundingPriority = roundingPriorityAuto
	default:
		out.RoundingType = RoundingTypeFractionDigits
		out.RoundingPriority = roundingPriorityAuto
	}

	if in.RoundingIncrement != 1 {
		if out.RoundingType != RoundingTypeFractionDigits {
			return ResolvedDigitOptions{}, InvalidDigitOption{
				Name:     "roundingIncrement",
				Value:    strconv.Itoa(in.RoundingIncrement),
				Expected: "roundingIncrement 1 when not using fraction digit rounding",
				cause:    intl.ErrRoundingTypeConflict,
			}, true
		}
		if out.MaximumFractionDigits != out.MinimumFractionDigits {
			return ResolvedDigitOptions{}, invalidDigitOption(
				"roundingIncrement",
				strconv.Itoa(in.RoundingIncrement),
				"equal minimumFractionDigits and maximumFractionDigits when roundingIncrement is not 1",
			), true
		}
	}
	return out, InvalidDigitOption{}, false
}

func validateDigitConfig(in DigitOptionConfig) (decimal.RoundingMode, InvalidDigitOption, bool) {
	if inv, bad := checkIntRange("minimumIntegerDigits", in.MinimumIntegerDigits, 1, 21, true); bad {
		return "", inv, true
	}
	if inv, bad := checkIntRange("roundingIncrement", in.RoundingIncrement, 1, 5000, true); bad {
		return "", inv, true
	}
	if !decimal.IsValidRoundingIncrement(in.RoundingIncrement) {
		return "", invalidDigitOption("roundingIncrement", strconv.Itoa(in.RoundingIncrement), expectedRoundingIncrement()), true
	}
	mode, err := decimal.ParseRoundingMode(in.RoundingMode)
	if err != nil {
		return "", invalidDigitOption("roundingMode", in.RoundingMode, ecma402.ExpectedStringValues(decimal.RoundingModeNames())), true
	}
	if !slices.Contains(roundingPriorityValues[:], in.RoundingPriority) {
		return "", invalidDigitOption("roundingPriority", in.RoundingPriority, ecma402.ExpectedStringValues(roundingPriorityValues[:])), true
	}
	if !slices.Contains(trailingZeroDisplayValues[:], in.TrailingZeroDisplay) {
		return "", invalidDigitOption("trailingZeroDisplay", in.TrailingZeroDisplay, ecma402.ExpectedStringValues(trailingZeroDisplayValues[:])), true
	}
	return mode, InvalidDigitOption{}, false
}

func checkIntRange(name string, value, minVal, maxVal int, set bool) (InvalidDigitOption, bool) {
	if !set || (value >= minVal && value <= maxVal) {
		return InvalidDigitOption{}, false
	}
	return invalidDigitOption(name, strconv.Itoa(value), ecma402.ExpectedIntegerRange(minVal, maxVal)), true
}

func invalidDigitOption(name, value, expected string) InvalidDigitOption {
	return InvalidDigitOption{Name: name, Value: value, Expected: expected}
}

func expectedRoundingIncrement() string {
	return "one of " + intValues(decimal.RoundingIncrements())
}

func intValues(values []int) string {
	var b strings.Builder
	for i, value := range values {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(strconv.Itoa(value))
	}
	return b.String()
}
