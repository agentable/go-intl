package relativetimeformat

import (
	"math"
	"strconv"

	"github.com/agentable/go-intl/numberformat"
	"github.com/agentable/go-intl/pluralrules"
)

// Value is an opaque ECMAScript Number input for RelativeTimeFormat methods.
type Value struct {
	number float64
	sign   float64 // ±1 keeps both signed zeros distinct from the zero Value.
}

// Int converts value to the same ECMAScript Number observed by native Intl.
func Int(value int64) Value {
	return Float(float64(value))
}

// Uint converts value to the same ECMAScript Number observed by native Intl.
func Uint(value uint64) Value {
	return Float(float64(value))
}

// Float returns a float64 relative-time value.
func Float(value float64) Value {
	return Value{number: value, sign: math.Copysign(1, value)}
}

func (v Value) literal(literals map[string]string) string {
	// ECMAScript Number::toString collapses both signed zeros to "0".
	switch v.number {
	case 0:
		return literals["0"]
	case 1:
		return literals["1"]
	case -1:
		return literals["-1"]
	case 2:
		return literals["2"]
	case -2:
		return literals["-2"]
	}
	var buf [32]byte
	key := strconv.AppendFloat(buf[:0], v.number, 'f', -1, 64)
	return literals[string(key)]
}

const maxSafeRelInt = float64(1 << 53)

func (v Value) magnitude() numberformat.Value {
	abs := math.Abs(v.number)
	if abs < maxSafeRelInt && math.Trunc(abs) == abs {
		return numberformat.Int(int64(abs))
	}
	return numberformat.Float(abs)
}

func (v Value) pluralValue() pluralrules.Value {
	abs := math.Abs(v.number)
	if abs < maxSafeRelInt && math.Trunc(abs) == abs {
		return pluralrules.Int(int64(v.number))
	}
	return pluralrules.Float(v.number)
}
