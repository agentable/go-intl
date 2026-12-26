package datetimeformat

import "testing"

func TestOptionsBoolPointerValuesCopiedDuringConstruction(t *testing.T) {
	t.Parallel()

	hour12 := false
	format, err := New("en-US", Options{
		Hour:   NumericFieldStyle,
		Hour12: &hour12,
	})
	if err != nil {
		t.Fatal(err)
	}
	hour12 = true

	if got := format.ResolvedOptions().Hour12; got == nil || *got {
		t.Fatalf("ResolvedOptions().Hour12 = %v, want false", got)
	}
}
