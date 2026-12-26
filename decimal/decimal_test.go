package decimal_test

import (
	"errors"
	"math"
	"math/big"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/decimal"
)

func TestValueConstructorsAndText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		val  decimal.Value
		want string
	}{
		{name: "zero", val: decimal.Value{}, want: "0"},
		{name: "int", val: decimal.Int(-42), want: "-42"},
		{name: "min_int64", val: decimal.Int(math.MinInt64), want: "-9223372036854775808"},
		{name: "uint", val: decimal.Uint(math.MaxUint64), want: "18446744073709551615"},
		{name: "float", val: decimal.Float(12.5), want: "12.5"},
		{name: "neg_zero", val: decimal.Float(math.Copysign(0, -1)), want: "-0"},
		{name: "nan", val: decimal.Float(math.NaN()), want: "NaN"},
		{name: "pos_inf", val: decimal.Float(math.Inf(1)), want: "Infinity"},
		{name: "neg_inf", val: decimal.Float(math.Inf(-1)), want: "-Infinity"},
		{name: "bigint_nil", val: decimal.BigInt(nil), want: "0"},
		{name: "bigint", val: decimal.BigInt(big.NewInt(123456789012345)), want: "123456789012345"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := tc.val.String(); got != tc.want {
				t.Fatalf("String() = %q, want %q", got, tc.want)
			}
			text, err := tc.val.MarshalText()
			if err != nil {
				t.Fatalf("MarshalText() error = %v", err)
			}
			if string(text) != tc.want {
				t.Fatalf("MarshalText() = %q, want %q", text, tc.want)
			}
		})
	}
}

func TestParseAndUnmarshalText(t *testing.T) {
	t.Parallel()

	v, err := decimal.Parse(" 0x10 ")
	if err != nil {
		t.Fatalf("Parse(0x10) error = %v", err)
	}
	if v.String() != "16" {
		t.Fatalf("Parse(0x10) = %q, want 16", v.String())
	}

	var u decimal.Value
	if err := u.UnmarshalText([]byte("-123.450")); err != nil {
		t.Fatalf("UnmarshalText() error = %v", err)
	}
	if u.String() != "-123.45" {
		t.Fatalf("UnmarshalText() = %q, want -123.45", u.String())
	}

	if _, err := decimal.Parse("not-a-number"); !errors.Is(err, intl.ErrInvalidValue) {
		t.Fatalf("Parse(invalid) error = %v, want ErrInvalidValue", err)
	}
}

func TestInt64AndUint64Accessors(t *testing.T) {
	t.Parallel()

	iv := decimal.Int(99)
	if n, ok := iv.Int64(); !ok || n != 99 {
		t.Fatalf("Int64() = (%d, %v), want (99, true)", n, ok)
	}
	if _, ok := iv.Uint64(); ok {
		t.Fatal("Uint64() on Int = true, want false")
	}

	uv := decimal.Uint(99)
	if n, ok := uv.Uint64(); !ok || n != 99 {
		t.Fatalf("Uint64() = (%d, %v), want (99, true)", n, ok)
	}
	if _, ok := uv.Int64(); ok {
		t.Fatal("Int64() on Uint = true, want false")
	}
}
