package ecma402

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"unicode"

	"github.com/agentable/go-intl/internal/decimal"
)

const (
	// ExpectedDecimalValue describes ECMA-402 decimal-string bridge inputs that
	// allow NumberFormat's special numeric values.
	ExpectedDecimalValue = "an Intl numeric string (decimal, binary, octal, hexadecimal, or Infinity), or NaN"
	// ExpectedFiniteNumericValue describes ECMA-402 method inputs that reject
	// NaN and infinities.
	ExpectedFiniteNumericValue = "a finite numeric value"
)

// intlSpace is ECMAScript WhiteSpace plus LineTerminator, not Go's wider IsSpace.
func intlSpace(r rune) bool {
	return r == '\t' || r == '\v' || r == '\f' || r == '\n' || r == '\r' ||
		r == '\u2028' || r == '\u2029' || r == '\ufeff' || unicode.Is(unicode.Zs, r)
}

func trimIntlSpace(s string) string {
	// Fast path for ASCII strings without leading/trailing whitespace.
	for len(s) > 0 && s[0] < 0x80 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\n' || s[0] == '\r' || s[0] == '\v' || s[0] == '\f') {
		s = s[1:]
	}
	for len(s) > 0 && s[len(s)-1] < 0x80 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t' || s[len(s)-1] == '\n' || s[len(s)-1] == '\r' || s[len(s)-1] == '\v' || s[len(s)-1] == '\f') {
		s = s[:len(s)-1]
	}
	if len(s) == 0 || (s[0] < 0x80 && s[len(s)-1] < 0x80) {
		return s
	}
	return strings.TrimFunc(s, intlSpace)
}

// ParseDecimalInput parses an ECMA-402 decimal-string bridge value.
func ParseDecimalInput(value string) (decimal.Decimal, error) {
	value = trimIntlSpace(value)
	if value == "" {
		return decimal.Zero, nil
	}
	switch value {
	case "NaN":
		return decimal.NaNValue, nil
	case "Infinity", "+Infinity":
		return decimal.PosInfinity, nil
	case "-Infinity":
		return decimal.NegInfinity, nil
	}
	if len(value) > 2 && value[0] == '0' {
		var base, bitsPerDigit int
		switch value[1] {
		case 'b', 'B':
			base, bitsPerDigit = 2, 1
		case 'o', 'O':
			base, bitsPerDigit = 8, 3
		case 'x', 'X':
			base, bitsPerDigit = 16, 4
		}
		if base != 0 {
			return parseRadixIntlDecimal(value[2:], base, bitsPerDigit)
		}
	}
	return parseFiniteIntlDecimal(value)
}

func parseRadixIntlDecimal(digits string, base, bitsPerDigit int) (decimal.Decimal, error) {
	if digits == "" {
		return decimal.Decimal{}, decimal.ErrInvalidDecimal
	}
	for i := range len(digits) {
		if v := radixDigitValue(digits[i]); v < 0 || v >= base {
			return decimal.Decimal{}, decimal.ErrInvalidDecimal
		}
	}
	for len(digits) > 1 && digits[0] == '0' {
		digits = digits[1:]
	}
	switch {
	case len(digits)*bitsPerDigit <= 64:
		u, err := strconv.ParseUint(digits, base, 64)
		if err != nil {
			return decimal.Decimal{}, decimal.ErrInvalidDecimal
		}
		return decimal.FromUint64(u), nil
	case (len(digits)-1)*bitsPerDigit >= 1024:
		return decimal.PosInfinity, nil
	default:
		n, ok := new(big.Int).SetString(digits, base)
		if !ok {
			return decimal.Decimal{}, decimal.ErrInvalidDecimal
		}
		return clampIntlDecimal(decimal.FromBigInt(n)), nil
	}
}

func radixDigitValue(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	default:
		return -1
	}
}

// ParseFiniteDecimalInput parses a decimal-string bridge value that must be
// finite at the owning operation boundary.
func ParseFiniteDecimalInput(value string) (decimal.Decimal, error) {
	d, err := ParseDecimalInput(value)
	if err != nil {
		return decimal.Decimal{}, err
	}
	if err := RequireFiniteDecimalInput(d); err != nil {
		return decimal.Decimal{}, err
	}
	return d, nil
}

// RequireFiniteDecimalInput rejects NaN and infinities at ECMA-402 method
// boundaries where the native operation would throw on non-finite input.
func RequireFiniteDecimalInput(value decimal.Decimal) error {
	if value.IsFinite() {
		return nil
	}
	return fmt.Errorf("ecma402: non-finite decimal input %q: %w", value.String(), decimal.ErrInvalidDecimal)
}

// InvalidDecimalValueError records a decimal-string bridge value failure with
// the shared ECMA-402 decimal-input guidance.
func InvalidDecimalValueError(owner, name, value string, err error) error {
	return InvalidValueErrorExpected(owner, name, value, "", ExpectedDecimalValue, err)
}

// InvalidFiniteNumericValueError records a finite numeric value failure with
// the shared ECMA-402 finite-input guidance.
func InvalidFiniteNumericValueError(owner, name, value, loc string, err error) error {
	return InvalidValueErrorExpected(owner, name, value, loc, ExpectedFiniteNumericValue, err)
}
