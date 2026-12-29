package numberformat_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/agentable/go-intl/decimal"
	"github.com/agentable/go-intl/numberformat"
)

func TestRoundingPriorityTieBreak(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		input                    string
		maxSig, minFrac, maxFrac int
		more, less               string
	}{
		{"1.2", 2, 3, 3, "1.200", "1.2"},
		{"1.23456", 5, 0, 1, "1.2346", "1.2"},
		// The two rounding magnitudes tie until three significant digits carry into 10.
		{"1.2", 3, 2, 2, "1.2", "1.20"},
		{"9.994", 3, 2, 2, "9.99", "9.99"},
		{"9.995", 3, 2, 2, "10.00", "10"},
		{"-9.995", 3, 2, 2, "-10.00", "-10"},
		{"-0", 3, 2, 2, "-0", "-0.00"},
	} {
		v, err := decimal.Parse(tc.input)
		if err != nil {
			t.Fatal(err)
		}
		for priority, want := range map[numberformat.RoundingPriority]string{
			numberformat.MorePrecisionRoundingPriority: tc.more,
			numberformat.LessPrecisionRoundingPriority: tc.less,
		} {
			nf, err := numberformat.New("en", numberformat.Options{
				MaximumSignificantDigits: tc.maxSig,
				MinimumFractionDigits:    new(tc.minFrac),
				MaximumFractionDigits:    new(tc.maxFrac),
				RoundingPriority:         priority,
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := nf.Format(v); got != want {
				t.Errorf("%s Format(%s) = %q, want %q", priority, tc.input, got, want)
			}
			integer, fraction, hasFraction := strings.Cut(want, ".")
			var parts []numberformat.Part
			if unsigned, negative := strings.CutPrefix(integer, "-"); negative {
				parts = append(parts, numberformat.Part{Type: numberformat.PartMinusSign, Value: "-"})
				integer = unsigned
			}
			parts = append(parts, numberformat.Part{Type: numberformat.PartInteger, Value: integer})
			if hasFraction {
				parts = append(parts, numberformat.Part{Type: numberformat.PartDecimal, Value: "."},
					numberformat.Part{Type: numberformat.PartFraction, Value: fraction})
			}
			if got := nf.FormatToParts(v); !slices.Equal(got, parts) {
				t.Errorf("%s FormatToParts(%s) = %v, want %v", priority, tc.input, got, parts)
			}
		}
	}
}
