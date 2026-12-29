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
		notation                 numberformat.Notation
		input                    string
		maxSig, minFrac, maxFrac int
		zeros                    numberformat.TrailingZeroDisplay
		more, less               string
	}{
		{"standard", "1.2", 2, 3, 3, "auto", "1.200", "1.2"},
		{"standard", "1.23456", 5, 0, 1, "auto", "1.2346", "1.2"},
		// The two rounding magnitudes tie until three significant digits carry into 10.
		{"standard", "1.2", 3, 2, 2, "auto", "1.2", "1.20"},
		{"standard", "9.994", 3, 2, 2, "auto", "9.99", "9.99"},
		{"standard", "9.995", 3, 2, 2, "auto", "10.00", "10"},
		{"standard", "-9.995", 3, 2, 2, "auto", "-10.00", "-10"},
		{"standard", "-0", 3, 2, 2, "auto", "-0", "-0.00"},
		// At 999.5 only lessPrecision carries. The magnitudes tie at the new scale.
		{"compact", "999.49", 3, 2, 2, "auto", "999.49", "999"},
		{"compact", "999.5", 3, 2, 2, "auto", "999.50", "1.00K"},
		{"compact", "999.5", 3, 2, 2, "stripIfInteger", "999.50", "1K"},
		{"compact", "999.995", 3, 2, 2, "auto", "1K", "1.00K"},
		{"engineering", "0.9995", 3, 2, 2, "auto", "999.50E-3", "1.00E0"},
		{"scientific", "9.995", 3, 2, 2, "auto", "1E1", "1.00E1"},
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
				Notation:                 tc.notation,
				MaximumSignificantDigits: tc.maxSig,
				MinimumFractionDigits:    new(tc.minFrac),
				MaximumFractionDigits:    new(tc.maxFrac),
				RoundingPriority:         priority,
				TrailingZeroDisplay:      tc.zeros,
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := nf.Format(v); got != want {
				t.Errorf("%s %s Format(%s) = %q, want %q", tc.notation, priority, tc.input, got, want)
			}
			mantissa, exponent, hasExponent := strings.Cut(want, "E")
			mantissa, compact := strings.CutSuffix(mantissa, "K")
			integer, fraction, hasFraction := strings.Cut(mantissa, ".")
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
			if compact {
				parts = append(parts, numberformat.Part{Type: numberformat.PartCompact, Value: "K"})
			}
			if hasExponent {
				parts = append(parts, numberformat.Part{Type: numberformat.PartExponentSeparator, Value: "E"})
				if unsigned, negative := strings.CutPrefix(exponent, "-"); negative {
					parts = append(parts, numberformat.Part{Type: numberformat.PartExponentMinusSign, Value: "-"})
					exponent = unsigned
				}
				parts = append(parts, numberformat.Part{Type: numberformat.PartExponentInteger, Value: exponent})
			}
			if got := nf.FormatToParts(v); !slices.Equal(got, parts) {
				t.Errorf("%s %s FormatToParts(%s) = %v, want %v", tc.notation, priority, tc.input, got, parts)
			}
		}
	}
}
