package ecma402nf

import (
	"strings"
	"testing"

	"github.com/agentable/go-intl/internal/decimal"
)

func TestFormatDecimal(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		opts DigitOptions
		in   string
		want string
	}{
		{
			name: "fixed fraction",
			opts: DigitOptions{MinimumIntegerDigits: 1, MinimumFractionDigits: 2, MaximumFractionDigits: 2, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "auto", TrailingZeroDisplay: "auto"},
			in:   "1.234",
			want: "1.23",
		},
		{
			name: "minimum integer",
			opts: DigitOptions{MinimumIntegerDigits: 3, MinimumFractionDigits: 0, MaximumFractionDigits: 0, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "auto", TrailingZeroDisplay: "auto"},
			in:   "5",
			want: "005",
		},
		{
			name: "zero keeps fixed fraction scale",
			opts: DigitOptions{MinimumIntegerDigits: 1, MinimumFractionDigits: 2, MaximumFractionDigits: 2, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "auto", TrailingZeroDisplay: "auto"},
			in:   "0",
			want: "0.00",
		},
		{
			name: "significant digits",
			opts: DigitOptions{MinimumIntegerDigits: 1, MinimumFractionDigits: 0, MaximumFractionDigits: 3, MinimumSignificantDigits: 2, MaximumSignificantDigits: 4, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "auto", TrailingZeroDisplay: "auto"},
			in:   "0.0012345",
			want: "0.001235",
		},
		{
			name: "rounding priority",
			opts: DigitOptions{MinimumIntegerDigits: 1, MinimumFractionDigits: 2, MaximumFractionDigits: 2, MinimumSignificantDigits: 2, MaximumSignificantDigits: 4, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "lessPrecision", TrailingZeroDisplay: "auto"},
			in:   "12345",
			want: "12350",
		},
		{
			name: "more precision chooses closer fixed candidate",
			opts: DigitOptions{MinimumIntegerDigits: 1, MinimumFractionDigits: 0, MaximumFractionDigits: 2, MinimumSignificantDigits: 1, MaximumSignificantDigits: 2, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "morePrecision", TrailingZeroDisplay: "auto"},
			in:   "1.2345",
			want: "1.23",
		},
		{
			name: "more precision chooses closer significant candidate",
			opts: DigitOptions{MinimumIntegerDigits: 1, MinimumFractionDigits: 0, MaximumFractionDigits: 1, MinimumSignificantDigits: 1, MaximumSignificantDigits: 4, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "morePrecision", TrailingZeroDisplay: "auto"},
			in:   "1.2345",
			want: "1.235",
		},
		{
			name: "less precision chooses coarser fixed candidate",
			opts: DigitOptions{MinimumIntegerDigits: 1, MinimumFractionDigits: 0, MaximumFractionDigits: 0, MinimumSignificantDigits: 1, MaximumSignificantDigits: 4, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "lessPrecision", TrailingZeroDisplay: "auto"},
			in:   "1.2345",
			want: "1",
		},
		{
			name: "minimum significant digits pads fraction",
			opts: DigitOptions{MinimumIntegerDigits: 1, MinimumFractionDigits: 0, MaximumFractionDigits: 3, MinimumSignificantDigits: 3, MaximumSignificantDigits: 3, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "auto", TrailingZeroDisplay: "auto"},
			in:   "1",
			want: "1.00",
		},
		{
			name: "significant strip if integer",
			opts: DigitOptions{MinimumIntegerDigits: 1, MinimumFractionDigits: 0, MaximumFractionDigits: 3, MinimumSignificantDigits: 2, MaximumSignificantDigits: 2, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "auto", TrailingZeroDisplay: "stripIfInteger"},
			in:   "1.0",
			want: "1",
		},
		{
			name: "significant strip leaves non-zero fraction",
			opts: DigitOptions{MinimumIntegerDigits: 1, MinimumFractionDigits: 0, MaximumFractionDigits: 3, MinimumSignificantDigits: 3, MaximumSignificantDigits: 3, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "auto", TrailingZeroDisplay: "stripIfInteger"},
			in:   "1.20",
			want: "1.20",
		},
		{
			name: "fixed fraction trims to minimum fraction digits",
			opts: DigitOptions{MinimumIntegerDigits: 1, MinimumFractionDigits: 1, MaximumFractionDigits: 3, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "auto", TrailingZeroDisplay: "auto"},
			in:   "1",
			want: "1.0",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			d, err := decimal.ParseString(tc.in)
			if err != nil {
				t.Fatal(err)
			}
			if got := FormatDecimal(d, inferredResolvedDigits(tc.opts)); got != tc.want {
				t.Fatalf("FormatDecimal(%s) = %q, want %q", tc.in, got, tc.want)
			}
			if got := FormatNumericToString(d, inferredResolvedDigits(tc.opts)).Formatted; got != tc.want {
				t.Fatalf("FormatNumericToString(%s).Formatted = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestFormatNumericToStringReturnsRoundedValue(t *testing.T) {
	t.Parallel()

	d, err := decimal.ParseString("1.5")
	if err != nil {
		t.Fatal(err)
	}
	got := FormatNumericToString(d, inferredResolvedDigits(DigitOptions{
		MinimumIntegerDigits:  1,
		MaximumFractionDigits: 0,
		RoundingIncrement:     1,
		RoundingMode:          "halfExpand",
		RoundingPriority:      "auto",
		TrailingZeroDisplay:   "auto",
	}))
	if got.Formatted != "2" {
		t.Fatalf("Formatted = %q, want 2", got.Formatted)
	}
	if got.Rounded.String() != "2" {
		t.Fatalf("Rounded = %s, want 2", got.Rounded.String())
	}
}

func TestFormatNumericToStringPriorityReturnsChosenRoundedValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		opts      DigitOptions
		in        string
		formatted string
		rounded   string
	}{
		{
			name:      "more precision chooses fixed candidate",
			opts:      DigitOptions{MinimumIntegerDigits: 1, MinimumFractionDigits: 0, MaximumFractionDigits: 2, MinimumSignificantDigits: 1, MaximumSignificantDigits: 2, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "morePrecision", TrailingZeroDisplay: "auto"},
			in:        "1.2345",
			formatted: "1.23",
			rounded:   "1.23",
		},
		{
			name:      "more precision chooses significant candidate",
			opts:      DigitOptions{MinimumIntegerDigits: 1, MinimumFractionDigits: 0, MaximumFractionDigits: 1, MinimumSignificantDigits: 1, MaximumSignificantDigits: 4, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "morePrecision", TrailingZeroDisplay: "auto"},
			in:        "1.2345",
			formatted: "1.235",
			rounded:   "1.235",
		},
		{
			name: "less precision chooses significant after carry",
			opts: DigitOptions{MinimumIntegerDigits: 1, MinimumFractionDigits: 2, MaximumFractionDigits: 2, MinimumSignificantDigits: 1, MaximumSignificantDigits: 3, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "lessPrecision", TrailingZeroDisplay: "auto"},
			in:   "9.995", formatted: "10", rounded: "10",
		},
		{
			name: "less precision chooses significant for long coefficient",
			opts: DigitOptions{MinimumIntegerDigits: 1, MaximumFractionDigits: 2, MinimumSignificantDigits: 1, MaximumSignificantDigits: 3, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "lessPrecision", TrailingZeroDisplay: "auto"},
			in:   strings.Repeat("1", 100) + ".678", formatted: "111" + strings.Repeat("0", 97), rounded: "111" + strings.Repeat("0", 97),
		},
		{
			name:      "less precision chooses fixed candidate",
			opts:      DigitOptions{MinimumIntegerDigits: 1, MinimumFractionDigits: 0, MaximumFractionDigits: 0, MinimumSignificantDigits: 1, MaximumSignificantDigits: 4, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "lessPrecision", TrailingZeroDisplay: "auto"},
			in:        "1.2345",
			formatted: "1",
			rounded:   "1",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			d, err := decimal.ParseString(tc.in)
			if err != nil {
				t.Fatal(err)
			}
			got := FormatNumericToString(d, inferredResolvedDigits(tc.opts))
			if got.Formatted != tc.formatted {
				t.Fatalf("Formatted = %q, want %q", got.Formatted, tc.formatted)
			}
			if got.Rounded.String() != tc.rounded {
				t.Fatalf("Rounded = %s, want %s", got.Rounded.String(), tc.rounded)
			}
		})
	}
}

