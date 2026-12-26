package numberformat_test

import (
	"math"
	"testing"

	"github.com/agentable/go-intl/numberformat"
)

func TestScientificExponentRoundingCarry(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		notation numberformat.Notation
		maxFrac  int
		value    float64
		want     string
	}{
		{name: "sci 999 carries to 1E3", notation: numberformat.ScientificNotation, maxFrac: 0, value: 999, want: "1E3"},
		{name: "sci 999500 carries to 1E6", notation: numberformat.ScientificNotation, maxFrac: 0, value: 999500, want: "1E6"},
		{name: "eng 999500 carries to 1E6", notation: numberformat.EngineeringNotation, maxFrac: 0, value: 999500, want: "1E6"},
		{name: "sci 123 no carry", notation: numberformat.ScientificNotation, maxFrac: 0, value: 123, want: "1E2"},
		{name: "eng 12345 no carry", notation: numberformat.EngineeringNotation, maxFrac: 0, value: 12345, want: "12E3"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			nf, err := numberformat.New("en", numberformat.Options{
				Notation:              tc.notation,
				MaximumFractionDigits: new(tc.maxFrac),
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := nf.FormatFloat(tc.value); got != tc.want {
				t.Errorf("FormatFloat(%v) [%s maxFrac=%d] = %q, want %q", tc.value, tc.notation, tc.maxFrac, got, tc.want)
			}
		})
	}
}

func TestNotationDirectedRounding(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		notation numberformat.Notation
		value    float64
		ceil     string
		floor    string
	}{
		{numberformat.ScientificNotation, -9.9, "-9E0", "-1E1"},
		{numberformat.ScientificNotation, math.Copysign(0, -1), "-0E0", "-0E0"},
		{numberformat.EngineeringNotation, -999.9, "-999E0", "-1E3"},
		{numberformat.EngineeringNotation, -9999.9, "-9E3", "-10E3"},
		{numberformat.CompactNotation, -999.9, "-999", "-1K"},
		{numberformat.CompactNotation, -9999.9, "-9K", "-10K"},
		{numberformat.CompactNotation, -999999.9, "-999K", "-1M"},
		{numberformat.CompactNotation, math.Copysign(0, -1), "-0", "-0"},
	} {
		for mode, want := range map[numberformat.RoundingMode]string{numberformat.CeilRoundingMode: tc.ceil, numberformat.FloorRoundingMode: tc.floor} {
			nf, err := numberformat.New("en", numberformat.Options{
				Notation:              tc.notation,
				MaximumFractionDigits: new(0),
				RoundingMode:          mode,
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := nf.FormatFloat(tc.value); got != want {
				t.Errorf("%s %s(%v) = %q, want %q", tc.notation, mode, tc.value, got, want)
			}
		}
	}
}
