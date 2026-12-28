package durationformat

import (
	"slices"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/ecma402"
)

const durationFormatOwner = "durationformat"

var (
	durationStyleValues = [...]string{
		string(LongStyle),
		string(ShortStyle),
		string(NarrowStyle),
		string(DigitalStyle),
	}
	durationDisplayValues = [...]string{
		string(AutoDisplay),
		string(AlwaysDisplay),
	}
	durationDateUnitStyleValues = [...]string{
		string(LongUnitStyle),
		string(ShortUnitStyle),
		string(NarrowUnitStyle),
	}
	durationTimeUnitStyleValues = [...]string{
		string(LongUnitStyle),
		string(ShortUnitStyle),
		string(NarrowUnitStyle),
		string(NumericUnitStyle),
		string(TwoDigitUnitStyle),
	}
	durationSubsecondUnitStyleValues = [...]string{
		string(LongUnitStyle),
		string(ShortUnitStyle),
		string(NarrowUnitStyle),
		string(NumericUnitStyle),
	}
)

type Options struct {
	LocaleMatcher       intl.LocaleMatcher
	NumberingSystem     string
	Style               Style
	Years               UnitStyle
	YearsDisplay        Display
	Months              UnitStyle
	MonthsDisplay       Display
	Weeks               UnitStyle
	WeeksDisplay        Display
	Days                UnitStyle
	DaysDisplay         Display
	Hours               UnitStyle
	HoursDisplay        Display
	Minutes             UnitStyle
	MinutesDisplay      Display
	Seconds             UnitStyle
	SecondsDisplay      Display
	Milliseconds        UnitStyle
	MillisecondsDisplay Display
	Microseconds        UnitStyle
	MicrosecondsDisplay Display
	Nanoseconds         UnitStyle
	NanosecondsDisplay  Display
	// FractionalDigits is a pointer because explicit 0 (truncate all subsecond
	// digits) differs from omitted (show up to 9 significant subsecond digits).
	FractionalDigits *int
}

type config struct {
	localeMatcher       intl.LocaleMatcher
	numberingSystem     string
	style               string
	units               [unitCount]unitConfig
	fractionalDigits    int
	hasFractionalDigits bool
}

type unitConfig struct {
	style      string
	hasStyle   bool
	display    string
	hasDisplay bool
}

type resolvedUnitConfig struct {
	style   UnitStyle
	display Display
}

func defaultConfig() config {
	return config{
		localeMatcher: intl.BestFit,
		style:         string(ShortStyle),
	}
}

func applyOptions(cfg *config, opts Options) {
	if opts.LocaleMatcher != "" {
		cfg.localeMatcher = opts.LocaleMatcher
	}
	cfg.numberingSystem = opts.NumberingSystem
	if opts.Style != "" {
		cfg.style = string(opts.Style)
	}
	cfg.units = optionUnitConfigs(opts)
	if opts.FractionalDigits != nil {
		cfg.fractionalDigits = *opts.FractionalDigits
		cfg.hasFractionalDigits = true
	}
}

func optionUnitConfigs(opts Options) [unitCount]unitConfig {
	return [unitCount]unitConfig{
		yearsIndex:        optionUnitConfig(opts.Years, opts.YearsDisplay),
		monthsIndex:       optionUnitConfig(opts.Months, opts.MonthsDisplay),
		weeksIndex:        optionUnitConfig(opts.Weeks, opts.WeeksDisplay),
		daysIndex:         optionUnitConfig(opts.Days, opts.DaysDisplay),
		hoursIndex:        optionUnitConfig(opts.Hours, opts.HoursDisplay),
		minutesIndex:      optionUnitConfig(opts.Minutes, opts.MinutesDisplay),
		secondsIndex:      optionUnitConfig(opts.Seconds, opts.SecondsDisplay),
		millisecondsIndex: optionUnitConfig(opts.Milliseconds, opts.MillisecondsDisplay),
		microsecondsIndex: optionUnitConfig(opts.Microseconds, opts.MicrosecondsDisplay),
		nanosecondsIndex:  optionUnitConfig(opts.Nanoseconds, opts.NanosecondsDisplay),
	}
}

func optionUnitConfig(style UnitStyle, display Display) unitConfig {
	return unitConfig{
		style:      string(style),
		hasStyle:   style != "",
		display:    string(display),
		hasDisplay: display != "",
	}
}

func durationUnitStyleValues(set durationUnitStyleSet) []string {
	switch set {
	case durationDateUnitStyleSet:
		return durationDateUnitStyleValues[:]
	case durationTimeUnitStyleSet:
		return durationTimeUnitStyleValues[:]
	case durationSubsecondUnitStyleSet:
		return durationSubsecondUnitStyleValues[:]
	default:
		return nil
	}
}

func (cfg config) validateLocaleOptions(locName string) error {
	if err := ecma402.ValidateLocaleMatcher(durationFormatOwner, locName, cfg.localeMatcher); err != nil {
		return err
	}
	return ecma402.ValidateUnicodeTypeOption(durationFormatOwner, "numberingSystem", cfg.numberingSystem, locName)
}

func validateBaseStyle(style, locName string) error {
	return ecma402.ValidateStringOption(durationFormatOwner, locName, "style", style, true, durationStyleValues[:])
}