func TestFormatNumericToStringExecutesResolvedRoundingType(t *testing.T) {
	t.Parallel()

	d, err := decimal.ParseString("1.2345")
	if err != nil {
		t.Fatal(err)
	}
	base := DigitOptions{
		MinimumIntegerDigits:     1,
		MinimumFractionDigits:    0,
		MaximumFractionDigits:    2,
		MinimumSignificantDigits: 1,
		MaximumSignificantDigits: 2,
		RoundingIncrement:        1,
		RoundingMode:             "halfExpand",
		TrailingZeroDisplay:      "auto",
	}
	tests := []struct {
		name             string
		roundingType     RoundingType
		roundingPriority string
		want             string
	}{
		{name: "fraction digits", roundingType: RoundingTypeFractionDigits, roundingPriority: "auto", want: "1.23"},
		{name: "significant digits", roundingType: RoundingTypeSignificantDigits, roundingPriority: "auto", want: "1.2"},
		{name: "more precision", roundingType: RoundingTypeMorePrecision, roundingPriority: "lessPrecision", want: "1.23"},
		{name: "less precision", roundingType: RoundingTypeLessPrecision, roundingPriority: "morePrecision", want: "1.2"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			digits := base
			digits.RoundingPriority = tc.roundingPriority
			got := FormatNumericToString(d, resolvedDigits(digits, tc.roundingType))
			if got.Formatted != tc.want {
				t.Fatalf("FormatNumericToString() = %q, want %q", got.Formatted, tc.want)
			}
		})
	}
}

