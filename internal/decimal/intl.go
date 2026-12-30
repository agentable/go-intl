package decimal

import (
	"bytes"
	"math"
	"math/big"
	"slices"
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

type parseMode uint8

const (
	intlNumber parseMode = iota
	storedNumber
	exactDecimal
)

// ParseIntl parses an ECMA-402 StringNumericLiteral bridge value (decimal,
// binary, octal, hexadecimal, Infinity, or NaN).
func ParseIntl(value string) (Decimal, error) {
	return parseNumber(trimIntlSpace(value), intlNumber)
}

// ParseStored accepts Intl input but preserves full decimal integers and
// rejects decimal overflow in fractional or exponent notation.
func ParseStored(value []byte) (Decimal, error) {
	return parseNumber(bytes.TrimFunc(value, intlSpace), storedNumber)
}

func parseNumber[T string | []byte](value T, mode parseMode) (Decimal, error) {
	switch string(value) {
	case "":
		if mode == exactDecimal {
			return Decimal{}, ErrInvalidDecimal
		}
		return Zero, nil
	case "NaN":
		return NaNValue, nil
	case "Infinity", "+Infinity":
		return PosInfinity, nil
	case "-Infinity":
		return NegInfinity, nil
	}
	if mode != exactDecimal && len(value) > 2 && value[0] == '0' {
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
	return parseFiniteDecimal(value, mode)
}

// AppendCanonical appends lossless storage text for a public input. Only
// integers can reach this path with a finite magnitude beyond the Intl limit.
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
	if int(d.exp) >= len(digits) && overflowsIntl(int64(d.exp), digits) {
		if int(d.exp) > len(digits) {
			dst = slices.Grow(dst, int(d.exp))
		}
		return d.AppendUnsigned(dst, 1, 0, false)
	}
	if d.exp > 0 && int(d.exp) <= 24 && len(digits) <= int(d.exp)+18 {
		return d.AppendUnsigned(dst, 1, 0, false)
	}
	if d.exp <= 0 && int(d.exp) >= -6 {
		return d.AppendUnsigned(dst, 1, 0, false)
	}
	// Scientific notation keeps large and small magnitudes compact.
	dst = append(dst, digits[0])
	if len(digits) > 1 {
		dst = append(dst, '.')
		dst = append(dst, digits[1:]...)
	}
	dst = append(dst, 'e')
	return strconv.AppendInt(dst, int64(d.exp)-1, 10)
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

func parseRadixIntlDecimal[T string | []byte](digits T, base, bitsPerDigit int) (Decimal, error) {
	if len(digits) == 0 {
		return Decimal{}, ErrInvalidDecimal
	}
	for i := range len(digits) {
		if v := radixDigitValue(digits[i]); v < 0 || v >= base {
			return Decimal{}, ErrInvalidDecimal
		}
	}
	digits = trimLeadingZeros(digits)
	if len(digits) == 0 {
		return Zero, nil
	}
	// Compare digit counts directly so the bit count cannot overflow int.
	switch {
	case len(digits) <= 64/bitsPerDigit:
		u, err := strconv.ParseUint(string(digits), base, 64)
		if err != nil {
			return Decimal{}, ErrInvalidDecimal
		}
		return FromUint64(u), nil
	case len(digits) > (1024+bitsPerDigit-1)/bitsPerDigit:
		return PosInfinity, nil
	default:
		n, ok := new(big.Int).SetString(string(digits), base)
		if !ok {
			return Decimal{}, ErrInvalidDecimal
		}
		d := FromBigInt(n)
		if overflowsIntl(int64(d.exp), d.digits()) {
			return PosInfinity, nil
		}
		return d, nil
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

func scanDecimalDigits[T string | []byte](s T, i int) (T, int) {
	start := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return s[start:i], i
}

func trimLeadingZeros[T string | []byte](digits T) T {
	for len(digits) > 0 && digits[0] == '0' {
		digits = digits[1:]
	}
	return digits
}

func trimTrailingZeros[T string | []byte](digits T) T {
	for len(digits) > 0 && digits[len(digits)-1] == '0' {
		digits = digits[:len(digits)-1]
	}
	return digits
}

func parseFiniteDecimal[T string | []byte](s T, mode parseMode) (Decimal, error) {
	i := 0
	negative := false
	if s[0] == '+' || s[0] == '-' {
		negative = s[0] == '-'
		i++
	}
	integer, i := scanDecimalDigits(s, i)
	plainInteger := i == len(s)
	var fraction T
	if i < len(s) && s[i] == '.' {
		fraction, i = scanDecimalDigits(s, i+1)
	}
	if len(integer) == 0 && len(fraction) == 0 {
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
		// Keep checking digits after saturation to reject malformed suffixes
		// without overflowing int64.
		const maxParsedExp = 1 << 50
		for ; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
			if parsedExp < maxParsedExp {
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

	// Only the significant digits need storage, regardless of the input length.
	integer = trimLeadingZeros(integer)
	fraction = trimTrailingZeros(fraction)
	if len(integer) == 0 && len(fraction) == 0 {
		return WithSign(Zero, negative), nil
	}
	totalExp := parsedExp + int64(len(integer))
	if len(integer) == 0 {
		trimmed := trimLeadingZeros(fraction)
		totalExp -= int64(len(fraction) - len(trimmed))
		fraction = trimmed
	} else if len(fraction) == 0 {
		integer = trimTrailingZeros(integer)
	}
	// Check the range before copying the coefficient. Only full integer
	// digits can represent a stored value outside the Intl range.
	exact := mode == exactDecimal || (mode == storedNumber && plainInteger)
	switch {
	case exact:
		if totalExp > math.MaxInt32 || totalExp < math.MinInt32 {
			return Decimal{}, ErrInvalidDecimal
		}
	case totalExp > 309:
		return intlOverflow(negative, mode)
	case totalExp < -323:
		return WithSign(Zero, negative), nil
	case totalExp == 309:
		if hi, _ := mvBounds(); compareCoefficient(integer, fraction, hi) >= 0 {
			return intlOverflow(negative, mode)
		}
	case totalExp == -323:
		if _, lo := mvBounds(); compareCoefficient(integer, fraction, lo) <= 0 {
			return WithSign(Zero, negative), nil
		}
	}
	d := Decimal{negative: negative, exp: int32(totalExp)} // #nosec G115 -- exact or Intl bounds checked above.
	digits := d.makeDigits(len(integer) + len(fraction))
	copy(digits, integer)
	copy(digits[len(integer):], fraction)
	return d, nil
}

// Compare normalized digits at the same exponent without joining the two spans.
func compareCoefficient[T string | []byte](integer, fraction T, bound string) int {
	// Direct string comparisons let Go compare byte slices without copying them.
	compare := func(digits T, limit string) int {
		if string(digits) == limit {
			return 0
		}
		if string(digits) < limit {
			return -1
		}
		return 1
	}
	n := min(len(integer), len(bound))
	if cmp := compare(integer, bound[:n]); cmp != 0 {
		return cmp
	}
	return compare(fraction, bound[n:])
}

func intlOverflow(negative bool, mode parseMode) (Decimal, error) {
	if mode == storedNumber {
		return Decimal{}, ErrStoredOverflow
	}
	return WithSign(PosInfinity, negative), nil
}

func overflowsIntl(exp int64, digits []byte) bool {
	if exp != 309 {
		return exp > 309
	}
	hi, _ := mvBounds()
	return string(digits) >= hi
}
