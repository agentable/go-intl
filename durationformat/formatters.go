package durationformat

import (
	"fmt"

	"github.com/agentable/go-intl/listformat"
	"github.com/agentable/go-intl/locale"
	"github.com/agentable/go-intl/numberformat"
)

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
	return nil
}

func (f *DurationFormat) unitFormatter(index unitIndex) *numberformat.NumberFormat {
	f.unitOnce[index].Do(func() {
		spec := durationUnitSpecs[index]
		opt := f.unitOptions[index]
		var options numberformat.Options
		switch opt.style {
		case LongUnitStyle, ShortUnitStyle, NarrowUnitStyle:
			options = unitNumberOptions(f.resolved, spec, opt)
			if childIsFractional(f.unitOptions, spec) {
				options = withFractionalOptions(options, f.resolved)
			}
		case NumericUnitStyle, TwoDigitUnitStyle:
			options = numericNumberOptions(f.resolved, opt)
			if index == secondsIndex {
				options = withFractionalOptions(options, f.resolved)
			}
		default:
			return
		}
		formatter, err := numberformat.New(locale.List{f.resolved.Locale}, options)
		if err != nil {
			panic(fmt.Sprintf("durationformat: construct unit formatter for %s: %v", spec.formatUnit, err))
		}
		f.unitFormatters[index] = formatter
	})
	return f.unitFormatters[index]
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
