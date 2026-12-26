package pluralrules

import (
	"bytes"

	pubdecimal "github.com/agentable/go-intl/decimal"
	"github.com/agentable/go-intl/internal/cldr/plural"
	"github.com/agentable/go-intl/internal/decimal"
	"github.com/agentable/go-intl/internal/ecma402"
	pluralop "github.com/agentable/go-intl/internal/plural"
)

// SelectRange returns the plural category for a numeric range.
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
	startDecimal := toInternalDecimal(start)
	endDecimal := toInternalDecimal(end)
	if startDecimal.IsNaN() {
		return Other, invalidRangeValue("start", startDecimal.String(), f.resolved.Locale.String(), decimal.ErrInvalidDecimal)
	}
	if endDecimal.IsNaN() {
		return Other, invalidRangeValue("end", endDecimal.String(), f.resolved.Locale.String(), decimal.ErrInvalidDecimal)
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

func invalidRangeValue(name, value, loc string, err error) error {
	return ecma402.InvalidValueErrorExpected(pluralRulesOwner, name, value, loc, "a numeric value other than NaN", err)
}
