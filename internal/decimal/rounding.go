package decimal

import "fmt"

type RoundingMode string

const (
	RoundCeil       RoundingMode = "ceil"
	RoundFloor      RoundingMode = "floor"
	RoundExpand     RoundingMode = "expand"
	RoundTrunc      RoundingMode = "trunc"
	RoundHalfCeil   RoundingMode = "halfCeil"
	RoundHalfFloor  RoundingMode = "halfFloor"
	RoundHalfExpand RoundingMode = "halfExpand"
	RoundHalfTrunc  RoundingMode = "halfTrunc"
	RoundHalfEven   RoundingMode = "halfEven"
)

var roundingModeNames = [...]RoundingMode{
	RoundCeil,
	RoundFloor,
	RoundExpand,
	RoundTrunc,
	RoundHalfCeil,
	RoundHalfFloor,
	RoundHalfExpand,
	RoundHalfTrunc,
	RoundHalfEven,
}

// RoundingModeNames returns the accepted names in option diagnostic order.
func RoundingModeNames() []string {
	names := make([]string, len(roundingModeNames))
	for i, mode := range roundingModeNames {
		names[i] = string(mode)
	}
	return names
}

func (m RoundingMode) String() string {
	for _, mode := range roundingModeNames {
		if m == mode {
			return string(m)
		}
	}
	return "unknown"
}

func ParseRoundingMode(s string) (RoundingMode, error) {
	for _, mode := range roundingModeNames {
		if s == string(mode) {
			return mode, nil
		}
	}
	return "", fmt.Errorf("decimal: invalid rounding mode %q: %w", s, ErrInvalidDecimal)
}

func UnsignedRoundingMode(mode RoundingMode, isNegative bool) RoundingMode {
	if isNegative {
		switch mode {
		case RoundCeil, RoundTrunc:
			return RoundTrunc
		case RoundFloor, RoundExpand:
			return RoundExpand
		case RoundHalfCeil, RoundHalfTrunc:
			return RoundHalfTrunc
		case RoundHalfFloor, RoundHalfExpand:
			return RoundHalfExpand
		case RoundHalfEven:
			return RoundHalfEven
		}
	}
	switch mode {
	case RoundCeil, RoundExpand:
		return RoundExpand
	case RoundFloor, RoundTrunc:
		return RoundTrunc
	case RoundHalfCeil, RoundHalfExpand:
		return RoundHalfExpand
	case RoundHalfFloor, RoundHalfTrunc:
		return RoundHalfTrunc
	case RoundHalfEven:
		return RoundHalfEven
	}
	return RoundHalfEven
}
