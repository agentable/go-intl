package decimal

import "fmt"

func Log10Floor(x Decimal) (int32, error) {
	if !x.IsFinite() || x.Sign() <= 0 {
		return 0, fmt.Errorf("decimal: log10 domain for %s: %w", x.String(), ErrLog10Domain)
	}
	return x.exp - 1, nil
}
