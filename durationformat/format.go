package durationformat

import (
	"math"
	"math/big"
	"math/bits"
	"strconv"
	"strings"

	"github.com/agentable/go-intl/internal/ecma402"
	"github.com/agentable/go-intl/listformat"
	"github.com/agentable/go-intl/locale"
	"github.com/agentable/go-intl/numberformat"
)

type Duration struct {
	Years        float64 `json:"years"`
	Months       float64 `json:"months"`
	Weeks        float64 `json:"weeks"`
	Days         float64 `json:"days"`
	Hours        float64 `json:"hours"`
	Minutes      float64 `json:"minutes"`
	Seconds      float64 `json:"seconds"`
	Milliseconds float64 `json:"milliseconds"`
	Microseconds float64 `json:"microseconds"`
	Nanoseconds  float64 `json:"nanoseconds"`
}

type Part struct {
	Type  PartType `json:"type"`
	Value string   `json:"value"`
	Unit  Unit     `json:"unit,omitempty"`
}

const maxSafeIntFloat = float64(1 << 53)

type durationRecord struct {
	small    [unitCount]int64
	overflow *[unitCount]big.Int
}

func durationRecordOf(duration Duration, loc locale.Locale) (durationRecord, error) {
	numbers := [unitCount]float64{
		yearsIndex:        duration.Years,
		monthsIndex:       duration.Months,
		weeksIndex:        duration.Weeks,
		daysIndex:         duration.Days,
		hoursIndex:        duration.Hours,
		minutesIndex:      duration.Minutes,
		secondsIndex:      duration.Seconds,
		millisecondsIndex: duration.Milliseconds,
		microsecondsIndex: duration.Microseconds,
		nanosecondsIndex:  duration.Nanoseconds,
	}
	var record durationRecord
	var exact big.Float
	for _, spec := range durationUnitSpecs[:] {
		number := numbers[spec.index]
		if math.IsNaN(number) || math.IsInf(number, 0) || math.Trunc(number) != number {
			return durationRecord{}, invalidValue(spec.unit, durationNumberString(number), expectedDurationIntegerValue, loc)
		}
		if record.overflow == nil && number > -maxSafeIntFloat && number < maxSafeIntFloat {
			record.small[spec.index] = int64(number)
			continue
		}
		if record.overflow == nil {
			record.overflow = new([unitCount]big.Int)
			for i := range spec.index {
				record.overflow[i].SetInt64(record.small[i])
			}
		}
		exact.SetFloat64(number).Int(&record.overflow[spec.index])
	}
	return record, nil
}

func durationNumberString(number float64) string {
	switch {
	case math.IsInf(number, 1):
		return "Infinity"
	case math.IsInf(number, -1):
		return "-Infinity"
	default:
		return strconv.FormatFloat(number, 'g', -1, 64)
	}
}

func (r *durationRecord) signOf(index unitIndex) int {
	if r.overflow == nil {
		v := r.small[index]
		if v < 0 {
			return -1
		}
		if v > 0 {
			return 1
		}
		return 0
	}
	return r.overflow[index].Sign()
}

func (r *durationRecord) integerValue(index unitIndex, negative bool) numberformat.Value {
	if r.overflow == nil {
		v := r.small[index]
		if negative && v == 0 {
			return numberformat.Float(math.Copysign(0, -1))
		}
		if !negative && v < 0 {
			v = -v
		}
		return numberformat.Int(v)
	}
	return integerValue(&r.overflow[index], negative)
}

