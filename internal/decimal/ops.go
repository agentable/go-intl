package decimal

// Abs returns d without a sign.
func Abs(d Decimal) Decimal {
	d.negative = false
	return d
}

// Neg returns d with its sign flipped. Zero is returned unchanged, so no
// negative zero is produced.
func Neg(d Decimal) Decimal {
	if d.IsZero() {
		return d
	}
	d.negative = !d.negative
	return d
}

// WithSign returns d with the requested sign, including for zero.
func WithSign(d Decimal, negative bool) Decimal {
	d.negative = negative
	return d
}

// Scale10 returns d multiplied by 10^exp.
func Scale10(d Decimal, exp int32) Decimal {
	if !d.IsFinite() || d.IsZero() {
		return d
	}
	d.exp += exp
	return d
}
