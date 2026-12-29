package pluralrules

import (
	"bytes"

	pubdecimal "github.com/agentable/go-intl/decimal"
	"github.com/agentable/go-intl/internal/cldr/plural"
	"github.com/agentable/go-intl/internal/decimal"
	ecma402nf "github.com/agentable/go-intl/internal/ecma402/numberformat"
	pluralop "github.com/agentable/go-intl/internal/plural"
)

// SelectRange uses the endpoints in the supplied order. Equal magnitudes
// after rounding use the start category. Compact ranges require both the
// rounded mantissas and their exponents to match.
// A NaN endpoint returns [Other] and an intl.ErrInvalidValue error naming
// the first invalid endpoint, "start" or "end".
func (f *PluralRules) SelectRange(start, end pubdecimal.Value) (Category, error) {
	startInput, endInput := decimal.Input(start), decimal.Input(end)
	if f.integerOperands {
		if si, ok1 := startInput.Int64(); ok1 {
			if ei, ok2 := endInput.Int64(); ok2 {
				startCategory := selectInteger(si, f.rule)
				if decimal.Int64Magnitude(si) == decimal.Int64Magnitude(ei) {
					return startCategory, nil
				}
				return f.selectRangeCategories(startCategory, selectInteger(ei, f.rule)), nil
			}
		}
		if su, ok1 := startInput.Uint64(); ok1 {
			if eu, ok2 := endInput.Uint64(); ok2 {
				startCategory := selectUnsignedInteger(su, f.rule)
				if su == eu {
					return startCategory, nil
				}
				return f.selectRangeCategories(startCategory, selectUnsignedInteger(eu, f.rule)), nil
			}
		}
	}
	startDecimal := startInput.Decimal()
	endDecimal := endInput.Decimal()
	if err := ecma402nf.ValidateRange(pluralRulesOwner, f.resolved.Locale.String(), startDecimal, endDecimal); err != nil {
		return Other, err
	}
	var startBuf, endBuf [64]byte
	startFormatted, startExponent, startCategory := f.resolveDecimalAppend(startBuf[:0], startDecimal)
	endFormatted, endExponent, endCategory := f.resolveDecimalAppend(endBuf[:0], endDecimal)
	if bytes.Equal(startFormatted, endFormatted) && (f.resolved.Notation != CompactNotation || startExponent == endExponent) {
		return startCategory, nil
	}
	return f.selectRangeCategories(startCategory, endCategory), nil
}

func (f *PluralRules) selectRangeCategories(startCategory, endCategory Category) Category {
	return Category(plural.ResolveRange(
		f.dataLocale,
		pluralop.Category(startCategory),
		pluralop.Category(endCategory),
	))
}