// Format formats a duration directly without intermediate Part allocations.
func (f *DurationFormat) Format(duration Duration) (string, error) {
	loc := f.resolved.Locale
	values, err := durationRecordOf(duration, loc)
	if err != nil {
		return "", err
	}
	sign, err := validateDuration(&values, loc)
	if err != nil {
		return "", err
	}
	var items [unitCount]string
	count := 0
	for _, spec := range durationUnitSpecs[:] {
		opt := f.unitOptions[spec.index]
		negative := sign < 0 && count == 0
		switch opt.style {
		case NumericUnitStyle, TwoDigitUnitStyle:
			text, ok, err := f.formatNumericUnitsString(&values, spec.index, negative)
			if err != nil {
				return "", err
			}
			if ok {
				items[count] = text
				count++
			}
			return f.formatItemList(items[:count]), nil
		case LongUnitStyle, ShortUnitStyle, NarrowUnitStyle:
			fractional := childIsFractional(f.unitOptions, spec)
			if !durationUnitShownSign(values.signOf(spec.index), opt.display) && !fractional {
				continue
			}
			if fractional {
				text := values.decimalText(spec.index, negative)
				if opt.display == AutoDisplay && (text == "0" || text == "-0") {
					return f.formatItemList(items[:count]), nil
				}
				formatted, err := f.decimalString(spec.index, spec.unit, text)
				if err != nil {
					return "", err
				}
				items[count] = formatted
				count++
				return f.formatItemList(items[:count]), nil
			}
			items[count] = f.unitFormatter(spec.index).Format(values.integerValue(spec.index, negative))
			count++
		case fractionalUnitStyle:
			continue
		}
	}
	return f.formatItemList(items[:count]), nil
}

func (f *DurationFormat) formatItemList(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	default:
		return f.listFormatter.Format(items)
	}
}

func (f *DurationFormat) formatNumericUnitsString(values *durationRecord, first unitIndex, negative bool) (string, bool, error) {
	layout := durationNumericLayoutFor(values, f.unitOptions, first)
	if layout.count == 0 {
		return "", false, nil
	}
	var out [64]byte
	buf := out[:0]
	for i := range layout.count {
		index := layout.units[i]
		if i > 0 {
			buf = append(buf, f.separator...)
		}
		showMinus := negative && i == 0
		if index != secondsIndex {
			buf = append(buf, f.unitFormatter(index).Format(values.integerValue(index, showMinus))...)
			continue
		}
		seconds := values.decimalText(secondsIndex, showMinus)
		formatted, err := f.decimalString(index, string(Second), seconds)
		if err != nil {
			return "", false, err
		}
		buf = append(buf, formatted...)
	}
	return string(buf), true, nil
}

func (f *DurationFormat) decimalString(index unitIndex, field, text string) (string, error) {
	numericValue, err := numberformat.ParseValue(text)
	if err != nil {
		return "", invalidValue(field, text, expectedDurationUnitValue, f.resolved.Locale)
	}
	return f.unitFormatter(index).Format(numericValue), nil
}

func (f *DurationFormat) FormatToParts(duration Duration) ([]Part, error) {
	loc := f.resolved.Locale
	values, err := durationRecordOf(duration, loc)
	if err != nil {
		return nil, err
	}
	sign, err := validateDuration(&values, loc)
	if err != nil {
		return nil, err
	}
	groups, err := f.partition(&values, sign)
	if err != nil {
		return nil, err
	}
	return durationListFormatParts(f.listFormatter, groups), nil
}

func (f *DurationFormat) partition(values *durationRecord, sign int) ([][]Part, error) {
	result := make([][]Part, 0, len(durationUnitSpecs))
	for _, spec := range durationUnitSpecs[:] {
		opt := f.unitOptions[spec.index]
		negative := sign < 0 && len(result) == 0
		switch opt.style {
		case NumericUnitStyle, TwoDigitUnitStyle:
			parts, err := f.formatNumericUnits(values, spec.index, negative)
			if err != nil {
				return nil, err
			}
			if len(parts) > 0 {
				result = append(result, parts)
			}
			return result, nil
		case LongUnitStyle, ShortUnitStyle, NarrowUnitStyle:
			fractional := childIsFractional(f.unitOptions, spec)
			if !durationUnitShownSign(values.signOf(spec.index), opt.display) && !fractional {
				continue
			}

			if fractional {
				text := values.decimalText(spec.index, negative)
				if opt.display == AutoDisplay && (text == "0" || text == "-0") {
					return result, nil
				}
				parts, err := f.decimalParts(spec.index, spec.unit, text)
				if err != nil {
					return nil, err
				}
				return append(result, parts), nil
			}
			result = append(result, f.numberParts(spec.index, values.integerValue(spec.index, negative)))
		case fractionalUnitStyle:
			continue
		}
	}
	return result, nil
}

