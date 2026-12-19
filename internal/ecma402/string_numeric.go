package ecma402

import (
	"math/big"
	"sync"

	"github.com/agentable/go-intl/internal/decimal"
)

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

// parseFiniteIntlDecimal validates and parses a StringNumericLiteral decimal
// in a single pass with zero heap allocations for ordinary inputs.
func parseFiniteIntlDecimal(s string) (decimal.Decimal, error) {
	if s == "" {
		return decimal.Decimal{}, decimal.ErrInvalidDecimal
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
		return decimal.Decimal{}, decimal.ErrInvalidDecimal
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
			return decimal.Decimal{}, decimal.ErrInvalidDecimal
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
		return decimal.Decimal{}, decimal.ErrInvalidDecimal
	}
	// Trim trailing zeros.
	for len(digits) > 0 && digits[len(digits)-1] == '0' {
		digits = digits[:len(digits)-1]
	}
	if len(digits) == 0 {
		return decimal.WithSign(decimal.Zero, negative), nil
	}
	// totalExp is the decimal point position (magnitude + 1).
	totalExp := exp + parsedExp
	switch {
	case totalExp > 309:
		return decimal.WithSign(decimal.PosInfinity, negative), nil
	case totalExp < -323:
		return decimal.WithSign(decimal.Zero, negative), nil
	case totalExp == 309:
		if hi, _ := mvBounds(); compareDigitStrings(digits, hi) >= 0 {
			return decimal.WithSign(decimal.PosInfinity, negative), nil
		}
	case totalExp == -323:
		if _, lo := mvBounds(); compareDigitStrings(digits, lo) <= 0 {
			return decimal.WithSign(decimal.Zero, negative), nil
		}
	}
	return decimal.FromDigits(negative, digits, int32(totalExp)), nil // #nosec G115 -- bounded to [-323, 309].
}

func clampIntlDecimal(d decimal.Decimal) decimal.Decimal {
	if !d.IsFinite() || d.IsZero() {
		return d
	}
	exp := d.Exp()
	switch {
	case exp > 309:
		return decimal.WithSign(decimal.PosInfinity, d.Negative())
	case exp < -323:
		return decimal.WithSign(decimal.Zero, d.Negative())
	case exp == 309:
		var buf [64]byte
		digits := d.AppendDigits(buf[:0])
		if hi, _ := mvBounds(); compareDigitStrings(digits, hi) >= 0 {
			return decimal.WithSign(decimal.PosInfinity, d.Negative())
		}
	case exp == -323:
		var buf [64]byte
		digits := d.AppendDigits(buf[:0])
		if _, lo := mvBounds(); compareDigitStrings(digits, lo) <= 0 {
			return decimal.WithSign(decimal.Zero, d.Negative())
		}
	}
	return d
}

// compareDigitStrings compares two trimmed significant digit sequences as
// fractions 0.a vs 0.b (lexicographic byte comparison).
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
