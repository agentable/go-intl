package ecma402nf

import (
	"github.com/agentable/go-intl/internal/decimal"
	"github.com/agentable/go-intl/internal/ecma402"
)

// ValidateRange rejects the first NaN without disclosing the other endpoint.
func ValidateRange(owner, loc string, start, end decimal.Decimal) error {
	var name string
	switch {
	case start.IsNaN():
		name = "start"
	case end.IsNaN():
		name = "end"
	default:
		return nil
	}
	return ecma402.InvalidValueErrorExpected(owner, name, "NaN", loc, "a numeric value other than NaN", decimal.ErrInvalidDecimal)
}
