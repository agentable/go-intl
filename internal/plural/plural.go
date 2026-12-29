package plural

import (
	"math/big"
	"strconv"
	"strings"
)

type Category uint8

const (
	Zero Category = iota
	One
	Two
	Few
	Many
	Other
)

var categoryNames = [...]string{
	Zero:  "zero",
	One:   "one",
	Two:   "two",
	Few:   "few",
	Many:  "many",
	Other: "other",
}

func (c Category) String() string {
	if int(c) < len(categoryNames) {
		return categoryNames[c]
	}
	return "other"
}

func ParseCategory(name string) (Category, bool) {
	for category, categoryName := range categoryNames {
		if name == categoryName {
			return Category(category), true
		}
	}
	return 0, false
}

func (c Category) MarshalText() ([]byte, error) {
	return []byte(c.String()), nil
}

type OperandValue struct {
	digits  string
	scale   int
	small   uint64
	isSmall bool
}

type OperandsRecord struct {
	N OperandValue
	I OperandValue
	V int
	W int
	F OperandValue
	T OperandValue
	C int
	E int
}

func NewOperandValue(formatted string) OperandValue {
	formatted = strings.TrimPrefix(formatted, "-")
	integerPart, fractionPart, hasFraction := strings.Cut(formatted, ".")
	if !hasFraction {
		return newOperandDigits(integerPart, 0)
	}
	if small, ok := parseUintTwoStrings(integerPart, fractionPart); ok {
		return newSmallOperand(small, len(fractionPart))
	}
	return newOperandDigits(integerPart+fractionPart, len(fractionPart))
}

func NewIntegerOperand(n int64) OperandValue {
	return newSmallOperand(absInt64(n), 0)
}

func NewUnsignedIntegerOperand(n uint64) OperandValue {
	return newSmallOperand(n, 0)
}

func (v OperandValue) Equal(n int64) bool {
	return v.Cmp(n) == 0
}

func (v OperandValue) NotEqual(n int64) bool {
	return v.Cmp(n) != 0
}

func (v OperandValue) Less(n int64) bool {
	return v.Cmp(n) < 0
}

func (v OperandValue) LessOrEqual(n int64) bool {
	return v.Cmp(n) <= 0
}

func (v OperandValue) Greater(n int64) bool {
	return v.Cmp(n) > 0
}

func (v OperandValue) GreaterOrEqual(n int64) bool {
	return v.Cmp(n) >= 0
}

func (v OperandValue) Between(start, end int64) bool {
	return v.GreaterOrEqual(start) && v.LessOrEqual(end)
}

func (v OperandValue) OutsideRange(start, end int64) bool {
	return v.Less(start) || v.Greater(end)
}

func (v OperandValue) Cmp(n int64) int {
	if n < 0 {
		return 1
	}
	if cmp, ok := v.cmpSmall(n); ok {
		return cmp
	}
	// A normalized coefficient with 20 integer digits exceeds MaxInt64.
	if len(v.digits)-v.scale >= 20 {
		return 1
	}
	left := v.bigInt()
	right := new(big.Int).SetInt64(n)
	if v.scale > 0 {
		right.Mul(right, pow10(v.scale))
	}
	return left.Cmp(right)
}

func (v OperandValue) Mod(mod int64) OperandValue {
	if mod <= 0 || v.isZero() {
		return newSmallOperand(0, 0)
	}
	if remainder, ok := v.modSmall(mod); ok {
		return remainder
	}
	if i := len(v.digits) - v.scale; i > 0 {
		// Modulo 10^k keeps the last k integer digits and the full fraction.
		d := mod
		for i > 0 && d%10 == 0 {
			i--
			d /= 10
		}
		if d == 1 {
			return newOperandDigits(v.digits[i:], v.scale)
		}
	}
	divisor := new(big.Int).SetInt64(mod)
	if v.scale > 0 {
		divisor.Mul(divisor, pow10(v.scale))
	}
	remainder := new(big.Int).Mod(v.bigInt(), divisor)
	return newOperandDigits(remainder.String(), v.scale)
}

func (v OperandValue) String() string {
	digits := v.digits
	if digits == "" && v.isSmall {
		digits = strconv.FormatUint(v.small, 10)
	}
	if digits == "" {
		return "0"
	}
	if v.scale == 0 {
		return digits
	}
	padded := digits
	if len(padded) <= v.scale {
		padded = strings.Repeat("0", v.scale-len(padded)+1) + padded
	}
	cut := len(padded) - v.scale
	return padded[:cut] + "." + padded[cut:]
}

func GetOperands(formatted string, exponent int) OperandsRecord {
	formatted = strings.TrimPrefix(formatted, "-")
	integerPart, fractionPart, hasFraction := strings.Cut(formatted, ".")
	zero := newSmallOperand(0, 0)
	intOp := newOperandDigits(integerPart, 0)
	ops := OperandsRecord{
		N: intOp,
		I: intOp,
		F: zero,
		T: zero,
		C: exponent,
		E: exponent,
	}
	if !hasFraction {
		return ops
	}
	if small, ok := parseUintTwoStrings(integerPart, fractionPart); ok {
		ops.N = newSmallOperand(small, len(fractionPart))
	} else {
		ops.N = newOperandDigits(integerPart+fractionPart, len(fractionPart))
	}
	ops.V = len(fractionPart)
	ops.F = newOperandDigits(fractionPart, 0)
	trimmed := strings.TrimRight(fractionPart, "0")
	ops.W = len(trimmed)
	if trimmed != "" {
		ops.T = newOperandDigits(trimmed, 0)
	}
	return ops
}

