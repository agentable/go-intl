package durationformat

import (
	"testing"

	"github.com/agentable/go-intl/internal/decimal"
	ecma402nf "github.com/agentable/go-intl/internal/ecma402/numberformat"
)

func TestDurationFractionalNumberOptions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		resolved ResolvedOptions
		wantMin  int
		wantMax  int
	}{
		{name: "default precision", wantMin: 0, wantMax: 9},
		{name: "explicit fractional digits", resolved: ResolvedOptions{FractionalDigits: new(3)}, wantMin: 3, wantMax: 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := fractionalDigitOptions(ecma402nf.DefaultDecimalOptions(), tc.resolved)
			if got.MinimumFractionDigits != tc.wantMin {
				t.Fatalf("MinimumFractionDigits = %d, want %d", got.MinimumFractionDigits, tc.wantMin)
			}
			if got.MaximumFractionDigits != tc.wantMax {
				t.Fatalf("MaximumFractionDigits = %d, want %d", got.MaximumFractionDigits, tc.wantMax)
			}
			if got.RoundingMode != decimal.RoundTrunc {
				t.Fatalf("RoundingMode = %v, want %v", got.RoundingMode, decimal.RoundTrunc)
			}
		})
	}
}
