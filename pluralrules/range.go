package pluralrules

import (
	"bytes"

	pubdecimal "github.com/agentable/go-intl/decimal"
	"github.com/agentable/go-intl/internal/cldr/plural"
	"github.com/agentable/go-intl/internal/decimal"
	ecma402nf "github.com/agentable/go-intl/internal/ecma402/numberformat"
	pluralop "github.com/agentable/go-intl/internal/plural"
)

// SelectRange returns the plural category for a numeric range. A NaN endpoint
// returns [Other] and an intl.ErrInvalidValue error naming the first invalid
// endpoint, "start" or "end".
func (f *PluralRules) SelectRange(start, end pubdecimal.Value) (Category, error) {
	if f.integerOperands {
		if si, ok1 := start.Int64(); ok1 {
			if ei, ok2 := end.Int64(); ok2 {
				startCategory := selectInteger(si, f.rule)
				if decimal.Int64Magnitude(si) == decimal.Int64Magnitude(ei) {
					return startCategory, nil
				}
				return f.selectRangeCategories(startCategory, selectInteger(ei, f.rule)), nil
			}
		}
		if su, ok1 := start.Uint64(); ok1 {
			if eu, ok2 := end.Uint64(); ok2 {
				startCategory := selectUnsignedInteger(su, f.rule)
				if su == eu {
					return startCategory, nil
				}
				return f.selectRangeCategories(startCategory, selectUnsignedInteger(eu, f.rule)), nil
			}
		}
	}
	startDecimal := decimal.Input(start).Decimal()
	endDecimal := decimal.Input(end).Decimal()
	if err := ecma402nf.ValidateRange(pluralRulesOwner, f.resolved.Locale.String(), startDecimal, endDecimal); err != nil {
		return Other, err
	}
	var startBuf, endBuf [64]byte
	startFormatted, startCategory := f.resolveDecimalAppend(startBuf[:0], startDecimal)
	endFormatted, endCategory := f.resolveDecimalAppend(endBuf[:0], endDecimal)
	if bytes.Equal(startFormatted, endFormatted) {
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
