package relativetimeformat

import (
	"fmt"
	"strings"

	cldrrelativetime "github.com/agentable/go-intl/internal/cldr/relativetime"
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
	parts, err := f.FormatToParts(value, unit)
	if err != nil {
		return "", err
	}
	if len(parts) == 1 {
		return parts[0].Value, nil
	}
	size := 0
	for _, part := range parts {
		size += len(part.Value)
	}
	var text strings.Builder
	text.Grow(size)
	for _, part := range parts {
		text.WriteString(part.Value)
	}
	return text.String(), nil
}

func (f *RelativeTimeFormat) FormatToParts(value Value, unit Unit) ([]Part, error) {
	if value.invalidErr != nil {
		return nil, invalidNumber(value.errValue, f.resolved.Locale.String(), value.invalidErr)
	}
	resolvedUnit, ok := singularUnit(unit)
	if !ok {
		return nil, invalidUnit(unit, f.resolved.Locale.String())
	}
	field, ok := f.fields[resolvedUnit]
	if !ok {
		return nil, invalidUnit(unit, f.resolved.Locale.String())
	}
	if f.resolved.Numeric == NumericAuto {
		if literal := field.literals[value.literalKey()]; literal != "" {
			return []Part{{Type: PartLiteral, Value: literal}}, nil
		}
	}
	category := f.plural.Select(value.pluralValue())
	patterns := field.future
	if value.isPast() {
		patterns = field.past
	}
	return patternParts(patterns.pattern(category), resolvedUnit, f.number.FormatToParts(value.magnitude())), nil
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

func compileFields(raw cldrrelativetime.RelativeTimeFields, style Style) (map[Unit]compiledField, error) {
	out := make(map[Unit]compiledField, len(units))
	for _, unit := range units {
		field, ok := selectField(raw, unit, style)
		if !ok {
			return nil, fmt.Errorf("relativetimeformat: CLDR relative-time unit %s style %s missing after long fallback", unit, style)
		}
		compiled, err := compileField(field)
		if err != nil {
			return nil, fmt.Errorf("relativetimeformat: CLDR relative-time unit %s style %s: %w", unit, style, err)
		}
		out[unit] = compiled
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

func (p patternSet) pattern(category pluralrules.Category) ecma402.Pattern {
	// category is always in 0..Other and the set is sized Other+1, so the index
	// is always valid.
	return p[category]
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

func singularUnit(unit Unit) (Unit, bool) {
	switch unit {
	case Second, Unit("seconds"):
		return Second, true
	case Minute, Unit("minutes"):
		return Minute, true
	case Hour, Unit("hours"):
		return Hour, true
	case Day, Unit("days"):
		return Day, true
	case Week, Unit("weeks"):
		return Week, true
	case Month, Unit("months"):
		return Month, true
	case Quarter, Unit("quarters"):
		return Quarter, true
	case Year, Unit("years"):
		return Year, true
	}
	return "", false
}

func invalidUnit(unit Unit, loc string) error {
	return invalidValue("unit", string(unit), expectedUnit, loc)
}

func invalidNumber(value, loc string, err error) error {
	return ecma402.InvalidFiniteNumericValueError(owner, "value", value, loc, err)
}

func invalidValue(name, value, expected, loc string) error {
	return ecma402.InvalidValueErrorExpected(owner, name, value, loc, expected, nil)
}
