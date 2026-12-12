package decimal

import (
	"math/big"
	"slices"
)

var roundingIncrements = [...]int{1, 2, 5, 10, 20, 25, 50, 100, 200, 250, 500, 1000, 2000, 2500, 5000}

func RoundingIncrements() []int {
	return slices.Clone(roundingIncrements[:])
}

func IsValidRoundingIncrement(inc int) bool {
	return slices.Contains(roundingIncrements[:], inc)
}

// QuantizeToIncrement rounds an unsigned value to a multiple of increment × 10^exp.
func QuantizeToIncrement(x Decimal, increment int, exp int32, mode RoundingMode) Decimal {
	if !x.IsFinite() || !IsValidRoundingIncrement(increment) {
		return x
	}
	shift := int64(x.inner.Exponent) - int64(exp)
	// Every supported increment divides 10^4. Larger shifts are exact, even
	// for exponents too large to materialize as a power of ten.
	if shift >= 4 || shift >= 0 && increment == 1 {
		return x
	}
	step := big.NewInt(int64(increment))
	count := x.inner.Coeff.MathBigInt()
	divisor := step
	switch {
	case shift > 0:
		count.Mul(count, powerOfTen(shift))
	case shift < 0:
		// Below one tenth of a step only expansion can reach the first multiple.
		if -shift > x.inner.NumDigits() {
			if mode == RoundExpand && !x.IsZero() {
				return New(false, step, exp)
			}
			return New(false, nil, exp)
		}
		divisor = powerOfTen(-shift)
		divisor.Mul(divisor, step)
	}
	var remainder big.Int
	count.QuoRem(count, divisor, &remainder)
	if remainder.Sign() == 0 {
		if shift >= 0 {
			return x
		}
	} else if roundUp(mode, count, &remainder, divisor) {
		count.Add(count, big.NewInt(1))
	}
	return New(false, count.Mul(count, step), exp)
}

func powerOfTen(exp int64) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(exp), nil)
}
