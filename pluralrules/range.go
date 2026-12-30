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
		if a, ok := integerMagnitude(startInput); ok {
			if b, ok := integerMagnitude(endInput); ok {
				category := selectUnsignedInteger(a, f.rule)
				if a == b {
					return category, nil
				}
				return f.selectRangeCategories(category, selectUnsignedInteger(b, f.rule)), nil
			}
		}
	}
	startDecimal := startInput.Decimal()
	endDecimal := endInput.Decimal()
	if err := ecma402nf.ValidateRange(pluralRulesOwner, f.resolved.Locale.String(), startDecimal, endDecimal); err != nil {
		return Other, err
	}
	if len(f.resolved.PluralCategories) == 1 && f.selectRangeCategories(Other, Other) == Other {
		return Other, nil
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
