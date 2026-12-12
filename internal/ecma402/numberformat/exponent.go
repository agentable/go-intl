package ecma402nf

import "github.com/agentable/go-intl/internal/decimal"

// exponentForMagnitude maps a base-10 magnitude to a notation exponent. ok=false
// means the notation does not apply at that magnitude (e.g. compact below its
// smallest generated key), in which case the caller falls back to standard.
type exponentForMagnitude func(magnitude int) (exponent int, ok bool)

type exponentResult struct {
	exponent  int
	magnitude int
	preview   string
}

// computeExponent rounds the signed mantissa so directed rounding also governs
// the carry check. A carry can change the compact pattern without changing the
// exponent. Only a new exponent invalidates the formatted mantissa.
func computeExponent(d decimal.Decimal, digitOptions ResolvedDigitOptions, toExponent exponentForMagnitude) (exponentResult, bool) {
	abs := decimal.Abs(d)
	if abs.IsZero() {
		exponent, ok := toExponent(0)
		return exponentResult{exponent: exponent}, ok
	}
	mag, err := decimal.Log10Floor(abs)
	if err != nil {
		return exponentResult{}, false
	}
	magnitude := int(mag)
	exponent, ok := toExponent(magnitude)
	if !ok {
		exponent = 0
	}
	scaled := decimal.Scale10(d, -int32(exponent)) // #nosec G115 -- notation exponents come from Log10Floor int32 / small generated keys.
	preview := FormatNumericToString(scaled, digitOptions)
	result := exponentResult{exponent: exponent, magnitude: magnitude, preview: preview.Formatted}
	rounded := decimal.Abs(preview.Rounded)
	if rounded.IsZero() {
		return result, ok
	}
	roundedMagnitude, err := decimal.Log10Floor(rounded)
	if err != nil || int(roundedMagnitude) == magnitude-exponent {
		return result, ok
	}
	if nextExponent, nextOK := toExponent(magnitude + 1); nextOK {
		result.magnitude++
		if nextExponent != exponent {
			result.exponent = nextExponent
			result.preview = ""
		}
		return result, true
	}
	return result, ok
}

func (r exponentResult) mantissa(d decimal.Decimal, options ResolvedDigitOptions) string {
	if r.preview != "" {
		return r.preview
	}
	scaled := decimal.Scale10(d, -int32(r.exponent)) // #nosec G115 -- bounded by Log10Floor or compact data.
	return FormatDecimal(scaled, options)
}

// FormatScientific returns the formatted mantissa and its final exponent.
func FormatScientific(d decimal.Decimal, options ResolvedDigitOptions, engineering bool) (string, int, bool) {
	result, ok := computeExponent(d, options, scientificExponentForMagnitude(engineering))
	if !ok {
		return "", 0, false
	}
	return result.mantissa(d, options), result.exponent, true
}

// ScientificExponent returns the decimal exponent used by scientific and
// engineering notation, including the post-rounding carry recheck.
func ScientificExponent(d decimal.Decimal, digitOptions ResolvedDigitOptions, engineering bool) (int, bool) {
	result, ok := computeExponent(d, digitOptions, scientificExponentForMagnitude(engineering))
	return result.exponent, ok
}

func scientificExponentForMagnitude(engineering bool) exponentForMagnitude {
	return func(magnitude int) (int, bool) {
		if engineering {
			return magnitude - positiveMod(magnitude, 3), true
		}
		return magnitude, true
	}
}

func positiveMod(n, mod int) int {
	out := n % mod
	if out < 0 {
		out += mod
	}
	return out
}
