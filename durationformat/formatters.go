package durationformat

import (
	"fmt"
	"strings"
	"unicode"

	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	cldrunit "github.com/agentable/go-intl/internal/cldr/unit"
	"github.com/agentable/go-intl/internal/decimal"
	ecma402nf "github.com/agentable/go-intl/internal/ecma402/numberformat"
	pluralop "github.com/agentable/go-intl/internal/plural"
	"github.com/agentable/go-intl/listformat"
	"github.com/agentable/go-intl/locale"
)

const pluralCategoryCount = int(pluralop.Other) + 1

var allPluralCategories = [...]pluralop.Category{
	pluralop.Zero,
	pluralop.One,
	pluralop.Two,
	pluralop.Few,
	pluralop.Many,
	pluralop.Other,
}

type durationUnitPattern struct {
	prefix     []Part
	suffix     []Part
	prefixText string
	suffixText string
	omitNumber bool
}

type durationUnitFormatter struct {
	digitOptions ecma402nf.ResolvedDigitOptions
	useGrouping  bool
	isUnitStyle  bool
	patterns     [pluralCategoryCount]durationUnitPattern
}

func (f *DurationFormat) buildFormatters() error {
	locales := locale.List{f.resolved.Locale}

	listStyle := listformat.Style(f.resolved.Style)
	if f.resolved.Style == DigitalStyle {
		listStyle = listformat.ShortStyle
	}
	list, err := listformat.NewForLocales(locales, listformat.Options{
		Type:  listformat.Unit,
		Style: listStyle,
	})
	if err != nil {
		return fmt.Errorf("durationformat: construct list formatter: %w", err)
	}
	f.listFormatter = list
	return nil
}

func (f *DurationFormat) unitSpec(index unitIndex) *durationUnitFormatter {
	f.unitOnce[index].Do(func() {
		spec := durationUnitSpecs[index]
		opt := f.unitOptions[index]
		digits := ecma402nf.DefaultDecimalOptions()
		var uf durationUnitFormatter
		switch opt.style {
		case LongUnitStyle, ShortUnitStyle, NarrowUnitStyle:
			uf.useGrouping = true
			uf.isUnitStyle = true
			if childIsFractional(f.unitOptions, spec) {
				digits = fractionalDigitOptions(digits, f.resolved)
			}
			uf.patterns = compileDurationUnitPatterns(f.unitLoc, spec.formatUnit, string(publicUnitStyle(opt.style)))
		case NumericUnitStyle, TwoDigitUnitStyle:
			uf.useGrouping = false
			if opt.style == TwoDigitUnitStyle {
				digits.MinimumIntegerDigits = 2
			}
			if index == secondsIndex {
				digits = fractionalDigitOptions(digits, f.resolved)
			}
		default:
			return
		}
		uf.digitOptions = digits
		f.unitSpecs[index] = uf
	})
	return &f.unitSpecs[index]
}

func (f *DurationFormat) appendUnitDecimal(dst []byte, index unitIndex, d decimal.Decimal) []byte {
	uf := f.unitSpec(index)
	var numBuf [64]byte
	formatted, _ := ecma402nf.FormatNumericAppend(numBuf[:0], d, uf.digitOptions)
	grouping := ecma402nf.DigitGrouping{}
	if uf.useGrouping {
		grouping = f.grouping
	}
	if !uf.isUnitStyle {
		return ecma402nf.AppendGroupedNumber(dst, formatted, grouping, f.symbols, f.digits)
	}
	unsigned := formatted
	if len(unsigned) > 0 && unsigned[0] == '-' {
		unsigned = unsigned[1:]
	}
	cat := f.cardinalRule(pluralop.GetBytesOperands(unsigned, 0))
	pat := uf.patterns[cat]
	dst = append(dst, pat.prefixText...)
	if !pat.omitNumber {
		dst = ecma402nf.AppendGroupedNumber(dst, formatted, grouping, f.symbols, f.digits)
	} else if d.Negative() {
		dst = append(dst, f.symbols.Minus...)
	}
	return append(dst, pat.suffixText...)
}

