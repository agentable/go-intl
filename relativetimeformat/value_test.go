package relativetimeformat

import (
	"errors"
	"math"
	"strings"
	"testing"

	intl "github.com/agentable/go-intl"
)

func TestRelativeTimeValuesUseECMAScriptNumberSemantics(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{Numeric: NumericAlways})
	if err != nil {
		t.Fatalf("New(en-US) error = %v", err)
	}

	tests := []struct {
		name  string
		value float64
		want  string
	}{
		{name: "largest safe integer", value: 9007199254740991, want: "in 9,007,199,254,740,991 days"},
		{name: "two to the fifty third", value: 9007199254740992, want: "in 9,007,199,254,740,992 days"},
		{name: "maximum uint64 rounds through float64", value: float64(uint64(math.MaxUint64)), want: "in 18,446,744,073,709,552,000 days"},
		{name: "negative zero", value: math.Copysign(0, -1), want: "0 days ago"},
		{name: "positive zero", value: 0, want: "in 0 days"},
		{name: "fraction", value: 1.5, want: "in 1.5 days"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := format.Format(tc.value, Day)
			if err != nil {
				t.Fatalf("Format() error = %v", err)
			}
			if got != tc.want {
				t.Fatalf("Format() = %q, want %q", got, tc.want)
			}
			parts, err := format.FormatToParts(tc.value, Day)
			if err != nil {
				t.Fatalf("FormatToParts() error = %v", err)
			}
			var joined strings.Builder
			for _, part := range parts {
				joined.WriteString(part.Value)
			}
			if joined.String() != got {
				t.Fatalf("concat(FormatToParts()) = %q, want Format() %q", joined.String(), got)
			}
		})
	}
}

func TestArabicDayPluralUsesShortestDecimal(t *testing.T) {
	t.Parallel()

	f, err := New("ar", Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		value float64
		want  string
	}{
		{1e18, "خلال 1,000,000,000,000,000,000 يوم"},
		// The next float is exactly 1e18 + 128. Its shortest decimal ends in 00.
		{math.Nextafter(1e18, 2e18), "خلال 1,000,000,000,000,000,100 يوم"},
	} {
		if got, err := f.Format(tc.value, Day); err != nil || got != tc.want {
			t.Errorf("Format(%.0f, day) = %q, %v, want %q", tc.value, got, err, tc.want)
		}
	}
}

func TestRelativeTimeValuesRejectNonFiniteNumbers(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{})
	if err != nil {
		t.Fatalf("New(en-US) error = %v", err)
	}
	for _, value := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		_, err := format.Format(value, Day)
		if !errors.Is(err, intl.ErrInvalidValue) {
			t.Fatalf("Format(%v) error = %v, want ErrInvalidValue", value, err)
		}
	}
}