func (f *DurationFormat) formatNumericUnits(values *durationRecord, first unitIndex, negative bool) ([]Part, error) {
	layout := durationNumericLayoutFor(values, f.unitOptions, first)

	var out []Part
	for i := range layout.count {
		index := layout.units[i]
		if i > 0 {
			out = append(out, Part{Type: PartLiteral, Value: f.separator})
		}

		showMinus := negative && i == 0
		if index != secondsIndex {
			numericValue := values.integerValue(index, showMinus)
			parts := f.numberParts(index, numericValue)
			out = append(out, parts...)
			continue
		}
		seconds := values.decimalText(secondsIndex, showMinus)
		parts, err := f.decimalParts(index, string(Second), seconds)
		if err != nil {
			return nil, err
		}
		out = append(out, parts...)
	}
	return out, nil
}

type durationNumericLayout struct {
	units [3]unitIndex
	count int
}

func (l *durationNumericLayout) add(index unitIndex) {
	l.units[l.count] = index
	l.count++
}

func durationNumericLayoutFor(values *durationRecord, unitOptions [unitCount]resolvedUnitConfig, first unitIndex) durationNumericLayout {
	hoursFormatted := first == hoursIndex && durationUnitShownSign(values.signOf(hoursIndex), unitOptions[hoursIndex].display)
	secondsFormatted := durationUnitShownSign(values.signOf(secondsIndex), unitOptions[secondsIndex].display) ||
		durationHasSubsecondValue(values)
	minutesAllowed := first == hoursIndex || first == minutesIndex
	minutesRequired := durationUnitShownSign(values.signOf(minutesIndex), unitOptions[minutesIndex].display)
	minutesFormatted := minutesAllowed &&
		((hoursFormatted && secondsFormatted) || minutesRequired)
	var layout durationNumericLayout
	if hoursFormatted {
		layout.add(hoursIndex)
	}
	if minutesFormatted {
		layout.add(minutesIndex)
	}
	if secondsFormatted {
		layout.add(secondsIndex)
	}
	return layout
}

func durationHasSubsecondValue(values *durationRecord) bool {
	for _, spec := range durationUnitSpecs[:] {
		if !spec.fractional {
			continue
		}
		if values.signOf(spec.index) != 0 {
			return true
		}
	}
	return false
}

func durationUnitShownSign(sign int, display Display) bool {
	return display == AlwaysDisplay || sign != 0
}

func (f *DurationFormat) decimalParts(index unitIndex, field, text string) ([]Part, error) {
	numericValue, err := numberformat.ParseValue(text)
	if err != nil {
		return nil, invalidValue(field, text, expectedDurationUnitValue, f.resolved.Locale)
	}
	return f.numberParts(index, numericValue), nil
}

func durationListFormatParts(formatter *listformat.ListFormat, groups [][]Part) []Part {
	switch len(groups) {
	case 0:
		return []Part{}
	case 1:
		return groups[0]
	}
	placeholders := make([]string, len(groups))
	partCount := 0
	for _, group := range groups {
		partCount += len(group)
	}
	listParts := formatter.FormatToParts(placeholders)
	literalCount := len(listParts) - len(groups)
	out := make([]Part, partCount+literalCount)
	outIndex := 0
	groupIndex := 0
	for _, part := range listParts {
		switch part.Type {
		case listformat.PartElement:
			outIndex += copy(out[outIndex:], groups[groupIndex])
			groupIndex++
		case listformat.PartLiteral:
			out[outIndex] = Part{Type: PartLiteral, Value: part.Value}
			outIndex++
		}
	}
	return out
}

func childIsFractional(unitOptions [unitCount]resolvedUnitConfig, spec durationUnitSpec) bool {
	return spec.hasFractionalChild && unitOptions[spec.fractionalChild].style == fractionalUnitStyle
}