// ResolveStyle checks one unit's style and display in descending unit order.
// Use plural names such as "hours" and "minutes". Empty options use defaults.
// Start with an empty previous style and pass each result to the next call.
// A "fractional" result tracks numeric subseconds and is valid only as previous.
// An unknown previous style returns an invalid option error before style or display is checked.
func ResolveStyle(base Style, unit string, style UnitStyle, display Display, previous UnitStyle) (UnitStyle, error) {
	if base == "" {
		base = ShortStyle
	}
	if err := validateBaseStyle(string(base), ""); err != nil {
		return "", err
	}
	for _, spec := range durationUnitSpecs[:] {
		if spec.unit == unit {
			if previous != "" && previous != fractionalUnitStyle && !slices.Contains(durationTimeUnitStyleValues[:], string(previous)) {
				return "", invalidDurationUnitOption("previous", string(previous), "an empty style or a result of ResolveStyle", "")
			}
			resolved, err := getDurationUnitOptions(spec, optionUnitConfig(style, display), base, previous, "")
			return resolved.style, err
		}
	}
	return "", invalidDurationUnitOption("unit", unit, "a plural duration unit from years through nanoseconds", "")
}

func resolveUnitOptions(cfg config, locName string) ([unitCount]resolvedUnitConfig, error) {
	var out [unitCount]resolvedUnitConfig
	prevStyle := UnitStyle("")
	for _, spec := range durationUnitSpecs[:] {
		resolved, err := getDurationUnitOptions(spec, cfg.units[spec.index], Style(cfg.style), prevStyle, locName)
		if err != nil {
			return out, err
		}
		out[spec.index] = resolved
		if spec.trackPrevious {
			prevStyle = resolved.style
		}
	}
	return out, nil
}

func getDurationUnitOptions(spec durationUnitSpec, unit unitConfig, baseStyle Style, prevStyle UnitStyle, loc string) (resolvedUnitConfig, error) {
	style := UnitStyle(unit.style)
	displayDefault := AlwaysDisplay
	if !unit.hasStyle {
		switch {
		case baseStyle == DigitalStyle:
			style = spec.digitalDefault
			if !spec.clockUnit {
				displayDefault = AutoDisplay
			}
		case continuesDurationStyleChain(prevStyle):
			style = NumericUnitStyle
			if !spec.clockContinuation {
				displayDefault = AutoDisplay
			}
		default:
			style = UnitStyle(baseStyle)
			displayDefault = AutoDisplay
		}
	}
	if err := ecma402.ValidateStringOption(durationFormatOwner, loc, spec.unit, string(style), true, durationUnitStyleValues(spec.styleSet)); err != nil {
		if continuesDurationStyleChain(prevStyle) && (spec.clockContinuation || spec.fractional) {
			return resolvedUnitConfig{}, invalidDurationContinuation(spec, style, loc)
		}
		return resolvedUnitConfig{}, err
	}
	if style == NumericUnitStyle && spec.fractional {
		style = fractionalUnitStyle
		displayDefault = AutoDisplay
	}
	display := Display(unit.display)
	if !unit.hasDisplay {
		display = displayDefault
	}
	if err := ecma402.ValidateStringOption(durationFormatOwner, loc, spec.unit+"Display", string(display), true, durationDisplayValues[:]); err != nil {
		return resolvedUnitConfig{}, err
	}
	if err := validateDurationUnitStyle(spec, style, display, prevStyle, loc); err != nil {
		return resolvedUnitConfig{}, err
	}
	if spec.clockContinuation && continuesClockStyleChain(prevStyle) {
		style = TwoDigitUnitStyle
	}
	return resolvedUnitConfig{style: style, display: display}, nil
}

func validateDurationUnitStyle(spec durationUnitSpec, style UnitStyle, display Display, prevStyle UnitStyle, loc string) error {
	if display == AlwaysDisplay && style == fractionalUnitStyle {
		return invalidDurationUnitOption(
			spec.unit+"Display",
			string(display),
			"auto display when formatting subsecond units as a fractional part",
			loc,
		)
	}
	if !continuesDurationStyleChain(prevStyle) || style == fractionalUnitStyle {
		return nil
	}
	if spec.fractional || prevStyle == fractionalUnitStyle || !continuesClockStyleChain(style) {
		return invalidDurationContinuation(spec, style, loc)
	}
	return nil
}

func invalidDurationContinuation(spec durationUnitSpec, style UnitStyle, loc string) error {
	if spec.fractional {
		return invalidDurationUnitOption(spec.unit, string(style), "numeric style with auto display for subsecond units", loc)
	}
	return invalidDurationUnitOption(spec.unit, string(style), "numeric or 2-digit style for clock units", loc)
}

func continuesDurationStyleChain(style UnitStyle) bool {
	return style == fractionalUnitStyle || continuesClockStyleChain(style)
}

func continuesClockStyleChain(style UnitStyle) bool {
	return style == NumericUnitStyle || style == TwoDigitUnitStyle
}

func invalidDurationUnitOption(name, value, expected, loc string) error {
	return ecma402.InvalidOptionErrorExpected(durationFormatOwner, name, value, loc, expected, nil)
}
