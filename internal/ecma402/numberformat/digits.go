package ecma402nf

import "github.com/agentable/go-intl/internal/decimal"

// DigitOptions is the resolved ECMA-402 digit-formatting state consumed by
// FormatNumericToString-style operations.
type DigitOptions struct {
	MinimumIntegerDigits     int
	MinimumFractionDigits    int
	MaximumFractionDigits    int
	MinimumSignificantDigits int
	MaximumSignificantDigits int
	RoundingIncrement        int
	RoundingMode             decimal.RoundingMode
	RoundingPriority         string
	TrailingZeroDisplay      string
}

// FormattedNumeric is the result of ECMA-402 FormatNumericToString.
type FormattedNumeric struct {
	Formatted string
	Rounded   decimal.Decimal
}

// FormatNumericToString applies ECMA-402 digit rounding and zero-padding to d.
func FormatNumericToString(d decimal.Decimal, resolved ResolvedDigitOptions) FormattedNumeric {
	if !d.IsFinite() {
		return FormattedNumeric{Formatted: d.String(), Rounded: d}
	}
	var scratch [64]byte
	formatted, rounded := FormatNumericAppend(scratch[:0], d, resolved)
	return FormattedNumeric{Formatted: string(formatted), Rounded: rounded}
}

// FormatNumericAppend appends the ECMA-402 formatted numeric string (including
// leading '-' when negative, including negative zero) to dst and returns the
// extended buffer and the rounded decimal.
func FormatNumericAppend(dst []byte, d decimal.Decimal, resolved ResolvedDigitOptions) ([]byte, decimal.Decimal) {
	if !d.IsFinite() {
		return d.AppendString(dst), d
	}
	opts := resolved.DigitOptions
	roundingType := resolved.RoundingType
	switch roundingType {
	case RoundingTypeMorePrecision:
		fixedRounded, fixedNeg := roundFixed(d, opts)
		sigRounded, sigNeg := roundSignificant(d, opts)
		fixedIsMorePrecise := -opts.MaximumFractionDigits < significantRoundingMagnitude(sigRounded, opts)
		if fixedIsMorePrecise {
			return appendFixed(dst, fixedRounded, fixedNeg, opts)
		}
		return appendSignificant(dst, sigRounded, sigNeg, opts)
	case RoundingTypeLessPrecision:
		fixedRounded, fixedNeg := roundFixed(d, opts)
		sigRounded, sigNeg := roundSignificant(d, opts)
		fixedIsMorePrecise := -opts.MaximumFractionDigits < significantRoundingMagnitude(sigRounded, opts)
		if !fixedIsMorePrecise {
			return appendFixed(dst, fixedRounded, fixedNeg, opts)
		}
		return appendSignificant(dst, sigRounded, sigNeg, opts)
	case RoundingTypeSignificantDigits:
		rounded, negative := roundSignificant(d, opts)
		return appendSignificant(dst, rounded, negative, opts)
	case RoundingTypeFractionDigits:
	}
	rounded, negative := roundFixed(d, opts)
	return appendFixed(dst, rounded, negative, opts)
}

// FormatDecimal is the public typed bridge for callers that only need the
// formatted string.
func FormatDecimal(d decimal.Decimal, opts ResolvedDigitOptions) string {
	return FormatNumericToString(d, opts).Formatted
}

// significantRoundingMagnitude is ToRawPrecision's [[RoundingMagnitude]] = e-p+1,
// where p is the maximum significant digits and e is the decimal exponent of the
// most significant digit of the rounded value (0 when the value rounds to zero).
func significantRoundingMagnitude(sigRounded decimal.Decimal, opts DigitOptions) int {
	e := 0
	if !sigRounded.IsZero() {
		e = int(sigRounded.Exp() - 1)
	}
	return e - opts.MaximumSignificantDigits + 1
}

func appendFixed(dst []byte, rounded decimal.Decimal, negative bool, opts DigitOptions) ([]byte, decimal.Decimal) {
	if negative {
		dst = append(dst, '-')
	}
	dst = rounded.AppendUnsigned(
		dst,
		opts.MinimumIntegerDigits,
		opts.MinimumFractionDigits,
		opts.TrailingZeroDisplay == "stripIfInteger",
	)
	return dst, signedDecimal(rounded, negative)
}

func appendSignificant(dst []byte, rounded decimal.Decimal, negative bool, opts DigitOptions) ([]byte, decimal.Decimal) {
	if negative {
		dst = append(dst, '-')
	}
	var minFrac int
	if rounded.IsZero() {
		minFrac = max(0, opts.MinimumSignificantDigits-1)
	} else {
		minFrac = max(0, max(rounded.SignificantDigitCount(), opts.MinimumSignificantDigits)-int(rounded.Exp()))
	}
	dst = rounded.AppendUnsigned(
		dst,
		opts.MinimumIntegerDigits,
		minFrac,
		opts.TrailingZeroDisplay == "stripIfInteger",
	)
	return dst, signedDecimal(rounded, negative)
}

func roundFixed(d decimal.Decimal, opts DigitOptions) (decimal.Decimal, bool) {
	unsigned, negative := unsignedDecimal(d)
	mode := decimal.UnsignedRoundingMode(opts.RoundingMode, negative)
	scale := -int32(opts.MaximumFractionDigits) // #nosec G115 -- validated to ECMA-402 fraction digit range before construction.
	rounded := decimal.QuantizeToIncrement(unsigned, opts.RoundingIncrement, scale, mode)
	return rounded, negative
}

func roundSignificant(d decimal.Decimal, opts DigitOptions) (decimal.Decimal, bool) {
	unsigned, negative := unsignedDecimal(d)
	if unsigned.IsZero() || unsigned.SignificantDigitCount() <= opts.MaximumSignificantDigits {
		return unsigned, negative
	}
	mode := decimal.UnsignedRoundingMode(opts.RoundingMode, negative)
	scale := unsigned.Exp() - 1 - int32(opts.MaximumSignificantDigits) + 1 // #nosec G115 -- validated significant digit range is 1..21.
	return decimal.QuantizeToIncrement(unsigned, 1, scale, mode), negative
}

func unsignedDecimal(d decimal.Decimal) (decimal.Decimal, bool) {
	return decimal.Abs(d), d.Negative()
}

func signedDecimal(d decimal.Decimal, negative bool) decimal.Decimal {
	if !negative {
		return d
	}
	return decimal.WithSign(d, true)
}
