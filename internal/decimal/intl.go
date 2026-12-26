package decimal

import (
	"math/big"
	"strconv"
	"strings"
	"sync"
	"unicode"
)

// ExpectedIntlInput describes ECMA-402 string numeric inputs accepted by ParseIntl.
const ExpectedIntlInput = "an Intl numeric string (decimal, binary, octal, hexadecimal, or Infinity), or NaN"

// mvBounds lazily computes the trimmed ASCII digit strings of the two
// ECMA-402 RoundMVResult midpoints:
//   - hi = 2^1024 - 2^970 (exp 309): smallest value whose Number is +Infinity
//   - lo = 5^1075 (for 2^-1075, exp -323): largest value whose Number is +0
var mvBounds = sync.OnceValues(func() (hi, lo string) {
	var h, t, l big.Int
	h.Lsh(big.NewInt(1), 1024)
	t.Lsh(big.NewInt(1), 970)
	h.Sub(&h, &t)
	l.Exp(big.NewInt(5), big.NewInt(1075), nil)
	return h.String(), l.String()
})

// Int64Magnitude returns the unsigned absolute magnitude of value, including
// math.MinInt64.
func Int64Magnitude(value int64) uint64 {
	const minInt64 = -1 << 63
	if value >= 0 {
		return uint64(value)
	}
	if value == minInt64 {
		return 1 << 63
	}
	return uint64(-value)
}

// ParseIntl parses an ECMA-402 StringNumericLiteral bridge value (decimal,
// binary, octal, hexadecimal, Infinity, or NaN).
func ParseIntl(value string) (Decimal, error) {
	value = trimIntlSpace(value)
	if value == "" {
		return Zero, nil
	}
	switch value {
	case "NaN":
		return NaNValue, nil
	case "Infinity", "+Infinity":
		return PosInfinity, nil
	case "-Infinity":
		return NegInfinity, nil
	}
	if len(value) > 2 && value[0] == '0' {
		var base, bitsPerDigit int
		switch value[1] {
		case 'b', 'B':
			base, bitsPerDigit = 2, 1
		case 'o', 'O':
			base, bitsPerDigit = 8, 3
		case 'x', 'X':
			base, bitsPerDigit = 16, 4
		}
		if base != 0 {
			return parseRadixIntlDecimal(value[2:], base, bitsPerDigit)
		}
	}
	return parseFiniteIntlDecimal(value)
}

// AppendCanonical appends a compact, lossless representation preserving -0,
// NaN, +/-Infinity, and arbitrary precision/exponents.
func (d Decimal) AppendCanonical(dst []byte) []byte {
	if d.IsNaN() {
		return append(dst, "NaN"...)
	}
	if d.IsInf() {
		if d.negative {
			return append(dst, "-Infinity"...)
		}
		return append(dst, "Infinity"...)
	}
	if d.negative {
		dst = append(dst, '-')
	}
	if d.IsZero() {
		return append(dst, '0')
	}
	digits := d.digits()
	if d.exp > 0 && int(d.exp) <= 24 && len(digits) <= int(d.exp)+18 {
		return d.AppendUnsigned(dst, 1, 0, false)
	}
	if d.exp <= 0 && int(d.exp) >= -6 {
		return d.AppendUnsigned(dst, 1, 0, false)
	}
	// Scientific notation keeps huge/tiny exponents compact (e.g. 1e309).
	dst = append(dst, digits[0])
	if len(digits) > 1 {
		dst = append(dst, '.')
		dst = append(dst, digits[1:]...)
	}
	dst = append(dst, 'e')
	return strconv.AppendInt(dst, int64(d.exp)-1, 10)
}

// ParseCanonical parses a canonical representation produced by AppendCanonical
// without ECMA-402 range clamping (preserving arbitrary big.Int precision).
func ParseCanonical(s []byte) (Decimal, error) {
	if len(s) == 0 {
		return Decimal{}, ErrInvalidDecimal
	}
	switch string(s) {
	case "NaN":
		return NaNValue, nil
	case "Infinity", "+Infinity":
		return PosInfinity, nil
	case "-Infinity":
		return NegInfinity, nil
	case "0":
		return Zero, nil
	case "-0":
		return WithSign(Zero, true), nil
	}
	i := 0
	negative := false
	if s[0] == '+' || s[0] == '-' {
		negative = s[0] == '-'
		i++
	}
	var stackBuf [64]byte
	var digits []byte
	if len(s) <= len(stackBuf) {
		digits = stackBuf[:0]
	} else {
		digits = make([]byte, 0, len(s))
	}
	var exp int64
	sawDigit := false
	for ; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
		sawDigit = true
		if len(digits) > 0 || s[i] != '0' {
			digits = append(digits, s[i])
			exp++
		}
	}
	if i < len(s) && s[i] == '.' {
		i++
		for ; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
			sawDigit = true
			if len(digits) > 0 || s[i] != '0' {
				digits = append(digits, s[i])
			} else {
				exp--
			}
		}
	}
	if !sawDigit {
		return Decimal{}, ErrInvalidDecimal
	}
	var parsedExp int64
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		expNeg := false
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			expNeg = s[i] == '-'
			i++
		}
		if i == len(s) || s[i] < '0' || s[i] > '9' {
			return Decimal{}, ErrInvalidDecimal
		}
		for ; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
			parsedExp = parsedExp*10 + int64(s[i]-'0')
		}
		if expNeg {
			parsedExp = -parsedExp
		}
	}
	if i != len(s) {
		return Decimal{}, ErrInvalidDecimal
	}
	for len(digits) > 0 && digits[len(digits)-1] == '0' {
		digits = digits[:len(digits)-1]
	}
	if len(digits) == 0 {
		return WithSign(Zero, negative), nil
	}
	return FromDigits(negative, digits, int32(exp+parsedExp)), nil // #nosec G115 -- canonical exponents fit int32.
}