func (r *durationRecord) decimalText(index unitIndex, negative bool) string {
	spec := durationUnitSpecs[index]
	base := uint64(spec.nanosecondsPerUnit) // #nosec G115 -- spec.nanosecondsPerUnit is positive.
	if r.overflow == nil {
		// Sum magnitudes in 128-bit unsigned arithmetic (all fields share the same sign after validation).
		hi, lo := bits.Mul64(ecma402.Int64Magnitude(r.small[index]), base)
		cur := spec
		for cur.hasFractionalChild {
			cur = durationUnitSpecs[cur.fractionalChild]
			if child := r.small[cur.index]; child != 0 {
				tHi, tLo := bits.Mul64(ecma402.Int64Magnitude(child), uint64(cur.nanosecondsPerUnit)) // #nosec G115 -- positive constant.
				var carry uint64
				lo, carry = bits.Add64(lo, tLo, 0)
				hi += tHi + carry
			}
		}
		if hi < base {
			integer, fraction := bits.Div64(hi, lo, base)
			var buf [48]byte
			out := buf[:0]
			if negative {
				out = append(out, '-')
			}
			out = strconv.AppendUint(out, integer, 10)
			if fraction != 0 {
				out = append(out, '.')
				width := fractionalDigitWidth(spec.nanosecondsPerUnit)
				var fbuf [24]byte
				fdigits := strconv.AppendUint(fbuf[:0], fraction, 10)
				for range width - len(fdigits) {
					out = append(out, '0')
				}
				out = append(out, fdigits...)
			}
			return string(out)
		}
	}

	scale := big.NewInt(spec.nanosecondsPerUnit)
	var total, term, factor big.Int
	total.Abs(r.bigValue(index))
	total.Mul(&total, scale)
	cur := spec
	for cur.hasFractionalChild {
		cur = durationUnitSpecs[cur.fractionalChild]
		child := r.bigValue(cur.index)
		if child.Sign() == 0 {
			continue
		}
		term.Abs(child)
		term.Mul(&term, factor.SetInt64(cur.nanosecondsPerUnit))
		total.Add(&total, &term)
	}
	var integer, fraction big.Int
	integer.QuoRem(&total, scale, &fraction)

	value := integer.String()
	if fraction.Sign() != 0 {
		value += "." + leftPadString(fraction.String(), fractionalDigitWidth(spec.nanosecondsPerUnit))
	}
	if negative {
		return "-" + value
	}
	return value
}

func (r *durationRecord) bigValue(index unitIndex) *big.Int {
	if r.overflow != nil {
		return &r.overflow[index]
	}
	return big.NewInt(r.small[index])
}

func fractionalDigitWidth(nanosecondsPerUnit int64) int {
	width := 0
	for scale := nanosecondsPerUnit; scale > nanosecondsPerNanosecond; scale /= 10 {
		width++
	}
	return width
}

func leftPadString(value string, width int) string {
	if len(value) >= width {
		return value
	}
	return strings.Repeat("0", width-len(value)) + value
}

func (f *DurationFormat) numberParts(index unitIndex, value numberformat.Value) []Part {
	unit := durationUnitSpecs[index].formatUnit
	parts := f.unitFormatter(index).FormatToParts(value)
	out := make([]Part, len(parts))
	for i, part := range parts {
		out[i] = Part{Type: PartType(part.Type), Value: part.Value, Unit: unit}
	}
	return out
}

