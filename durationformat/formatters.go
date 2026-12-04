package durationformat

import (
	"fmt"

	"github.com/agentable/go-intl/listformat"
	"github.com/agentable/go-intl/locale"
	"github.com/agentable/go-intl/numberformat"
)

type numberFormatters struct {
	signVisible *numberformat.NumberFormat
	signHidden  *numberformat.NumberFormat
}

func (f *DurationFormat) buildFormatters() error {
	locales := locale.List{f.resolved.Locale}

	listStyle := listformat.Style(f.resolved.Style)
	if f.resolved.Style == DigitalStyle {
		listStyle = listformat.ShortStyle
	}
	list, err := listformat.New(locales, listformat.Options{
		Type:  optionString(listformat.Unit),
		Style: optionString(listStyle),
	})
	if err != nil {
		return fmt.Errorf("durationformat: construct list formatter: %w", err)
	}
	f.listFormatter = list

	for _, spec := range durationUnitSpecs[:] {
		opt := f.unitOptions[spec.index]
		var options numberformat.Options
		name := spec.unit
		switch opt.style {
		case LongUnitStyle, ShortUnitStyle, NarrowUnitStyle:
			options = unitNumberOptions(f.resolved, spec, opt)
			if childIsFractional(f.unitOptions, spec) {
				options = withFractionalOptions(options, f.resolved)
			}
		case NumericUnitStyle, TwoDigitUnitStyle:
			name = "numeric"
			options = numericNumberOptions(f.resolved, opt)
			if spec.index == secondsIndex {
				options = withFractionalOptions(options, f.resolved)
			}
		default:
			continue
		}
		pair, err := newNumberFormatters(locales, options, name)
		if err != nil {
			return err
		}
		f.unitFormatters[spec.index] = pair
	}
	return nil
}

func unitNumberOptions(resolved ResolvedOptions, spec durationUnitSpec, opt resolvedUnitConfig) numberformat.Options {
	return numberformat.Options{
		Style:           optionString(numberformat.UnitStyle),
		Unit:            optionString(spec.formatUnit),
		UnitDisplay:     optionString(numberformat.UnitDisplay(publicUnitStyle(opt.style))),
		NumberingSystem: optionString(resolved.NumberingSystem),
	}
}

func numericNumberOptions(resolved ResolvedOptions, opt resolvedUnitConfig) numberformat.Options {
	options := numberformat.Options{
		NumberingSystem: optionString(resolved.NumberingSystem),
		UseGrouping:     optionString(numberformat.UseGroupingFalse),
	}
	if opt.style == TwoDigitUnitStyle {
		minimumIntegerDigits := 2
		options.MinimumIntegerDigits = &minimumIntegerDigits
	}
	return options
}

func newNumberFormatters(locales locale.List, options numberformat.Options, name string) (numberFormatters, error) {
	signVisible, err := numberformat.New(locales, options)
	if err != nil {
		return numberFormatters{}, fmt.Errorf("durationformat: construct number formatter for %s: %w", name, err)
	}

	signHiddenOptions := options
	signHiddenOptions.SignDisplay = optionString(numberformat.NeverSignDisplay)
	signHidden, err := numberformat.New(locales, signHiddenOptions)
	if err != nil {
		return numberFormatters{}, fmt.Errorf("durationformat: construct sign-hidden number formatter for %s: %w", name, err)
	}
	return numberFormatters{signVisible: signVisible, signHidden: signHidden}, nil
}

func withFractionalOptions(options numberformat.Options, resolved ResolvedOptions) numberformat.Options {
	minimumFractionDigits := 0
	maximumFractionDigits := 9
	if resolved.FractionalDigits != nil {
		minimumFractionDigits = *resolved.FractionalDigits
		maximumFractionDigits = *resolved.FractionalDigits
	}
	options.MinimumFractionDigits = &minimumFractionDigits
	options.MaximumFractionDigits = &maximumFractionDigits
	options.RoundingMode = optionString(numberformat.TruncRoundingMode)
	return options
}

func optionString[T ~string](value T) *string {
	out := string(value)
	return &out
}