// GetBytesOperands builds plural operands directly from formatted ASCII decimal
// bytes without allocating intermediate strings when the value fits in uint64.
func GetBytesOperands(formatted []byte, exponent int) OperandsRecord {
	if len(formatted) > 0 && formatted[0] == '-' {
		formatted = formatted[1:]
	}
	dot := -1
	for i, b := range formatted {
		if b == '.' {
			dot = i
			break
		}
	}
	var intPart, fracPart []byte
	if dot < 0 {
		intPart = formatted
	} else {
		intPart = formatted[:dot]
		fracPart = formatted[dot+1:]
	}
	zero := newSmallOperand(0, 0)
	intOp := newOperandBytes(intPart, 0)
	ops := OperandsRecord{
		N: intOp,
		I: intOp,
		F: zero,
		T: zero,
		C: exponent,
		E: exponent,
	}
	if dot < 0 {
		return ops
	}
	if small, ok := parseUintTwoBytes(intPart, fracPart); ok {
		ops.N = newSmallOperand(small, len(fracPart))
	} else {
		combined := make([]byte, len(intPart)+len(fracPart))
		copy(combined, intPart)
		copy(combined[len(intPart):], fracPart)
		ops.N = newOperandBytes(combined, len(fracPart))
	}
	ops.V = len(fracPart)
	ops.F = newOperandBytes(fracPart, 0)
	w := len(fracPart)
	for w > 0 && fracPart[w-1] == '0' {
		w--
	}
	ops.W = w
	if w > 0 {
		ops.T = newOperandBytes(fracPart[:w], 0)
	}
	return ops
}

// GetShiftedBytesOperands shifts the decimal point of formatted by exponent
// (for unit/currency-name plural selection on compact/scientific notations)
// without heap allocations for typical values.
func GetShiftedBytesOperands(formatted []byte, exponent int) OperandsRecord {
	if exponent == 0 {
		return GetBytesOperands(formatted, 0)
	}
	if len(formatted) > 0 && formatted[0] == '-' {
		formatted = formatted[1:]
	}
	dot := -1
	for i, b := range formatted {
		if b == '.' {
			dot = i
			break
		}
	}
	var intPart, fracPart []byte
	if dot < 0 {
		intPart = formatted
	} else {
		intPart = formatted[:dot]
		fracPart = formatted[dot+1:]
	}
	totalDigits := len(intPart) + len(fracPart)
	decimalIndex := len(intPart) + exponent
	var scratch [64]byte
	var buf []byte
	switch {
	case decimalIndex <= 0:
		need := 2 + (-decimalIndex) + totalDigits
		if need <= len(scratch) {
			buf = scratch[:0]
		} else {
			buf = make([]byte, 0, need)
		}
		buf = append(buf, '0', '.')
		for range -decimalIndex {
			buf = append(buf, '0')
		}
		buf = append(buf, intPart...)
		buf = append(buf, fracPart...)
	case decimalIndex >= totalDigits:
		need := decimalIndex
		if need <= len(scratch) {
			buf = scratch[:0]
		} else {
			buf = make([]byte, 0, need)
		}
		buf = append(buf, intPart...)
		buf = append(buf, fracPart...)
		for range decimalIndex - totalDigits {
			buf = append(buf, '0')
		}
	default:
		need := totalDigits + 1
		if need <= len(scratch) {
			buf = scratch[:0]
		} else {
			buf = make([]byte, 0, need)
		}
		if decimalIndex <= len(intPart) {
			buf = append(buf, intPart[:decimalIndex]...)
			buf = append(buf, '.')
			buf = append(buf, intPart[decimalIndex:]...)
			buf = append(buf, fracPart...)
		} else {
			split := decimalIndex - len(intPart)
			buf = append(buf, intPart...)
			buf = append(buf, fracPart[:split]...)
			buf = append(buf, '.')
			buf = append(buf, fracPart[split:]...)
		}
	}
	return GetBytesOperands(buf, exponent)
}

func newOperandBytes(digits []byte, scale int) OperandValue {
	for len(digits) > 0 && digits[0] == '0' {
		digits = digits[1:]
	}
	if len(digits) == 0 {
		return newSmallOperand(0, scale)
	}
	if small, ok := parseUintBytes(digits); ok {
		return newSmallOperand(small, scale)
	}
	return OperandValue{
		digits: string(digits),
		scale:  scale,
	}
}

func parseUintBytes(b []byte) (uint64, bool) {
	if len(b) == 0 || len(b) > 20 {
		return 0, false
	}
	var n uint64
	for _, c := range b {
		if c < '0' || c > '9' {
			return 0, false
		}
		d := uint64(c - '0')
		if n > (maxUint64-d)/10 {
			return 0, false
		}
		n = n*10 + d
	}
	return n, true
}