func validateDuration(values *durationRecord, loc locale.Locale) (int, error) {
	sign := 0
	for _, spec := range durationUnitSpecs[:] {
		valueSign := values.signOf(spec.index)
		switch {
		case valueSign < 0:
			if sign > 0 {
				return 0, invalidValue("duration", "mixed signs", expectedDurationMixedSigns, loc)
			}
			sign = -1
		case valueSign > 0:
			if sign < 0 {
				return 0, invalidValue("duration", "mixed signs", expectedDurationMixedSigns, loc)
			}
			sign = 1
		}
	}
	for _, spec := range durationUnitSpecs[:] {
		if spec.maxAbsExclusive == 0 {
			continue
		}
		if values.overflow == nil {
			if ecma402.Int64Magnitude(values.small[spec.index]) >= spec.maxAbsExclusive {
				return 0, invalidValue(spec.unit, strconv.FormatInt(values.small[spec.index], 10), expectedDurationCalendarUnitValue, loc)
			}
			continue
		}
		value := &values.overflow[spec.index]
		var magnitude, limit big.Int
		if magnitude.Abs(value).Cmp(limit.SetUint64(spec.maxAbsExclusive)) >= 0 {
			return 0, invalidValue(spec.unit, value.String(), expectedDurationCalendarUnitValue, loc)
		}
	}
	if normalizedSecondsOutOfRange(values) {
		return 0, invalidValue("duration", "normalized seconds", expectedDurationNormalizedSeconds, loc)
	}
	return sign, nil
}

// normalizedSecondsLimit = nanosecondsPerSecond * 2^53 = 1e9 << 53.
// In 128-bit unsigned (hi, lo): hi = 1e9 >> (64 - 53) = 1e9 >> 11, lo = 1e9 << 53.
const (
	normalizedSecondsLimitHi = uint64(nanosecondsPerSecond) >> (64 - 53)
	normalizedSecondsLimitLo = (uint64(nanosecondsPerSecond) & ((1 << 11) - 1)) << 53
)

func normalizedSecondsOutOfRange(values *durationRecord) bool {
	if values.overflow == nil {
		// All non-zero fields share the same sign after mixed-sign validation.
		var hi, lo uint64
		for _, spec := range durationUnitSpecs[:] {
			if spec.nanosecondsPerUnit == 0 {
				continue
			}
			v := values.small[spec.index]
			if v == 0 {
				continue
			}
			tHi, tLo := bits.Mul64(ecma402.Int64Magnitude(v), uint64(spec.nanosecondsPerUnit)) // #nosec G115 -- positive constant.
			var carry uint64
			lo, carry = bits.Add64(lo, tLo, 0)
			var carry2 uint64
			hi, carry2 = bits.Add64(hi, tHi, carry)
			if carry2 != 0 {
				return true
			}
		}
		return hi > normalizedSecondsLimitHi || (hi == normalizedSecondsLimitHi && lo >= normalizedSecondsLimitLo)
	}
	var total, term, scale, limit big.Int
	for _, spec := range durationUnitSpecs[:] {
		value := &values.overflow[spec.index]
		if spec.nanosecondsPerUnit == 0 || value.Sign() == 0 {
			continue
		}
		term.Mul(value, scale.SetInt64(spec.nanosecondsPerUnit))
		total.Add(&total, &term)
	}
	limit.SetInt64(nanosecondsPerSecond).Lsh(&limit, 53)
	return total.Abs(&total).Cmp(&limit) >= 0
}

func integerValue(value *big.Int, negative bool) numberformat.Value {
	if negative && value.Sign() == 0 {
		return numberformat.Float(math.Copysign(0, -1))
	}
	if !negative && value.Sign() < 0 {
		value = new(big.Int).Abs(value)
	}
	if value.IsInt64() {
		return numberformat.Int(value.Int64())
	}
	return numberformat.BigInt(value)
}

const (
	expectedDurationMixedSigns        = "all non-zero duration fields to have the same sign"
	expectedDurationNormalizedSeconds = "normalized day and smaller fields below 1e9 * 2^53 nanoseconds"
	expectedDurationCalendarUnitValue = "an absolute value less than 2^32"
	expectedDurationIntegerValue      = "a finite integral ECMAScript Number"
	expectedDurationUnitValue         = "a valid duration unit value"
)

func invalidValue(name, value, expected string, loc locale.Locale) error {
	return ecma402.InvalidValueErrorExpected(durationFormatOwner, name, value, loc.String(), expected, nil)
}
