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
	if v.number == 0 {
		return literals["0"]
	}
	var buf [32]byte
	key := strconv.AppendFloat(buf[:0], v.number, 'f', -1, 64)
	return literals[string(key)]
}

func (v Value) magnitude() numberformat.Value {
	return numberformat.Float(math.Abs(v.number))
}

func (v Value) pluralValue() pluralrules.Value {
	return pluralrules.Float(v.number)
}
