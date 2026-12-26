package numberformat_test

import (
	"testing"

	"github.com/agentable/go-intl/numberformat"
)

func TestRoundingPriorityTieBreak(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		priority numberformat.RoundingPriority
		maxSig   int
		minFrac  int
		maxFrac  int
		value    float64
		want     string
	}{
		{name: "tie morePrecision", priority: numberformat.MorePrecisionRoundingPriority, maxSig: 2, minFrac: 3, maxFrac: 3, value: 1.2, want: "1.200"},
		{name: "tie lessPrecision", priority: numberformat.LessPrecisionRoundingPriority, maxSig: 2, minFrac: 3, maxFrac: 3, value: 1.2, want: "1.2"},
		{name: "sig-more morePrecision", priority: numberformat.MorePrecisionRoundingPriority, maxSig: 5, maxFrac: 1, value: 1.23456, want: "1.2346"},
		{name: "sig-more lessPrecision", priority: numberformat.LessPrecisionRoundingPriority, maxSig: 5, maxFrac: 1, value: 1.23456, want: "1.2"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			opts := numberformat.Options{
				MaximumSignificantDigits: tc.maxSig,
				MaximumFractionDigits:    new(tc.maxFrac),
				RoundingPriority:         tc.priority,
			}
			if tc.minFrac != 0 {
				opts.MinimumFractionDigits = new(tc.minFrac)
			}
			nf, err := numberformat.New("en", opts)
			if err != nil {
				t.Fatal(err)
			}
			if got := nf.FormatFloat(tc.value); got != tc.want {
				t.Errorf("FormatFloat(%v) [%s maxSig=%d maxFrac=%d minFrac=%d] = %q, want %q",
					tc.value, tc.priority, tc.maxSig, tc.maxFrac, tc.minFrac, got, tc.want)
			}
		})
	}
}
