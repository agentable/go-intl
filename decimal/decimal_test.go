package decimal_test

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/decimal"
	internaldecimal "github.com/agentable/go-intl/internal/decimal"
	"github.com/agentable/go-intl/internal/testcontract"
)

func TestValueConstructorsAndText(t *testing.T) {
	t.Parallel()

	boundary := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 1024), new(big.Int).Lsh(big.NewInt(1), 970))
	below := new(big.Int).Sub(boundary, big.NewInt(1))
	above := new(big.Int).Add(boundary, big.NewInt(1))
	digits := below.String()
	compact := digits[:1] + "." + digits[1:] + "e308"
	power := new(big.Int).Exp(big.NewInt(10), big.NewInt(400), nil)
	next := new(big.Int).Add(power, big.NewInt(1))
	tests := []struct {
		name string
		val  decimal.Value
		want string
	}{
		{name: "zero", val: decimal.Value{}, want: "0"},
		{name: "int", val: decimal.Int(-42), want: "-42"},
		{name: "signed_99", val: decimal.Int(99), want: "99"},
		{name: "unsigned_99", val: decimal.Uint(99), want: "99"},
		{name: "max_int64", val: decimal.Int(math.MaxInt64), want: "9223372036854775807"},
		{name: "min_int64", val: decimal.Int(math.MinInt64), want: "-9223372036854775808"},
		{name: "uint", val: decimal.Uint(math.MaxUint64), want: "18446744073709551615"},
		{name: "float", val: decimal.Float(12.5), want: "12.5"},
		{name: "neg_zero", val: decimal.Float(math.Copysign(0, -1)), want: "-0"},
		{name: "nan", val: decimal.Float(math.NaN()), want: "NaN"},
		{name: "pos_inf", val: decimal.Float(math.Inf(1)), want: "Infinity"},
		{name: "neg_inf", val: decimal.Float(math.Inf(-1)), want: "-Infinity"},
		{name: "bigint_nil", val: decimal.BigInt(nil), want: "0"},
		{name: "bigint", val: decimal.BigInt(big.NewInt(123456789012345)), want: "123456789012345"},
		{name: "below_overflow", val: decimal.BigInt(below), want: compact},
		{name: "overflow", val: decimal.BigInt(boundary), want: boundary.String()},
		{name: "above_overflow", val: decimal.BigInt(above), want: above.String()},
		{name: "negative_below", val: decimal.BigInt(new(big.Int).Neg(below)), want: "-" + compact},
		{name: "negative_boundary", val: decimal.BigInt(new(big.Int).Neg(boundary)), want: "-" + boundary.String()},
		{name: "negative_above", val: decimal.BigInt(new(big.Int).Neg(above)), want: "-" + above.String()},
		{name: "power_of_ten", val: decimal.BigInt(power), want: power.String()},
		{name: "power_of_ten_plus_one", val: decimal.BigInt(next), want: next.String()},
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
			appended, err := tc.val.AppendText([]byte("v="))
			if err != nil || string(appended) != "v="+tc.want {
				t.Fatalf("AppendText() = %q, %v", appended, err)
			}
			var restored decimal.Value
			if err := restored.UnmarshalText(text); err != nil || restored.String() != tc.want {
				t.Fatalf("UnmarshalText() = %q, %v, want %q", restored, err, tc.want)
			}
			data, err := json.Marshal(tc.val)
			if err != nil || string(data) != `"`+tc.want+`"` {
				t.Fatalf("json.Marshal() = %s, %v", data, err)
			}
			var decoded decimal.Value
			if err := json.Unmarshal(data, &decoded); err != nil || decoded.String() != tc.want {
				t.Fatalf("json.Unmarshal() = %q, %v, want %q", decoded, err, tc.want)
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

	zeros := strings.Repeat("0", 400)
	large := "1" + zeros
	exponent := strings.Repeat("9", 400)
	digits := strings.Repeat("1", 400)
	lo := new(big.Int).Exp(big.NewInt(5), big.NewInt(1075), nil)
	hi := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 1024), new(big.Int).Lsh(big.NewInt(1), 970))
	aboveLo := new(big.Int).Add(lo, big.NewInt(1)).String()
	belowHi := new(big.Int).Sub(hi, big.NewInt(1)).String()
	for _, tc := range []struct{ text, want string }{
		{digits, digits}, {digits + "e-399", "1." + digits[1:] + "e0"},
		{"-123.450", "-123.45"}, {"  ", "0"}, {"0x1e", "30"},
		{"0b" + zeros, "0"}, {"0x" + zeros + "1f", "31"}, {"0b" + strings.Repeat("1", 1025), "Infinity"},
		{"-0e" + exponent, "-0"}, {zeros + "123.45" + zeros, "123.45"},
		{"." + zeros + "123" + zeros + "e400", "0.123"},
		{"0e1000000000", "0"}, {"-1e-400", "-0"}, {"+Infinity", "Infinity"},
		{"\ufeff+00" + large + "\n", large}, {"-" + large, "-" + large},
		{new(big.Int).Sub(lo, big.NewInt(1)).String() + "e-1075", "0"},
		{"-2." + lo.String()[1:] + "e-324", "-0"},
		{aboveLo + "e-1075", "2." + aboveLo[1:] + "e-324"},
		{"-" + lo.String() + "." + zeros + "1e-1075", "-2." + lo.String()[1:] + zeros + "1e-324"},
		{belowHi + ".0", "1." + belowHi[1:] + "e308"},
		{hi.String(), hi.String()},
	} {
		var u decimal.Value
		input := []byte(tc.text)
		err := u.UnmarshalText(input)
		clear(input)
		if err != nil || u.String() != tc.want {
			t.Errorf("UnmarshalText(%q) = %q, %v, want %q", tc.text, u, err, tc.want)
		}
	}
	for _, text := range []string{large, digits, "1e400"} {
		if got, err := decimal.Parse(text); err != nil || got.String() != "Infinity" {
			t.Errorf("Parse(%q) = %q, %v, want Infinity", text, got, err)
		}
	}
	for _, text := range []string{
		" 1e400 ", "-1.0e400", "1e1000000000", large + ".0", digits + ".0",
		digits + "!", "1e400!", "1e" + exponent + "!", "1e", "+",
		"2." + digits + "e308!", "-2." + digits + "e-324!",
		hi.String() + ".0", "-1." + hi.String()[1:] + "e308",
		new(big.Int).Add(hi, big.NewInt(1)).String() + "e0",
	} {
		u := decimal.Int(42)
		input := []byte(text)
		err := u.UnmarshalText(input)
		clear(input)
		if !errors.Is(err, intl.ErrInvalidValue) || !errors.Is(err, internaldecimal.ErrInvalidDecimal) {
			t.Fatalf("UnmarshalText(%q) error = %v, want invalid decimal", text, err)
		}
		testcontract.AssertIntlError(t, err, intl.InvalidValue, "decimal", "value", text, "")
		if text == " 1e400 " {
			testcontract.AssertErrorExpected(t, err, "a full decimal integer for values outside the Intl numeric string range")
		}
		if u.String() != "42" {
			t.Fatalf("UnmarshalText(%q) changed receiver to %v", text, u)
		}
	}

	if _, err := decimal.Parse("not-a-number"); !errors.Is(err, intl.ErrInvalidValue) {
		t.Fatalf("Parse(invalid) error = %v, want ErrInvalidValue", err)
	}
}

