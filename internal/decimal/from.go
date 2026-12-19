package decimal

import (
	"fmt"
	"math"
	"math/big"
	"math/bits"
	"strconv"
)

const (
	wordDigits      = 9 + 10*(bits.UintSize/64)
	wordPow    uint = 1e9 * (1 + (1e10-1)*(bits.UintSize/64))
)

// New constructs a finite Decimal equal to (-1)^negative × |coeff| × 10^exp.
func New(negative bool, coeff *big.Int, exp int32) Decimal {
	if coeff == nil {
		return Decimal{negative: negative}
	}
	neg := negative || coeff.Sign() < 0
	if coeff.Sign() == 0 {
		return Decimal{negative: neg}
	}
	var d Decimal
	d.negative = neg
	if coeff.IsUint64() {
		var buf [20]byte
		raw := strconv.AppendUint(buf[:0], coeff.Uint64(), 10)
		d.setDigits(raw, exp+int32(len(raw))) // #nosec G115 -- len(raw) <= 20.
		return d
	}
	setBigIntDigits(&d, coeff, exp)
	return d
}

// FromDigits constructs a finite Decimal directly from significant ASCII digits
// and decimal-point exponent (value = (-1)^negative × 0.digits × 10^exp).
func FromDigits(negative bool, digits []byte, exp int32) Decimal {
	var d Decimal
	d.negative = negative
	d.setDigits(digits, exp)
	return d
}

func FromInt64(n int64) Decimal {
	if n == 0 {
		return Zero
	}
	neg := n < 0
	var u uint64
	if neg {
		u = uint64(-n)
	} else {
		u = uint64(n)
	}
	var d Decimal
	d.negative = neg
	var buf [20]byte
	raw := strconv.AppendUint(buf[:0], u, 10)
	d.setDigits(raw, int32(len(raw))) // #nosec G115 -- len(raw) <= 20.
	return d
}

// FromUint64 returns a finite Decimal for n.
func FromUint64(n uint64) Decimal {
	if n == 0 {
		return Zero
	}
	var d Decimal
	var buf [20]byte
	raw := strconv.AppendUint(buf[:0], n, 10)
	d.setDigits(raw, int32(len(raw))) // #nosec G115 -- len(raw) <= 20.
	return d
}

// FromBigInt returns a finite Decimal for n. Nil means zero.
func FromBigInt(n *big.Int) Decimal {
	if n == nil || n.Sign() == 0 {
		return Zero
	}
	var d Decimal
	d.negative = n.Sign() < 0
	if n.IsUint64() {
		var buf [20]byte
		raw := strconv.AppendUint(buf[:0], n.Uint64(), 10)
		d.setDigits(raw, int32(len(raw))) // #nosec G115 -- len(raw) <= 20.
		return d
	}
	setBigIntDigits(&d, n, 0)
	return d
}

func setBigIntDigits(d *Decimal, n *big.Int, exp int32) {
	w := n.Bits()
	if len(w) <= 8 {
		var q [8]big.Word
		var buf [8 * 20]byte
		count, pos := copy(q[:], w), len(buf)
		for count > 0 {
			var rem uint
			for j := count - 1; j >= 0; j-- {
				var x uint
				x, rem = bits.Div(rem, uint(q[j]), wordPow)
				q[j] = big.Word(x)
			}
			for count > 0 && q[count-1] == 0 {
				count--
			}
			for k := 0; k < wordDigits && (count > 0 || rem > 0); k++ {
				pos--
				buf[pos] = byte('0' + rem%10)
				rem /= 10
			}
		}
		raw := buf[pos:]
		d.setDigits(raw, exp+int32(len(raw))) // #nosec G115 -- len(raw) <= 160.
		return
	}
	raw := n.Append(nil, 10)
	if len(raw) > 0 && raw[0] == '-' {
		raw = raw[1:]
	}
	d.setDigits(raw, exp+int32(len(raw))) // #nosec G115 -- caller bounds exponent.
}

func FromFloat64(f float64) Decimal {
	neg := math.Signbit(f)
	switch {
	case math.IsNaN(f):
		return NaNValue
	case math.IsInf(f, 1):
		return PosInfinity
	case math.IsInf(f, -1):
		return NegInfinity
	case f == 0:
		return Decimal{negative: neg}
	}
	a := math.Abs(f)
	var d Decimal
	d.negative = neg
	if a < 1<<53 && a == math.Trunc(a) {
		var buf [20]byte
		raw := strconv.AppendUint(buf[:0], uint64(a), 10)
		d.setDigits(raw, int32(len(raw))) // #nosec G115 -- len(raw) <= 20.
		return d
	}
	var buf [32]byte
	b := strconv.AppendFloat(buf[:0], a, 'e', -1, 64)
	i := len(b) - 1
	e, unit := 0, 1
	for ; b[i] != '+' && b[i] != '-'; i-- {
		e += int(b[i]-'0') * unit
		unit *= 10
	}
	if b[i] == '-' {
		e = -e
	}
	n := i - 1 // index of 'e'
	if n > 1 {
		copy(b[1:], b[2:n])
		n--
	}
	d.setDigits(b[:n], int32(e+1)) // #nosec G115 -- float64 exponent in [-324, 309].
	return d
}

func ParseString(s string) (Decimal, error) {
	switch s {
	case "NaN":
		return NaNValue, nil
	case "Infinity", "+Infinity":
		return PosInfinity, nil
	case "-Infinity":
		return NegInfinity, nil
	}
	if s == "" {
		return Decimal{}, fmt.Errorf("decimal: parse %q: %w", s, ErrInvalidDecimal)
	}
	i := 0
	neg := false
	if s[0] == '+' || s[0] == '-' {
		neg = s[0] == '-'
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
		return Decimal{}, fmt.Errorf("decimal: parse %q: %w", s, ErrInvalidDecimal)
	}
	const maxParsedExp = 1 << 50
	var parsedExp int64
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		expNeg := false
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			expNeg = s[i] == '-'
			i++
		}
		if i == len(s) || s[i] < '0' || s[i] > '9' {
			return Decimal{}, fmt.Errorf("decimal: parse %q: %w", s, ErrInvalidDecimal)
		}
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
		return Decimal{}, fmt.Errorf("decimal: parse %q: %w", s, ErrInvalidDecimal)
	}
	if len(digits) == 0 {
		return Decimal{negative: neg}, nil
	}
	totalExp := exp + parsedExp
	if totalExp > math.MaxInt32 || totalExp < math.MinInt32 {
		return Decimal{}, fmt.Errorf("decimal: parse %q: %w", s, ErrInvalidDecimal)
	}
	var d Decimal
	d.negative = neg
	d.setDigits(digits, int32(totalExp)) // #nosec G115 -- checked within int32 above.
	return d, nil
}