func (f *DurationFormat) unitDecimalParts(index unitIndex, d decimal.Decimal) []Part {
	uf := f.unitSpec(index)
	unit := durationUnitSpecs[index].formatUnit
	var numBuf [64]byte
	formatted, _ := ecma402nf.FormatNumericAppend(numBuf[:0], d, uf.digitOptions)
	grouping := ecma402nf.DigitGrouping{}
	if uf.useGrouping {
		grouping = f.grouping
	}
	var npBuf [16]ecma402nf.Part
	numParts := ecma402nf.AppendDecimalParts(npBuf[:0], formatted, grouping, f.symbols, f.digits)
	if !uf.isUnitStyle {
		out := make([]Part, len(numParts))
		for i, p := range numParts {
			out[i] = Part{Type: PartType(p.Type), Value: p.Value, Unit: unit}
		}
		return out
	}
	unsigned := formatted
	if len(unsigned) > 0 && unsigned[0] == '-' {
		unsigned = unsigned[1:]
	}
	cat := f.cardinalRule(pluralop.GetBytesOperands(unsigned, 0))
	pat := uf.patterns[cat]
	if pat.omitNumber {
		// The first integer follows the localized sign and any bidi literals.
		for i, part := range numParts {
			if part.Type == string(PartInteger) {
				numParts = numParts[:i]
				break
			}
		}
	}
	out := make([]Part, 0, len(pat.prefix)+len(numParts)+len(pat.suffix))
	out = append(out, pat.prefix...)
	for _, p := range numParts {
		out = append(out, Part{Type: PartType(p.Type), Value: p.Value, Unit: unit})
	}
	return append(out, pat.suffix...)
}

func fractionalDigitOptions(digits ecma402nf.ResolvedDigitOptions, resolved ResolvedOptions) ecma402nf.ResolvedDigitOptions {
	minFrac, maxFrac := 0, 9
	if resolved.FractionalDigits != nil {
		minFrac = *resolved.FractionalDigits
		maxFrac = *resolved.FractionalDigits
	}
	digits.MinimumFractionDigits = minFrac
	digits.MaximumFractionDigits = maxFrac
	digits.RoundingMode = decimal.RoundTrunc
	return digits
}

func compileDurationUnitPatterns(loc cldrlocale.Locale, unit Unit, width string) [pluralCategoryCount]durationUnitPattern {
	unitStr := string(unit)
	other := cldrunit.UnitPattern(loc, unitStr, width, "other")
	if other == "" {
		other = "{0} " + unitStr
	}
	var out [pluralCategoryCount]durationUnitPattern
	for _, category := range allPluralCategories {
		pattern := cldrunit.UnitPattern(loc, unitStr, width, category.String())
		if pattern == "" {
			pattern = other
		}
		out[category] = compileDurationUnitPattern(pattern, unit)
	}
	return out
}

func compileDurationUnitPattern(pattern string, unit Unit) durationUnitPattern {
	before, after, ok := strings.Cut(pattern, "{0}")
	if !ok {
		return durationUnitPattern{
			suffix:     []Part{{Type: PartUnit, Value: pattern, Unit: unit}},
			suffixText: pattern,
			omitNumber: true,
		}
	}
	var prefix []Part
	if before != "" {
		unitText := strings.TrimRightFunc(before, unicode.IsSpace)
		if unitText != "" {
			prefix = append(prefix, Part{Type: PartUnit, Value: unitText, Unit: unit})
		}
		if spaces := before[len(unitText):]; spaces != "" {
			prefix = append(prefix, Part{Type: PartLiteral, Value: spaces, Unit: unit})
		}
	}
	var suffix []Part
	if after != "" {
		unitText := strings.TrimLeftFunc(after, unicode.IsSpace)
		if spaces := after[:len(after)-len(unitText)]; spaces != "" {
			suffix = append(suffix, Part{Type: PartLiteral, Value: spaces, Unit: unit})
		}
		if unitText != "" {
			suffix = append(suffix, Part{Type: PartUnit, Value: unitText, Unit: unit})
		}
	}
	return durationUnitPattern{
		prefix:     prefix,
		suffix:     suffix,
		prefixText: before,
		suffixText: after,
	}
}
