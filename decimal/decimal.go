// Package decimal provides the shared exact base-10 numeric value type
// consumed by numberformat and pluralrules.
//
// It carries zero CLDR data so applications can parse a decimal string once and
// pass the same Value to both PluralRules and NumberFormat.
package decimal

import (
	"errors"
	"math/big"
	"strconv"

	intl "github.com/agentable/go-intl"
	internaldecimal "github.com/agentable/go-intl/internal/decimal"
)

// Value is an immutable ECMA-402 mathematical numeric input (finite decimal,
// arbitrary-precision integer, ±Infinity, or NaN). The zero Value represents 0.
type Value internaldecimal.Input

// Int returns a Value for a signed 64-bit integer.
func Int(v int64) Value {
	return Value(internaldecimal.Signed(v))
}

// Uint returns a Value for an unsigned 64-bit integer.
func Uint(v uint64) Value {
	return Value(internaldecimal.Unsigned(v))
}

// Float returns a Value for a float64 (preserving -0, NaN, and ±Infinity).
func Float(v float64) Value {
	return Value(internaldecimal.FromFloat64(v).Input())
}

// BigInt returns a Value for an arbitrary-precision integer (nil means 0).
func BigInt(v *big.Int) Value {
	return Value(internaldecimal.FromBigInt(v).Input())
}

// Parse parses an ECMA-402 numeric string (decimal, binary, octal, hexadecimal,
// Infinity, or NaN). Overflow becomes signed infinity and underflow becomes
// signed zero. Use [Value.UnmarshalText] to restore stored large integers.
func Parse(s string) (Value, error) {
	d, err := internaldecimal.ParseIntl(s)
	if err != nil {
		return Value{}, invalidValue(s, err)
	}
	return Value(d.Input()), nil
}

// Int64 returns the underlying int64 if Value was constructed with [Int].
func (v Value) Int64() (int64, bool) {
	return internaldecimal.Input(v).Int64()
}

// Uint64 returns the underlying uint64 if Value was constructed with [Uint].
func (v Value) Uint64() (uint64, bool) {
	return internaldecimal.Input(v).Uint64()
}

// AppendText appends the canonical text of v to dst. Integers outside the Intl
// numeric string range use full decimal digits so [Value.UnmarshalText] can
// recover their exact magnitude.
func (v Value) AppendText(dst []byte) ([]byte, error) {
	if n, ok := v.Int64(); ok {
		return strconv.AppendInt(dst, n, 10), nil
	}
	if n, ok := v.Uint64(); ok {
		return strconv.AppendUint(dst, n, 10), nil
	}
	return internaldecimal.Input(v).Decimal().AppendCanonical(dst), nil
}

// MarshalText returns the same bytes as [Value.AppendText] with an empty buffer.
func (v Value) MarshalText() ([]byte, error) {
	var buf [64]byte
	return v.AppendText(buf[:0])
}

// UnmarshalText restores a stored value. It accepts the syntax of [Parse],
// reads signed decimal integers exactly and rejects decimal overflow in
// fractional or exponent notation. An error leaves v unchanged.
func (v *Value) UnmarshalText(text []byte) error {
	s := string(text)
	d, err := internaldecimal.ParseStored(s)
	if err != nil {
		return invalidValue(s, err)
	}
	*v = Value(d.Input())
	return nil
}

func invalidValue(s string, err error) error {
	expected := internaldecimal.ExpectedIntlInput
	if errors.Is(err, internaldecimal.ErrStoredOverflow) {
		expected = "a full decimal integer for values outside the Intl numeric string range"
	}
	return intl.NewError(intl.InvalidValue, "decimal", "value", s, "", expected, err)
}

// String returns the canonical text of v as written by [Value.MarshalText].
func (v Value) String() string {
	var buf [64]byte
	out, _ := v.AppendText(buf[:0])
	return string(out)
}
