package durationformat

import (
	"math/bits"
	"strconv"
	"time"

	"github.com/agentable/go-intl/internal/decimal"
	"github.com/agentable/go-intl/internal/ecma402"
	"github.com/agentable/go-intl/listformat"
	"github.com/agentable/go-intl/locale"
)

type Duration struct {
	Years        int64 `json:"years"`
	Months       int64 `json:"months"`
	Weeks        int64 `json:"weeks"`
	Days         int64 `json:"days"`
	Hours        int64 `json:"hours"`
	Minutes      int64 `json:"minutes"`
	Seconds      int64 `json:"seconds"`
	Milliseconds int64 `json:"milliseconds"`
	Microseconds int64 `json:"microseconds"`
	Nanoseconds  int64 `json:"nanoseconds"`
}

// FromStd decomposes a Go time.Duration into Hours..Nanoseconds with uniform sign.
func FromStd(d time.Duration) Duration {
	hours := int64(d / time.Hour)
	d %= time.Hour
	minutes := int64(d / time.Minute)
	d %= time.Minute
	seconds := int64(d / time.Second)
	d %= time.Second
	milliseconds := int64(d / time.Millisecond)
	d %= time.Millisecond
	microseconds := int64(d / time.Microsecond)
	nanoseconds := int64(d % time.Microsecond)
	return Duration{
		Hours:        hours,
		Minutes:      minutes,
		Seconds:      seconds,
		Milliseconds: milliseconds,
		Microseconds: microseconds,
		Nanoseconds:  nanoseconds,
	}
}

type Part struct {
	Type  PartType `json:"type"`
	Value string   `json:"value"`
	Unit  Unit     `json:"unit,omitempty"`
}

type durationRecord [unitCount]int64

func durationRecordOf(d Duration) durationRecord {
	return durationRecord{
		yearsIndex:        d.Years,
		monthsIndex:       d.Months,
		weeksIndex:        d.Weeks,
		daysIndex:         d.Days,
		hoursIndex:        d.Hours,
		minutesIndex:      d.Minutes,
		secondsIndex:      d.Seconds,
		millisecondsIndex: d.Milliseconds,
		microsecondsIndex: d.Microseconds,
		nanosecondsIndex:  d.Nanoseconds,
	}
}

func (r *durationRecord) signOf(index unitIndex) int {
	v := r[index]
	if v < 0 {
		return -1
	}
	if v > 0 {
		return 1
	}
	return 0
}

func (r *durationRecord) integerDecimal(index unitIndex, negative bool) decimal.Decimal {
	v := r[index]
	if v == 0 {
		return decimal.WithSign(decimal.Zero, negative)
	}
	return decimal.WithSign(decimal.FromUint64(decimal.Int64Magnitude(v)), negative)
}

// decimalValue computes the exact decimal value of unit index plus its fractional
// sub-unit chain directly without string parsing or math/big.
func (r *durationRecord) decimalValue(index unitIndex, negative bool) decimal.Decimal {
	spec := durationUnitSpecs[index]
	base := uint64(spec.nanosecondsPerUnit) // #nosec G115 -- positive constant.
	// Sum magnitudes in 128-bit unsigned arithmetic (all fields share the same sign after validation).
	hi, lo := bits.Mul64(decimal.Int64Magnitude(r[index]), base)
	cur := spec
	for cur.hasFractionalChild {
		cur = durationUnitSpecs[cur.fractionalChild]
		if child := r[cur.index]; child != 0 {
			tHi, tLo := bits.Mul64(decimal.Int64Magnitude(child), uint64(cur.nanosecondsPerUnit)) // #nosec G115 -- positive constant.
			var carry uint64
			lo, carry = bits.Add64(lo, tLo, 0)
			hi += tHi + carry
		}
	}
	if hi == 0 && lo == 0 {
		return decimal.WithSign(decimal.Zero, negative)
	}
	var buf [40]byte
	raw := appendUint128(&buf, hi, lo)
	width := fractionalDigitWidth(spec.nanosecondsPerUnit)
	return decimal.FromDigits(negative, raw, int32(len(raw)-width)) // #nosec G115 -- len(raw) <= 39.
}