func intlSpace(r rune) bool {
	return r == '\t' || r == '\v' || r == '\f' || r == '\n' || r == '\r' ||
		r == '\u2028' || r == '\u2029' || r == '\ufeff' || unicode.Is(unicode.Zs, r)
}

func trimIntlSpace(s string) string {
	for len(s) > 0 && s[0] < 0x80 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\n' || s[0] == '\r' || s[0] == '\v' || s[0] == '\f') {
		s = s[1:]
	}
	for len(s) > 0 && s[len(s)-1] < 0x80 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t' || s[len(s)-1] == '\n' || s[len(s)-1] == '\r' || s[len(s)-1] == '\v' || s[len(s)-1] == '\f') {
		s = s[:len(s)-1]
	}
	if len(s) == 0 || (s[0] < 0x80 && s[len(s)-1] < 0x80) {
		return s
	}
	return strings.TrimFunc(s, intlSpace)
}

func parseRadixIntlDecimal(digits string, base, bitsPerDigit int) (Decimal, error) {
	if digits == "" {
		return Decimal{}, ErrInvalidDecimal
	}
	for i := range len(digits) {
		if v := radixDigitValue(digits[i]); v < 0 || v >= base {
			return Decimal{}, ErrInvalidDecimal
		}
	}
	for len(digits) > 1 && digits[0] == '0' {
		digits = digits[1:]
	}
	switch {
	case len(digits)*bitsPerDigit <= 64:
		u, err := strconv.ParseUint(digits, base, 64)
		if err != nil {
			return Decimal{}, ErrInvalidDecimal
		}
		return FromUint64(u), nil
	case (len(digits)-1)*bitsPerDigit >= 1024:
		return PosInfinity, nil
	default:
		n, ok := new(big.Int).SetString(digits, base)
		if !ok {
			return Decimal{}, ErrInvalidDecimal
		}
		return clampIntlDecimal(FromBigInt(n)), nil
	}
}

func radixDigitValue(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	default:
		return -1
	}
}

func parseFiniteIntlDecimal(s string) (Decimal, error) {
	if s == "" {
		return Decimal{}, ErrInvalidDecimal
	}
	i := 0
	negative := false
	if s[0] == '+' || s[0] == '-' {
		negative = s[0] == '-'
		i++
	}
	var stackBuf [64]byte
	var digits []byte
	if len(s) <= len(stackBuf) {
		digits = stackBuf[:0]
	} else {
		digits = make([]byte, 0, len(s))
	}
	var exp int64
	sawDigit := false
	for ; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
		sawDigit = true
		if len(digits) > 0 || s[i] != '0' {
			digits = append(digits, s[i])
			exp++
		}
	}
	if i < len(s) && s[i] == '.' {
		i++
		for ; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
			sawDigit = true
			if len(digits) > 0 || s[i] != '0' {
				digits = append(digits, s[i])
			} else {
				exp--
			}
		}
	}
	if !sawDigit {
		return Decimal{}, ErrInvalidDecimal
	}
	var parsedExp int64
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		expNeg := false
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			expNeg = s[i] == '-'
			i++
		}
		if i == len(s) || s[i] < '0' || s[i] > '9' {
			return Decimal{}, ErrInvalidDecimal
		}
		for ; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
			if parsedExp < 1_000_000_000_000 {
				parsedExp = parsedExp*10 + int64(s[i]-'0')
			}
		}
		if expNeg {
			parsedExp = -parsedExp
		}
	}
	if i != len(s) {
		return Decimal{}, ErrInvalidDecimal
	}
	for len(digits) > 0 && digits[len(digits)-1] == '0' {
		digits = digits[:len(digits)-1]
	}
	if len(digits) == 0 {
		return WithSign(Zero, negative), nil
	}
	totalExp := exp + parsedExp
	switch {
	case totalExp > 309:
		return WithSign(PosInfinity, negative), nil
	case totalExp < -323:
		return WithSign(Zero, negative), nil
	case totalExp == 309:
		if hi, _ := mvBounds(); compareDigitStrings(digits, hi) >= 0 {
			return WithSign(PosInfinity, negative), nil
		}
	case totalExp == -323:
		if _, lo := mvBounds(); compareDigitStrings(digits, lo) <= 0 {
			return WithSign(Zero, negative), nil
		}
	}
	return FromDigits(negative, digits, int32(totalExp)), nil // #nosec G115 -- bounded to [-323, 309].
}

func clampIntlDecimal(d Decimal) Decimal {
	if !d.IsFinite() || d.IsZero() {
		return d
	}
	exp := d.Exp()
	switch {
	case exp > 309:
		return WithSign(PosInfinity, d.Negative())
	case exp < -323:
		return WithSign(Zero, d.Negative())
	case exp == 309:
		var buf [64]byte
		digits := d.AppendDigits(buf[:0])
		if hi, _ := mvBounds(); compareDigitStrings(digits, hi) >= 0 {
			return WithSign(PosInfinity, d.Negative())
		}
	case exp == -323:
		var buf [64]byte
		digits := d.AppendDigits(buf[:0])
		if _, lo := mvBounds(); compareDigitStrings(digits, lo) <= 0 {
			return WithSign(Zero, d.Negative())
		}
	}
	return d
}

func compareDigitStrings(a []byte, b string) int {
	n := min(len(a), len(b))
	for i := range n {
		if a[i] != b[i] {
			if a[i] < b[i] {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(a) < len(b):
		return -1
	case len(a) > len(b):
		return 1
	default:
		return 0
	}
}
