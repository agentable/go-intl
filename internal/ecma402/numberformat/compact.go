package ecma402nf

import (
	"github.com/agentable/go-intl/internal/decimal"
	cldrpattern "github.com/agentable/go-intl/internal/pattern"
)

type CompactExponentLookup func(magnitude int) (exponent int, ok bool)

// FormatCompact returns the formatted mantissa and the pattern magnitude after
// rounding. Magnitude zero selects the ordinary decimal fallback.
func FormatCompact(d decimal.Decimal, options ResolvedDigitOptions, lookup CompactExponentLookup) (string, int) {
	var scratch [64]byte
	out, magnitude := FormatCompactAppend(scratch[:0], d, options, lookup)
	return string(out), magnitude
}

// FormatCompactAppend appends the formatted mantissa to dst and returns the
// pattern magnitude after rounding without intermediate string allocations.
func FormatCompactAppend(dst []byte, d decimal.Decimal, options ResolvedDigitOptions, lookup CompactExponentLookup) ([]byte, int) {
	result, ok := computeExponentAppend(dst, d, options, compactExponentForMagnitude(lookup))
	if !ok {
		result.magnitude = 0
	}
	return result.appendMantissa(dst, d, options), result.magnitude
}

func compactExponentForMagnitude(lookup CompactExponentLookup) exponentForMagnitude {
	return func(magnitude int) (int, bool) {
		if magnitude < cldrpattern.MinCompactMagnitude || lookup == nil {
			return 0, false
		}
		return lookup(magnitude)
	}
}
