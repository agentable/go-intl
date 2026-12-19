package relativetimeformat

import (
	"fmt"
	"math"
	"sync"

	cldrrelativetime "github.com/agentable/go-intl/internal/cldr/relativetime"
	"github.com/agentable/go-intl/internal/decimal"
	"github.com/agentable/go-intl/internal/ecma402"
	"github.com/agentable/go-intl/numberformat"
	"github.com/agentable/go-intl/pluralrules"
)

type Part struct {
	Type  PartType `json:"type"`
	Value string   `json:"value"`
	Unit  Unit     `json:"unit,omitempty"`
}

func (f *RelativeTimeFormat) Format(value Value, unit Unit) (string, error) {
	selected, err := f.selectPattern(value, unit)
	if err != nil || selected.literal != "" {
		return selected.literal, err
	}
	number := f.number.Format(value.magnitude())
	var scratch [64]byte
	out := scratch[:0]
	for _, part := range selected.pattern {
		if part.Type == ecma402.PatternPartPlaceholder0 {
			out = append(out, number...)
		} else {
			out = append(out, part.Value...)
		}
	}
	return string(out), nil
}

func (f *RelativeTimeFormat) FormatToParts(value Value, unit Unit) ([]Part, error) {
	selected, err := f.selectPattern(value, unit)
	if err != nil {
		return nil, err
	}
	if selected.literal != "" {
		return []Part{{Type: PartLiteral, Value: selected.literal}}, nil
	}
	return patternParts(selected.pattern, selected.unit, f.number.FormatToParts(value.magnitude())), nil
}

type selectedPattern struct {
	pattern ecma402.Pattern
	unit    Unit
	literal string
}

func (f *RelativeTimeFormat) selectPattern(value Value, unit Unit) (selectedPattern, error) {
	if math.IsNaN(value.number) || math.IsInf(value.number, 0) {
		return selectedPattern{}, ecma402.InvalidFiniteNumericValueError(
			owner, "value", fmt.Sprint(value.number), f.resolved.Locale.String(), decimal.ErrInvalidDecimal,
		)
	}
	resolvedUnit, idx, ok := singularUnit(unit)
	if !ok {
		return selectedPattern{}, invalidUnit(unit, f.resolved.Locale.String())
	}
	field := &f.fields[idx]
	if f.resolved.Numeric == NumericAuto {
		if literal := value.literal(field.literals); literal != "" {
			return selectedPattern{literal: literal}, nil
		}
	}
	category := f.plural.Select(value.pluralValue())
	pattern := field.future[category]
	if value.sign < 0 {
		pattern = field.past[category]
	}
	if len(pattern) == 1 && pattern[0].Type == ecma402.PatternPartLiteral {
		return selectedPattern{literal: pattern[0].Value}, nil
	}
	return selectedPattern{pattern: pattern, unit: resolvedUnit}, nil
}

type compiledField struct {
	future   patternSet
	past     patternSet
	literals map[string]string
}

const patternCategoryCount = int(pluralrules.Other) + 1

type patternSet [patternCategoryCount]ecma402.Pattern

var fallbackCategories = [...]pluralrules.Category{
	pluralrules.Zero,
	pluralrules.One,
	pluralrules.Two,
	pluralrules.Few,
	pluralrules.Many,
}

type compiledFieldsKey struct {
	loc   cldrrelativetime.Locale
	style Style
}

var compiledFieldsCache sync.Map // map[compiledFieldsKey]*[len(units)]compiledField

func cachedCompiledFields(loc cldrrelativetime.Locale, style Style) (*[len(units)]compiledField, error) {
	key := compiledFieldsKey{loc: loc, style: style}
	if cached, ok := compiledFieldsCache.Load(key); ok {
		return cached.(*[len(units)]compiledField), nil
	}
	compiled, err := compileFieldsForLocale(loc, style)
	if err != nil {
		return nil, err
	}
	ptr := &compiled
	actual, _ := compiledFieldsCache.LoadOrStore(key, ptr)
	return actual.(*[len(units)]compiledField), nil
}

func compileFieldsForLocale(loc cldrrelativetime.Locale, style Style) ([len(units)]compiledField, error) {
	var out [len(units)]compiledField
	for i, unit := range units {
		field, ok := cldrrelativetime.FieldFor(loc, string(unit), string(style))
		if !ok {
			return out, fmt.Errorf("relativetimeformat: CLDR relative-time unit %s style %s missing after long fallback", unit, style)
		}
		compiled, err := compileField(field)
		if err != nil {
			return out, fmt.Errorf("relativetimeformat: CLDR relative-time unit %s style %s: %w", unit, style, err)
		}
		out[i] = compiled
	}
	return out, nil
}

