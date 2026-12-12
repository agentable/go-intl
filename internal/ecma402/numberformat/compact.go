package ecma402nf

import (
	"github.com/agentable/go-intl/internal/decimal"
)

const (
	MinCompactMagnitude = 3
	MaxCompactMagnitude = 14
)

type CompactExponentLookup func(magnitude int) (exponent int, ok bool)

// FormatCompact returns the formatted mantissa and the pattern magnitude after
// rounding. Magnitude zero selects the ordinary decimal fallback.
func FormatCompact(d decimal.Decimal, options ResolvedDigitOptions, lookup CompactExponentLookup) (string, int) {
	result, ok := computeExponent(d, options, compactExponentForMagnitude(lookup))
	if !ok {
		result.magnitude = 0
	}
	return result.mantissa(d, options), result.magnitude
}

func compactExponentForMagnitude(lookup CompactExponentLookup) exponentForMagnitude {
	return func(magnitude int) (int, bool) {
		if magnitude < MinCompactMagnitude || lookup == nil {
			return 0, false
		}
		return lookup(magnitude)
	}
}
