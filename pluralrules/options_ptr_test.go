package pluralrules

import "testing"

func TestOptionsPointerValuesCopiedDuringConstruction(t *testing.T) {
	t.Parallel()

	digits := 2
	rules, err := New("en", Options{
		Type:                  Ordinal,
		MinimumFractionDigits: &digits,
		Notation:              CompactNotation,
		CompactDisplay:        LongCompactDisplay,
		RoundingMode:          TruncRoundingMode,
	})
	if err != nil {
		t.Fatal(err)
	}
	digits = 0

	resolved := rules.ResolvedOptions()
	if resolved.Type != Ordinal ||
		resolved.Notation != CompactNotation ||
		resolved.CompactDisplay != LongCompactDisplay ||
		resolved.RoundingMode != TruncRoundingMode ||
		resolved.MinimumFractionDigits == nil ||
		*resolved.MinimumFractionDigits != 2 {
		t.Fatalf("ResolvedOptions() = %#v, want copied option values", resolved)
	}
	if got := rules.SelectInt(1); got != One {
		t.Fatalf("SelectInt(1) = %s, want %s", got, One)
	}
}
