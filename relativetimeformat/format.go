package relativetimeformat

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"

	cldrrelativetime "github.com/agentable/go-intl/internal/cldr/relativetime"
	"github.com/agentable/go-intl/internal/decimal"
	"github.com/agentable/go-intl/internal/ecma402"
	ecma402nf "github.com/agentable/go-intl/internal/ecma402/numberformat"
	"github.com/agentable/go-intl/internal/pattern"
	pluralop "github.com/agentable/go-intl/internal/plural"
)

// Part is one literal or formatted-number segment of a relative time result.
type Part struct {
	Type  PartType `json:"type"`
	Value string   `json:"value"`
	Unit  Unit     `json:"unit,omitempty"`
}

// AppendFormat appends the relative time to dst. If value is non-finite or
// unit is invalid, it returns dst unchanged and an error.
func (f *RelativeTimeFormat) AppendFormat(dst []byte, value float64, unit Unit) ([]byte, error) {
	var numBuf [64]byte
	selected, formatted, err := f.selectPatternAppend(numBuf[:0], value, unit)
	if err != nil {
		return dst, err
	}
	if selected.literal != "" {
		return append(dst, selected.literal...), nil
	}
	return f.appendPattern(dst, selected.pattern, formatted), nil
}

func (f *RelativeTimeFormat) appendPattern(dst []byte, pat pattern.Pattern, formatted []byte) []byte {
	for _, part := range pat {
		if part.Type == "0" {
			dst = ecma402nf.AppendGroupedNumber(dst, formatted, f.grouping, f.symbols, f.digits)
		} else {
			dst = append(dst, part.Value...)
		}
	}
	return dst
}

// Format expresses a finite value in the given unit. Numeric output uses
// the past for negative zero and the future for positive zero. [NumericAuto]
// looks up the same locale literal for both zeros.
func (f *RelativeTimeFormat) Format(value float64, unit Unit) (string, error) {
	var numBuf [64]byte
	selected, formatted, err := f.selectPatternAppend(numBuf[:0], value, unit)
	if err != nil {
		return "", err
	}
	if selected.literal != "" {
		return selected.literal, nil
	}
	var scratch [64]byte
	return string(f.appendPattern(scratch[:0], selected.pattern, formatted)), nil
}

// FormatToParts sets Unit to the singular unit on every part of the embedded
// number. Surrounding text and standalone expressions such as "yesterday"
// leave Unit empty.
func (f *RelativeTimeFormat) FormatToParts(value float64, unit Unit) ([]Part, error) {
	var numBuf [64]byte
	selected, formatted, err := f.selectPatternAppend(numBuf[:0], value, unit)
	if err != nil {
		return nil, err
	}
	if selected.literal != "" {
		return []Part{{Type: PartLiteral, Value: selected.literal}}, nil
	}
	var npBuf [16]ecma402nf.Part
	numberParts := ecma402nf.AppendDecimalParts(npBuf[:0], formatted, f.grouping, f.symbols, f.digits)
	return patternParts(selected.pattern, selected.unit, numberParts), nil
}

type selectedPattern struct {
	pattern pattern.Pattern
	unit    Unit
	literal string
}

func (f *RelativeTimeFormat) selectPatternAppend(dst []byte, value float64, unit Unit) (selectedPattern, []byte, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return selectedPattern{}, nil, ecma402.InvalidValueErrorExpected(
			owner, "value", fmt.Sprint(value), f.resolved.Locale.String(), "a finite number", decimal.ErrInvalidDecimal,
		)
	}
	resolvedUnit, idx, ok := singularUnit(unit)
	if !ok {
		return selectedPattern{}, nil, invalidUnit(unit, f.resolved.Locale.String())
	}
	field := &f.fields[idx]
	if f.resolved.Numeric == NumericAuto {
		if literal := lookupLiteral(value, field.literals, field.hasExtraLiterals); literal != "" {
			return selectedPattern{literal: literal}, nil, nil
		}
	}
	absVal := math.Abs(value)
	var formatted []byte
	var category pluralop.Category
	if absVal < float64(1<<53) && math.Trunc(absVal) == absVal {
		n := uint64(absVal)
		formatted = decimal.FromUint64(n).AppendUnsigned(dst, 1, 0, false)
		category = f.cardinalRule(pluralop.GetUnsignedIntegerOperands(n))
	} else {
		formatted, _ = ecma402nf.FormatNumericAppend(dst, decimal.FromFloat64(absVal), f.digitOptions)
		category = f.cardinalRule(pluralop.GetBytesOperands(formatted, 0))
	}
	pat := field.future[category]
	if math.Signbit(value) {
		pat = field.past[category]
	}
	if len(pat) == 1 && pat[0].Type == pattern.Literal {
		return selectedPattern{literal: pat[0].Value}, nil, nil
	}
	return selectedPattern{pattern: pat, unit: resolvedUnit}, formatted, nil
}

