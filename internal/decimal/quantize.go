package decimal

import (
	"slices"
	"strconv"
)

var roundingIncrements = [...]int{1, 2, 5, 10, 20, 25, 50, 100, 200, 250, 500, 1000, 2000, 2500, 5000}

func RoundingIncrements() []int {
	return slices.Clone(roundingIncrements[:])
}

func IsValidRoundingIncrement(inc int) bool {
	return slices.Contains(roundingIncrements[:], inc)
}

// roundWindow is the digit window modified by rounding: every sanctioned
// increment and its double divide 10^5.
const (
	roundWindow = 5
	roundBase   = 100000
)

// QuantizeToIncrement rounds an unsigned value to a multiple of increment × 10^exp.
func QuantizeToIncrement(x Decimal, increment int, exp int32, mode RoundingMode) Decimal {
	if !x.IsFinite() || !IsValidRoundingIncrement(increment) {
		return x
	}
	x.negative = false
	if x.IsZero() {
		return Zero
	}
	digits := x.digits()
	n := len(digits)
	k64 := int64(x.exp) - int64(exp)
	// Every sanctioned increment divides 10^4; larger shifts are already exact multiples.
	if k64 >= int64(n) && (increment == 1 || k64-int64(n) >= 4) {
		return x
	}
	var k int
	if k64 < 0 {
		k = -1
	} else {
		k = int(k64)
	}
	low, q, up := roundDecide(digits, k, increment, mode)
	if k >= n && q == 0 {
		return x
	}
	v := low - q
	if up {
		v += increment
	}
	if k <= roundWindow {
		if v == 0 {
			return Zero
		}
		var buf [8]byte
		t := strconv.AppendInt(buf[:0], int64(v), 10)
		var out Decimal
		out.setDigits(t, exp+int32(len(t))) // #nosec G115 -- len(t) <= 6.
		return out
	}
	// Replace the last roundWindow digits of the k-digit prefix with v and
	// propagate any carry into the preceding digits.
	var stackBuf [64]byte
	var b []byte
	if k <= len(stackBuf) {
		b = stackBuf[:k]
	} else {
		b = make([]byte, k)
	}
	copied := copy(b, digits)
	for j := copied; j < k; j++ {
		b[j] = '0'
	}
	carry := v >= roundBase
	if carry {
		v -= roundBase
	}
	for j := k - 1; j >= k-roundWindow; j-- {
		b[j] = byte('0' + v%10)
		v /= 10
	}
	newExp := x.exp
	if carry {
		j := k - roundWindow - 1
		for ; j >= 0 && b[j] == '9'; j-- {
			b[j] = '0'
		}
		if j >= 0 {
			b[j]++
		} else {
			b[0] = '1'
			newExp++
		}
	}
	var out Decimal
	out.setDigits(b, newExp)
	return out
}

// roundDecide decides how trimmed digits d₁…dₙ round to their first k digits in
// multiples of inc. low is the integer value of the last up-to-5 digits of that
// k-digit prefix (trailing zeros past n), q = low % inc, and up reports whether
// to round up to the next multiple.
func roundDecide(digits []byte, k, inc int, mode RoundingMode) (low, q int, up bool) {
	n := len(digits)
	for j := max(k-roundWindow, 0); j < k; j++ {
		low *= 10
		if j < n {
			low += int(digits[j] - '0')
		}
	}
	q = low % inc
	dropped := k < n
	if !dropped && q == 0 {
		return 0, 0, false
	}
	switch mode {
	case RoundTrunc, RoundFloor:
		return low, q, false
	case RoundExpand, RoundCeil:
		return low, q, true
	case RoundHalfCeil, RoundHalfFloor, RoundHalfExpand, RoundHalfTrunc, RoundHalfEven:
	}
	// Compare distance to lower multiple (q + f) against upper multiple (inc - q - f),
	// i.e. the sign of 2*q + 2*f - inc where f ∈ [0, 1) is the dropped fraction.
	var c int
	switch {
	case !dropped:
		c = 2*q - inc
	case 2*q >= inc:
		c = 1
	case 2*q+1 < inc:
		c = -1
	case k < 0:
		c = -1 // f < 0.1
	default: // compare f against 0.5
		c = int(digits[k]) - '5'
		if c == 0 && n > k+1 {
			c = 1
		}
	}
	switch {
	case c > 0:
		up = true
	case c < 0:
	case mode == RoundHalfExpand || mode == RoundHalfCeil:
		up = true
	case mode == RoundHalfEven:
		up = (low-q)/inc%2 == 1
	}
	return low, q, up
}