func TestFormatNumericToStringReturnsNonFiniteValue(t *testing.T) {
	t.Parallel()

	for _, d := range []decimal.Decimal{decimal.NaNValue, decimal.PosInfinity, decimal.NegInfinity} {
		t.Run(d.String(), func(t *testing.T) {
			t.Parallel()

			got := FormatNumericToString(d, inferredResolvedDigits(DigitOptions{
				MinimumIntegerDigits:  1,
				MaximumFractionDigits: 2,
				RoundingIncrement:     1,
				RoundingMode:          "halfExpand",
				RoundingPriority:      "auto",
				TrailingZeroDisplay:   "auto",
			}))
			if got.Formatted != d.String() {
				t.Fatalf("Formatted = %q, want %q", got.Formatted, d.String())
			}
			if got.Rounded.String() != d.String() {
				t.Fatalf("Rounded = %s, want %s", got.Rounded.String(), d.String())
			}
		})
	}
}

func TestFormatNumericToStringPreservesNegativeRoundedValue(t *testing.T) {
	t.Parallel()

	d, err := decimal.ParseString("-1.5")
	if err != nil {
		t.Fatal(err)
	}
	got := FormatNumericToString(d, inferredResolvedDigits(DigitOptions{
		MinimumIntegerDigits:  1,
		MaximumFractionDigits: 0,
		RoundingIncrement:     1,
		RoundingMode:          "halfExpand",
		RoundingPriority:      "auto",
		TrailingZeroDisplay:   "auto",
	}))
	if got.Formatted != "-2" {
		t.Fatalf("Formatted = %q, want -2", got.Formatted)
	}
	if got.Rounded.String() != "-2" {
		t.Fatalf("Rounded = %s, want -2", got.Rounded.String())
	}
}

func TestFormatNumericToStringPreservesNegativeRoundedZero(t *testing.T) {
	t.Parallel()

	for _, mode := range []decimal.RoundingMode{decimal.RoundHalfExpand, decimal.RoundCeil} {
		t.Run(mode.String(), func(t *testing.T) {
			t.Parallel()

			d, err := decimal.ParseString("-0.1")
			if err != nil {
				t.Fatal(err)
			}
			got := FormatNumericToString(d, inferredResolvedDigits(DigitOptions{
				MinimumIntegerDigits:  1,
				MaximumFractionDigits: 0,
				RoundingIncrement:     1,
				RoundingMode:          mode,
				RoundingPriority:      "auto",
				TrailingZeroDisplay:   "auto",
			}))
			if got.Formatted != "-0" {
				t.Fatalf("Formatted = %q, want -0", got.Formatted)
			}
			if got.Rounded.String() != "0" {
				t.Fatalf("Rounded = %s, want 0", got.Rounded.String())
			}
			if !got.Rounded.Negative() {
				t.Fatal("Rounded.Negative() = false, want true")
			}
		})
	}
}

func TestFormatDecimalSignificantDigitEdges(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		opts DigitOptions
		in   string
		want string
	}{
		{
			name: "zero pads to minimum significant digits",
			opts: DigitOptions{MinimumIntegerDigits: 1, MinimumSignificantDigits: 3, MaximumSignificantDigits: 3, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "auto", TrailingZeroDisplay: "auto"},
			in:   "0",
			want: "0.00",
		},
		{
			name: "fraction trims surplus significant trailing zeros",
			opts: DigitOptions{MinimumIntegerDigits: 1, MinimumSignificantDigits: 3, MaximumSignificantDigits: 5, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "auto", TrailingZeroDisplay: "auto"},
			in:   "0.0012300",
			want: "0.00123",
		},
		{
			name: "negative significant rounding preserves sign",
			opts: DigitOptions{MinimumIntegerDigits: 1, MinimumSignificantDigits: 1, MaximumSignificantDigits: 2, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "auto", TrailingZeroDisplay: "auto"},
			in:   "-0.001234",
			want: "-0.0012",
		},
		{
			name: "fixed strip removes integer fraction",
			opts: DigitOptions{MinimumIntegerDigits: 1, MinimumFractionDigits: 0, MaximumFractionDigits: 2, RoundingIncrement: 1, RoundingMode: "halfExpand", RoundingPriority: "auto", TrailingZeroDisplay: "stripIfInteger"},
			in:   "1.00",
			want: "1",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			d, err := decimal.ParseString(tc.in)
			if err != nil {
				t.Fatal(err)
			}
			if got := FormatDecimal(d, inferredResolvedDigits(tc.opts)); got != tc.want {
				t.Fatalf("FormatDecimal(%s) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