func lookupLiteral(value float64, literals map[string]string, hasExtraLiterals bool) string {
	// ECMAScript Number::toString collapses both signed zeros to "0".
	switch value {
	case 0:
		return literals["0"]
	case 1:
		return literals["1"]
	case -1:
		return literals["-1"]
	case 2:
		return literals["2"]
	case -2:
		return literals["-2"]
	}
	if !hasExtraLiterals {
		return ""
	}
	var buf [32]byte
	key := strconv.AppendFloat(buf[:0], value, 'f', -1, 64)
	return literals[string(key)]
}

type compiledField struct {
	future           patternSet
	past             patternSet
	literals         map[string]string
	hasExtraLiterals bool
}

const patternCategoryCount = int(pluralop.Other) + 1

type patternSet [patternCategoryCount]pattern.Pattern

var fallbackCategories = [...]pluralop.Category{
	pluralop.Zero,
	pluralop.One,
	pluralop.Two,
	pluralop.Few,
	pluralop.Many,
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
	// The cached style may be a substring of a much larger request.
	key.style = Style(strings.Clone(string(style)))
	actual, _ := compiledFieldsCache.LoadOrStore(key, &compiled)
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

var units = [...]Unit{Second, Minute, Hour, Day, Week, Month, Quarter, Year}

const expectedUnit = `one of "second", "minute", "hour", "day", "week", "month", "quarter", "year", or their plural forms`

func compileField(field cldrrelativetime.RelativeTimeField) (compiledField, error) {
	future, err := compilePatternSet(field.Future)
	if err != nil {
		return compiledField{}, fmt.Errorf("future: %w", err)
	}
	past, err := compilePatternSet(field.Past)
	if err != nil {
		return compiledField{}, fmt.Errorf("past: %w", err)
	}
	hasExtra := false
	for k := range field.Relative {
		switch k {
		case "0", "1", "-1", "2", "-2":
		default:
			hasExtra = true
		}
	}
	return compiledField{
		future:           future,
		past:             past,
		literals:         field.Relative,
		hasExtraLiterals: hasExtra,
	}, nil
}

func compilePatternSet(patterns map[string]string) (patternSet, error) {
	otherText := patterns[pluralop.Other.String()]
	if otherText == "" {
		return patternSet{}, fmt.Errorf("missing CLDR other pattern")
	}
	other, err := compilePattern(otherText)
	if err != nil {
		return patternSet{}, err
	}
	var out patternSet
	out[pluralop.Other] = other
	for _, category := range fallbackCategories {
		text := patterns[category.String()]
		if text == "" || text == otherText {
			out[category] = other
			continue
		}
		pat, err := compilePattern(text)
		if err != nil {
			return patternSet{}, err
		}
		out[category] = pat
	}
	return out, nil
}

func compilePattern(text string) (pattern.Pattern, error) {
	parts, err := pattern.Partition(text)
	if err != nil {
		return nil, fmt.Errorf("relativetimeformat: malformed CLDR pattern: %w", err)
	}
	return parts, nil
}

func patternParts(pat pattern.Pattern, unit Unit, numberParts []ecma402nf.Part) []Part {
	partCount := 0
	for _, part := range pat {
		switch part.Type {
		case pattern.Literal:
			partCount++
		case "0":
			partCount += len(numberParts)
		}
	}
	out := make([]Part, partCount)
	index := 0
	for _, part := range pat {
		switch part.Type {
		case pattern.Literal:
			out[index] = Part{Type: PartLiteral, Value: part.Value}
			index++
		case "0":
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