func TestParseRadixMagnitude(t *testing.T) {
	t.Parallel()

	// Cross the uint64 and Infinity boundaries in each radix. In octal,
	// 2^1023 and 2^1024 both have 342 digits but only the first is finite.
	for _, bit := range []uint{62, 63, 64, 1023, 1024, 1026} {
		n := new(big.Int).Lsh(big.NewInt(1), bit)
		want := "Infinity"
		if bit < 1024 {
			want = decimal.BigInt(n).String()
		}
		for base, prefix := range map[int]string{2: "0b", 8: "0o", 16: "0x"} {
			text := prefix + "00" + n.Text(base)
			if got, err := decimal.Parse(text); err != nil || got.String() != want {
				t.Errorf("Parse(2^%d in base %d) = %q, %v, want %q", bit, base, got, err, want)
			}
			if _, err := decimal.Parse(text + "!"); !errors.Is(err, intl.ErrInvalidValue) {
				t.Errorf("Parse(2^%d in base %d with invalid suffix) error = %v", bit, base, err)
			}
		}
	}
}

func ExampleValue_UnmarshalText() {
	count := new(big.Int).Exp(big.NewInt(10), big.NewInt(400), nil)
	text, err := decimal.BigInt(count).MarshalText()
	if err != nil {
		panic(err)
	}
	var restored decimal.Value
	if err := restored.UnmarshalText(text); err != nil {
		panic(err)
	}
	fmt.Println(restored.String() == count.String())
	// Output: true
}

func BenchmarkParseLong(b *testing.B) {
	const size = 64 << 10
	digits := strings.Repeat("1", size)
	coefficient := "2." + digits[1:]
	for _, tc := range []struct{ name, input string }{
		{"LeadingZeros", strings.Repeat("0", size-1) + "1"},
		{"Exponent", "1e" + strings.Repeat("9", size-2)},
		{"TrailingZeros", "1." + strings.Repeat("0", size-2)},
		{"SignificantDigits", "1." + strings.Repeat("1", size-2)},
		{"OverflowDigits", digits},
		{"UnderflowDigits", "-" + digits + "e-66000"},
		{"OverflowAtBoundary", coefficient + "e308"},
		{"OverflowBeyondBoundary", coefficient + "e309"},
		{"UnderflowAtBoundary", "-" + coefficient + "e-324"},
		{"UnderflowBeyondBoundary", "-" + coefficient + "e-325"},
		{"CancelledExponent", digits + "e-65535"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := decimal.Parse(tc.input); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkUnmarshalTextLong(b *testing.B) {
	tail := strings.Repeat("1", (64<<10)-1)
	for _, tc := range []struct{ name, input string }{
		{"UnderflowAtBoundary", "2." + tail + "e-324"},
		{"FiniteAtBoundary", "1." + tail + "e308"},
		{"SignificantDigits", "1." + tail},
	} {
		b.Run(tc.name, func(b *testing.B) {
			input := []byte(tc.input)
			var value decimal.Value
			b.ReportAllocs()
			for b.Loop() {
				if err := value.UnmarshalText(input); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkStoredIntegerAppend(b *testing.B) {
	input := "1" + strings.Repeat("0", 65535)
	var value decimal.Value
	if err := value.UnmarshalText([]byte(input)); err != nil {
		b.Fatal(err)
	}
	if value.String() != input {
		b.Fatal("lost trailing zeros")
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := value.AppendText(nil); err != nil {
			b.Fatal(err)
		}
	}
}
