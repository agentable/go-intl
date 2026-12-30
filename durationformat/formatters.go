package durationformat

import (
	"fmt"
	"slices"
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

type durationUnitPattern struct {
	prefix, suffix string
	// Byte offsets separate the unit text from whitespace next to the number.
	prefixUnitEnd   int
	suffixUnitStart int
	partCount       int
	omitNumber      bool
}

type durationUnitFormatter struct {
	digitOptions ecma402nf.ResolvedDigitOptions
	patterns     *[pluralCategoryCount]durationUnitPattern // nil for numeric clock fields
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
			if childIsFractional(f.unitOptions, spec) {
				digits = fractionalDigitOptions(digits, f.resolved)
			}
			uf.patterns = compileDurationUnitPatterns(f.unitLoc, spec.formatUnit, string(publicUnitStyle(opt.style)))
		case NumericUnitStyle, TwoDigitUnitStyle:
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

func (f *DurationFormat) formatUnitNumber(buf []byte, index unitIndex, d decimal.Decimal) ([]byte, ecma402nf.DigitGrouping, *durationUnitPattern) {
	uf := f.unitSpec(index)
	formatted, _ := ecma402nf.FormatNumericAppend(buf, d, uf.digitOptions)
	if uf.patterns == nil {
		return formatted, ecma402nf.DigitGrouping{}, nil
	}
	unsigned := formatted
	if len(unsigned) > 0 && unsigned[0] == '-' {
		unsigned = unsigned[1:]
	}
	cat := f.cardinalRule(pluralop.GetBytesOperands(unsigned, 0))
	return formatted, f.grouping, &uf.patterns[cat]
}

func (f *DurationFormat) appendUnitDecimal(dst []byte, index unitIndex, d decimal.Decimal) []byte {
	var numBuf [64]byte
	formatted, grouping, pat := f.formatUnitNumber(numBuf[:0], index, d)
	if pat == nil {
		return ecma402nf.AppendGroupedNumber(dst, formatted, grouping, f.symbols, f.digits)
	}
	dst = append(dst, pat.prefix...)
	if !pat.omitNumber {
		dst = ecma402nf.AppendGroupedNumber(dst, formatted, grouping, f.symbols, f.digits)
	} else if d.Negative() {
		dst = append(dst, f.symbols.Minus...)
	}
	return append(dst, pat.suffix...)
}

func (f *DurationFormat) appendUnitDecimalParts(out []Part, index unitIndex, d decimal.Decimal) []Part {
	unit := durationUnitSpecs[index].formatUnit
	var numBuf [64]byte
	formatted, grouping, pat := f.formatUnitNumber(numBuf[:0], index, d)
	var npBuf [16]ecma402nf.Part
	numParts := ecma402nf.AppendDecimalParts(npBuf[:0], formatted, grouping, f.symbols, f.digits)
	if pat != nil {
		if pat.omitNumber {
			// The first integer follows the localized sign and any bidi literals.
			for i, part := range numParts {
				if part.Type == string(PartInteger) {
					numParts = numParts[:i]
					break
				}
			}
		}
		out = slices.Grow(out, pat.partCount+len(numParts))
		if pat.prefixUnitEnd > 0 {
			out = append(out, Part{Type: PartUnit, Value: pat.prefix[:pat.prefixUnitEnd], Unit: unit})
		}
		if pat.prefixUnitEnd < len(pat.prefix) {
			out = append(out, Part{Type: PartLiteral, Value: pat.prefix[pat.prefixUnitEnd:], Unit: unit})
		}
	}
	for _, p := range numParts {
		out = append(out, Part{Type: PartType(p.Type), Value: p.Value, Unit: unit})
	}
	if pat != nil {
		if pat.suffixUnitStart > 0 {
			out = append(out, Part{Type: PartLiteral, Value: pat.suffix[:pat.suffixUnitStart], Unit: unit})
		}
		if pat.suffixUnitStart < len(pat.suffix) {
			out = append(out, Part{Type: PartUnit, Value: pat.suffix[pat.suffixUnitStart:], Unit: unit})
		}
	}
	return out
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

func compileDurationUnitPatterns(loc cldrlocale.Locale, unit Unit, width string) *[pluralCategoryCount]durationUnitPattern {
	unitStr := string(unit)
	other := cldrunit.UnitPattern(loc, unitStr, width, "other")
	if other == "" {
		other = "{0} " + unitStr
	}
	out := new([pluralCategoryCount]durationUnitPattern)
	out[pluralop.Other] = compileDurationUnitPattern(other)
	for category := range pluralop.Other {
		pattern := cldrunit.UnitPattern(loc, unitStr, width, category.String())
		if pattern == "" || pattern == other {
			out[category] = out[pluralop.Other]
			continue
		}
		out[category] = compileDurationUnitPattern(pattern)
	}
	return out
}

func compileDurationUnitPattern(pattern string) durationUnitPattern {
	before, after, ok := strings.Cut(pattern, "{0}")
	if !ok {
		return durationUnitPattern{suffix: pattern, partCount: 1, omitNumber: true}
	}
	p := durationUnitPattern{
		prefix:          before,
		suffix:          after,
		prefixUnitEnd:   len(strings.TrimRightFunc(before, unicode.IsSpace)),
		suffixUnitStart: len(after) - len(strings.TrimLeftFunc(after, unicode.IsSpace)),
	}
	for _, text := range [...]string{
		before[:p.prefixUnitEnd], before[p.prefixUnitEnd:],
		after[:p.suffixUnitStart], after[p.suffixUnitStart:],
	} {
		if text != "" {
			p.partCount++
		}
	}
	return p
}