func compileFields(raw cldrrelativetime.RelativeTimeFields, style Style) ([len(units)]compiledField, error) {
	var out [len(units)]compiledField
	for i, unit := range units {
		field, ok := selectField(raw, unit, style)
		if !ok {
			return out, fmt.Errorf("relativetimeformat: CLDR relative-time unit %s style %s missing after long fallback", unit, style)
		}
		compiled, err := compileField(field)
		if err != nil {
			return out, fmt.Errorf("relativetimeformat: CLDR relative-time unit %s style %s: %w", unit, style, err)
		}
		out[i] = compiled
	}
	return out, nil
}

var units = [...]Unit{Second, Minute, Hour, Day, Week, Month, Quarter, Year}

const expectedUnit = `one of "second", "minute", "hour", "day", "week", "month", "quarter", "year", or their plural forms`

func selectField(fields cldrrelativetime.RelativeTimeFields, unit Unit, style Style) (cldrrelativetime.RelativeTimeField, bool) {
	styles := fields[string(unit)]
	if field, ok := styles[string(style)]; ok {
		return field, true
	}
	field, ok := styles[string(LongStyle)]
	return field, ok
}

func compileField(field cldrrelativetime.RelativeTimeField) (compiledField, error) {
	future, err := compilePatternSet(field.Future)
	if err != nil {
		return compiledField{}, fmt.Errorf("future: %w", err)
	}
	past, err := compilePatternSet(field.Past)
	if err != nil {
		return compiledField{}, fmt.Errorf("past: %w", err)
	}
	return compiledField{
		future:   future,
		past:     past,
		literals: field.Relative,
	}, nil
}

func compilePatternSet(patterns map[string]string) (patternSet, error) {
	text := patterns[pluralrules.Other.String()]
	if text == "" {
		return patternSet{}, fmt.Errorf("missing CLDR other pattern")
	}
	other, err := compilePattern(text)
	if err != nil {
		return patternSet{}, err
	}
	var out patternSet
	out[pluralrules.Other] = other
	for _, category := range fallbackCategories {
		text := patterns[category.String()]
		if text == "" {
			out[category] = other
			continue
		}
		pattern, err := compilePattern(text)
		if err != nil {
			return patternSet{}, err
		}
		out[category] = pattern
	}
	return out, nil
}

func compilePattern(pattern string) (ecma402.Pattern, error) {
	parts, err := ecma402.PartitionPattern(pattern)
	if err != nil {
		return nil, fmt.Errorf("relativetimeformat: malformed CLDR pattern: %w", err)
	}
	return parts, nil
}

func patternParts(pattern ecma402.Pattern, unit Unit, numberParts []numberformat.Part) []Part {
	partCount := 0
	for _, part := range pattern {
		switch part.Type {
		case ecma402.PatternPartLiteral:
			partCount++
		case ecma402.PatternPartPlaceholder0:
			partCount += len(numberParts)
		}
	}
	out := make([]Part, partCount)
	index := 0
	for _, part := range pattern {
		switch part.Type {
		case ecma402.PatternPartLiteral:
			out[index] = Part{Type: PartLiteral, Value: part.Value}
			index++
		case ecma402.PatternPartPlaceholder0:
			for _, numberPart := range numberParts {
				out[index] = Part{
					Type:  PartType(numberPart.Type),
					Value: numberPart.Value,
					Unit:  unit,
				}
				index++
			}
		}
	}
	return out
}

func singularUnit(unit Unit) (Unit, int, bool) {
	switch unit {
	case Second, Unit("seconds"):
		return Second, 0, true
	case Minute, Unit("minutes"):
		return Minute, 1, true
	case Hour, Unit("hours"):
		return Hour, 2, true
	case Day, Unit("days"):
		return Day, 3, true
	case Week, Unit("weeks"):
		return Week, 4, true
	case Month, Unit("months"):
		return Month, 5, true
	case Quarter, Unit("quarters"):
		return Quarter, 6, true
	case Year, Unit("years"):
		return Year, 7, true
	}
	return "", 0, false
}

func invalidUnit(unit Unit, loc string) error {
	return invalidValue("unit", string(unit), expectedUnit, loc)
}

func invalidValue(name, value, expected, loc string) error {
	return ecma402.InvalidValueErrorExpected(owner, name, value, loc, expected, nil)
}