func appendUint128(buf *[40]byte, hi, lo uint64) []byte {
	if hi == 0 {
		return strconv.AppendUint(buf[:0], lo, 10)
	}
	const chunk = 1_000_000_000_000_000_000 // 1e18
	pos := len(buf)
	for hi > 0 {
		qHi := hi / chunk
		rHi := hi % chunk
		qLo, rem := bits.Div64(rHi, lo, chunk)
		hi, lo = qHi, qLo
		for range 18 {
			pos--
			buf[pos] = byte('0' + rem%10)
			rem /= 10
		}
	}
	for lo > 0 {
		pos--
		buf[pos] = byte('0' + lo%10)
		lo /= 10
	}
	return buf[pos:]
}

// Format formats a duration directly without intermediate Part allocations.
func (f *DurationFormat) Format(duration Duration) (string, error) {
	var buf [128]byte
	out, err := f.AppendFormat(buf[:0], duration)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// AppendFormat appends the formatted duration to dst without intermediate Part allocations.
func (f *DurationFormat) AppendFormat(dst []byte, duration Duration) ([]byte, error) {
	loc := f.resolved.Locale
	values := durationRecordOf(duration)
	sign, err := validateDuration(&values, loc)
	if err != nil {
		return dst, err
	}
	var raw [256]byte
	buf := raw[:0]
	var ends [unitCount]int
	count := 0
	for _, spec := range durationUnitSpecs[:] {
		opt := f.unitOptions[spec.index]
		negative := sign < 0 && count == 0
		switch opt.style {
		case NumericUnitStyle, TwoDigitUnitStyle:
			start := len(buf)
			var ok bool
			buf, ok = f.appendNumericUnits(buf, &values, spec.index, negative)
			if ok {
				ends[count] = len(buf)
				count++
			} else {
				buf = buf[:start]
			}
			return f.appendFormattedItems(dst, buf, ends[:count]), nil
		case LongUnitStyle, ShortUnitStyle, NarrowUnitStyle:
			fractional := childIsFractional(f.unitOptions, spec)
			if !durationUnitShownSign(values.signOf(spec.index), opt.display) && !fractional {
				continue
			}
			if fractional {
				d := values.decimalValue(spec.index, negative)
				if opt.display == AutoDisplay && d.IsZero() {
					return f.appendFormattedItems(dst, buf, ends[:count]), nil
				}
				buf = f.appendUnitDecimal(buf, spec.index, d)
				ends[count] = len(buf)
				count++
				return f.appendFormattedItems(dst, buf, ends[:count]), nil
			}
			buf = f.appendUnitDecimal(buf, spec.index, values.integerDecimal(spec.index, negative))
			ends[count] = len(buf)
			count++
		case fractionalUnitStyle:
			continue
		}
	}
	return f.appendFormattedItems(dst, buf, ends[:count]), nil
}

func (f *DurationFormat) appendFormattedItems(dst, buf []byte, ends []int) []byte {
	switch len(ends) {
	case 0:
		return dst
	case 1:
		return append(dst, buf[:ends[0]]...)
	default:
		joined := string(buf)
		var items [unitCount]string
		start := 0
		for i, end := range ends {
			items[i] = joined[start:end]
			start = end
		}
		return f.listFormatter.AppendFormat(dst, items[:len(ends)])
	}
}

func (f *DurationFormat) appendNumericUnits(dst []byte, values *durationRecord, first unitIndex, negative bool) ([]byte, bool) {
	layout := durationNumericLayoutFor(values, f.unitOptions, first)
	if layout.count == 0 {
		return dst, false
	}
	for i := range layout.count {
		index := layout.units[i]
		if i > 0 {
			dst = append(dst, f.separator...)
		}
		showMinus := negative && i == 0
		if index != secondsIndex {
			dst = f.appendUnitDecimal(dst, index, values.integerDecimal(index, showMinus))
			continue
		}
		dst = f.appendUnitDecimal(dst, index, values.decimalValue(secondsIndex, showMinus))
	}
	return dst, true
}

func (f *DurationFormat) FormatToParts(duration Duration) ([]Part, error) {
	loc := f.resolved.Locale
	values := durationRecordOf(duration)
	sign, err := validateDuration(&values, loc)
	if err != nil {
		return nil, err
	}
	var buf [unitCount][]Part
	groups := f.partition(buf[:0], &values, sign)
	return durationListFormatParts(f.listFormatter, groups), nil
}

func (f *DurationFormat) partition(result [][]Part, values *durationRecord, sign int) [][]Part {
	for _, spec := range durationUnitSpecs[:] {
		opt := f.unitOptions[spec.index]
		negative := sign < 0 && len(result) == 0
		switch opt.style {
		case NumericUnitStyle, TwoDigitUnitStyle:
			parts := f.formatNumericUnits(values, spec.index, negative)
			if len(parts) > 0 {
				result = append(result, parts)
			}
			return result
		case LongUnitStyle, ShortUnitStyle, NarrowUnitStyle:
			fractional := childIsFractional(f.unitOptions, spec)
			if !durationUnitShownSign(values.signOf(spec.index), opt.display) && !fractional {
				continue
			}
			if fractional {
				d := values.decimalValue(spec.index, negative)
				if opt.display == AutoDisplay && d.IsZero() {
					return result
				}
				return append(result, f.appendUnitDecimalParts(nil, spec.index, d))
			}
			result = append(result, f.appendUnitDecimalParts(nil, spec.index, values.integerDecimal(spec.index, negative)))
		case fractionalUnitStyle:
			continue
		}
	}
	return result
}

func (f *DurationFormat) formatNumericUnits(values *durationRecord, first unitIndex, negative bool) []Part {
	layout := durationNumericLayoutFor(values, f.unitOptions, first)
	if layout.count == 0 {
		return nil
	}
	// One integer per field and a separator between fields. Leave room
	// for a sign with a direction mark and a decimal with its fraction.
	size := 2*layout.count - 1
	if negative {
		size += 2
	}
	if durationHasSubsecondValue(values) || f.resolved.FractionalDigits != nil && *f.resolved.FractionalDigits > 0 {
		size += 2
	}
	out := make([]Part, 0, size)
	for i := range layout.count {
		index := layout.units[i]
		if i > 0 {
			out = append(out, Part{Type: PartLiteral, Value: f.separator})
		}
		showMinus := negative && i == 0
		if index != secondsIndex {
			out = f.appendUnitDecimalParts(out, index, values.integerDecimal(index, showMinus))
			continue
		}
		out = f.appendUnitDecimalParts(out, index, values.decimalValue(secondsIndex, showMinus))
	}
	return out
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

func fractionalDigitWidth(nanosecondsPerUnit int64) int {
	width := 0
	for scale := nanosecondsPerUnit; scale > nanosecondsPerNanosecond; scale /= 10 {
		width++
	}
	return width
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
		if decimal.Int64Magnitude(values[spec.index]) >= spec.maxAbsExclusive {
			return 0, invalidValue(spec.unit, strconv.FormatInt(values[spec.index], 10), expectedDurationCalendarUnitValue, loc)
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
	// All non-zero fields share the same sign after mixed-sign validation.
	var hi, lo uint64
	for _, spec := range durationUnitSpecs[:] {
		if spec.nanosecondsPerUnit == 0 {
			continue
		}
		v := values[spec.index]
		if v == 0 {
			continue
		}
		tHi, tLo := bits.Mul64(decimal.Int64Magnitude(v), uint64(spec.nanosecondsPerUnit)) // #nosec G115 -- positive constant.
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

const (
	expectedDurationMixedSigns        = "all non-zero duration fields to have the same sign"
	expectedDurationNormalizedSeconds = "normalized day and smaller fields below 1e9 * 2^53 nanoseconds"
	expectedDurationCalendarUnitValue = "an absolute value less than 2^32"
)

func invalidValue(name, value, expected string, loc locale.Locale) error {
	return ecma402.InvalidValueErrorExpected(durationFormatOwner, name, value, loc.String(), expected, nil)
}
