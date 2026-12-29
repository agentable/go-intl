package numberformat_test

import (
	"math"
	"testing"

	"github.com/agentable/go-intl/numberformat"
)

func TestScientificExponentRoundingCarry(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		notation  numberformat.Notation
		mode      numberformat.RoundingMode
		increment int
		sign      numberformat.SignDisplay
		value     float64
		want      string
	}{
		{name: "sci 999 carries to 1E3", notation: numberformat.ScientificNotation, value: 999, want: "1E3"},
		{name: "sci 999500 carries to 1E6", notation: numberformat.ScientificNotation, value: 999500, want: "1E6"},
		{name: "eng 999500 carries to 1E6", notation: numberformat.EngineeringNotation, value: 999500, want: "1E6"},
		{name: "sci 123 no carry", notation: numberformat.ScientificNotation, value: 123, want: "1E2"},
		{name: "eng 12345 no carry", notation: numberformat.EngineeringNotation, value: 12345, want: "12E3"},
		{name: "positive halfCeil", notation: numberformat.ScientificNotation, mode: numberformat.HalfCeilRoundingMode, value: 9.5, want: "1E1"},
		{name: "negative halfCeil", notation: numberformat.ScientificNotation, mode: numberformat.HalfCeilRoundingMode, value: -9.5, want: "-9E0"},
		{name: "positive halfFloor", notation: numberformat.ScientificNotation, mode: numberformat.HalfFloorRoundingMode, value: 9.5, want: "9E0"},
		{name: "negative halfFloor", notation: numberformat.ScientificNotation, mode: numberformat.HalfFloorRoundingMode, value: -9.5, want: "-1E1"},

		// Once the exponent changes, round the original input at the new scale.
		{name: "scientific increment", notation: numberformat.ScientificNotation, increment: 2, value: 9.5, want: "0E1"},
		{name: "engineering increment", notation: numberformat.EngineeringNotation, increment: 2, value: 999.5, want: "0E3"},
		{name: "below carry", notation: numberformat.CompactNotation, increment: 2, value: 998.99, want: "998"},
		{name: "negative carry", notation: numberformat.CompactNotation, increment: 2, value: -999.5, want: "-0K"},
		{name: "negative carry hides sign", notation: numberformat.CompactNotation, increment: 2, sign: numberformat.NegativeSignDisplay, value: -999.5, want: "0K"},
		{name: "exact thousand", notation: numberformat.CompactNotation, increment: 2, value: 1000, want: "2K"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			nf, err := numberformat.New("en", numberformat.Options{
				Notation:              tc.notation,
				MaximumFractionDigits: new(0),
				RoundingMode:          tc.mode,
				RoundingIncrement:     tc.increment,
				SignDisplay:           tc.sign,
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := nf.FormatFloat(tc.value); got != tc.want {
				t.Errorf("FormatFloat(%v) = %q, want %q", tc.value, got, tc.want)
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