func parseUintTwoBytes(a, b []byte) (uint64, bool) {
	for len(a) > 0 && a[0] == '0' {
		a = a[1:]
	}
	if len(a) == 0 {
		for len(b) > 0 && b[0] == '0' {
			b = b[1:]
		}
		if len(b) == 0 {
			return 0, true
		}
		return parseUintBytes(b)
	}
	if len(a)+len(b) > 20 {
		return 0, false
	}
	var n uint64
	for _, c := range a {
		if c < '0' || c > '9' {
			return 0, false
		}
		d := uint64(c - '0')
		if n > (maxUint64-d)/10 {
			return 0, false
		}
		n = n*10 + d
	}
	for _, c := range b {
		if c < '0' || c > '9' {
			return 0, false
		}
		d := uint64(c - '0')
		if n > (maxUint64-d)/10 {
			return 0, false
		}
		n = n*10 + d
	}
	return n, true
}

func parseUintTwoStrings(a, b string) (uint64, bool) {
	for len(a) > 0 && a[0] == '0' {
		a = a[1:]
	}
	if len(a) == 0 {
		for len(b) > 0 && b[0] == '0' {
			b = b[1:]
		}
		if len(b) == 0 {
			return 0, true
		}
		small, err := strconv.ParseUint(b, 10, 64)
		return small, err == nil
	}
	if len(a)+len(b) > 20 {
		return 0, false
	}
	var n uint64
	for i := range len(a) {
		c := a[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		d := uint64(c - '0')
		if n > (maxUint64-d)/10 {
			return 0, false
		}
		n = n*10 + d
	}
	for i := range len(b) {
		c := b[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		d := uint64(c - '0')
		if n > (maxUint64-d)/10 {
			return 0, false
		}
		n = n*10 + d
	}
	return n, true
}

func GetIntegerOperands(n int64) OperandsRecord {
	return integerOperands(NewIntegerOperand(n))
}

func GetUnsignedIntegerOperands(n uint64) OperandsRecord {
	return integerOperands(NewUnsignedIntegerOperand(n))
}

func integerOperands(value OperandValue) OperandsRecord {
	zero := newSmallOperand(0, 0)
	return OperandsRecord{
		N: value,
		I: value,
		F: zero,
		T: zero,
	}
}

func newOperandDigits(digits string, scale int) OperandValue {
	digits = strings.TrimLeft(digits, "0")
	if digits == "" {
		digits = "0"
	}
	small, err := strconv.ParseUint(digits, 10, 64)
	return OperandValue{
		digits:  digits,
		scale:   scale,
		small:   small,
		isSmall: err == nil,
	}
}

func newSmallOperand(n uint64, scale int) OperandValue {
	return OperandValue{scale: scale, small: n, isSmall: true}
}

func (v OperandValue) bigInt() *big.Int {
	if v.isSmall {
		return new(big.Int).SetUint64(v.small)
	}
	n, ok := new(big.Int).SetString(v.digits, 10)
	if !ok {
		return new(big.Int)
	}
	return n
}

func (v OperandValue) isZero() bool {
	if v.isSmall {
		return v.small == 0
	}
	return v.digits == "" || v.digits == "0"
}

func pow10(scale int) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
}

func (v OperandValue) cmpSmall(n int64) (int, bool) {
	if !v.isSmall {
		return 0, false
	}
	if n < 0 {
		return 1, true
	}
	right := uint64(n) // #nosec G115 -- guarded above.
	if v.scale > 0 {
		factor, ok := pow10Uint64(v.scale)
		if !ok {
			return 0, false
		}
		if right > maxUint64/factor {
			return -1, true
		}
		right *= factor
	}
	return cmpUint64(v.small, right), true
}

func (v OperandValue) modSmall(mod int64) (OperandValue, bool) {
	if !v.isSmall {
		return OperandValue{}, false
	}
	if mod <= 0 {
		return OperandValue{}, false
	}
	divisor := uint64(mod) // #nosec G115 -- guarded above.
	if v.scale > 0 {
		factor, ok := pow10Uint64(v.scale)
		if !ok || divisor > maxUint64/factor {
			return OperandValue{}, false
		}
		divisor *= factor
	}
	return newSmallOperand(v.small%divisor, v.scale), true
}

func absInt64(n int64) uint64 {
	if n >= 0 {
		return uint64(n)
	}
	return uint64(-(n + 1)) + 1 // #nosec G115 -- expression is non-negative and handles MinInt64.
}

func cmpUint64(left, right uint64) int {
	switch {
	case left < right:
		return -1
	case left > right:
		return 1
	default:
		return 0
	}
}

const maxUint64 = ^uint64(0)

func pow10Uint64(scale int) (uint64, bool) {
	if scale < 0 {
		return 0, false
	}
	out := uint64(1)
	for range scale {
		if out > maxUint64/10 {
			return 0, false
		}
		out *= 10
	}
	return out, true
}
