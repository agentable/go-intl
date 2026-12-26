// Package decimal provides the shared exact base-10 numeric value type
// consumed by numberformat and pluralrules.
//
// It carries zero CLDR data so applications can parse a decimal string once and
// pass the same Value to both PluralRules and NumberFormat.
package decimal

import (
	"math/big"
	"strconv"

	intl "github.com/agentable/go-intl"
	internaldecimal "github.com/agentable/go-intl/internal/decimal"
)

type valueKind uint8

const (
	kindDecimal valueKind = iota
	kindInt64
	kindUint64
)

// Value is an immutable ECMA-402 mathematical numeric input (finite decimal,
// arbitrary-precision integer, ±Infinity, or NaN). The zero Value represents 0.
type Value struct {
	dec  internaldecimal.Decimal
	i64  int64
	u64  uint64
	kind valueKind
}

// Int returns a Value for a signed 64-bit integer.
func Int(v int64) Value {
	return Value{kind: kindInt64, i64: v}
}

// Uint returns a Value for an unsigned 64-bit integer.
func Uint(v uint64) Value {
	return Value{kind: kindUint64, u64: v}
}

// Float returns a Value for a float64 (preserving -0, NaN, and ±Infinity).
func Float(v float64) Value {
	return Value{dec: internaldecimal.FromFloat64(v)}
}

// BigInt returns a Value for an arbitrary-precision integer (nil means 0).
func BigInt(v *big.Int) Value {
	return Value{dec: internaldecimal.FromBigInt(v)}
}

// Parse parses an ECMA-402 numeric string (decimal, binary, octal, hexadecimal,
// Infinity, or NaN) into an exact Value.
func Parse(s string) (Value, error) {
	d, err := internaldecimal.ParseIntl(s)
	if err != nil {
		return Value{}, intl.NewError(intl.InvalidValue, "decimal", "value", s, "", internaldecimal.ExpectedIntlInput, err)
	}
	return Value{dec: d}, nil
}

// Int64 returns the underlying int64 if Value was constructed with [Int].
func (v Value) Int64() (int64, bool) {
	if v.kind == kindInt64 {
		return v.i64, true
	}
	return 0, false
}

// Uint64 returns the underlying uint64 if Value was constructed with [Uint].
func (v Value) Uint64() (uint64, bool) {
	if v.kind == kindUint64 {
		return v.u64, true
	}
	return 0, false
}

// AppendText appends the canonical lossless textual representation of v to dst.
func (v Value) AppendText(dst []byte) ([]byte, error) {
	switch v.kind {
	case kindInt64:
		return strconv.AppendInt(dst, v.i64, 10), nil
	case kindUint64:
		return strconv.AppendUint(dst, v.u64, 10), nil
	default:
		return v.dec.AppendCanonical(dst), nil
	}
}

// MarshalText implements [encoding.TextMarshaler].
func (v Value) MarshalText() ([]byte, error) {
	var buf [64]byte
	return v.AppendText(buf[:0])
}

// UnmarshalText implements [encoding.TextUnmarshaler].
func (v *Value) UnmarshalText(text []byte) error {
	parsed, err := Parse(string(text))
	if err != nil {
		return err
	}
	*v = parsed
	return nil
}

// String returns the canonical textual representation of v.
func (v Value) String() string {
	var buf [64]byte
	out, _ := v.AppendText(buf[:0])
	return string(out)
}
