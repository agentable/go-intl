package locale

import "testing"

func TestOptionsPointerValuesCopiedDuringConstruction(t *testing.T) {
	t.Parallel()

	numeric := true
	loc, err := New("en", Options{Calendar: "gregory", Numeric: &numeric})
	if err != nil {
		t.Fatal(err)
	}
	numeric = false

	if !loc.Numeric() {
		t.Fatal("Numeric() = false, want true")
	}
	if got := loc.Calendar(); got != "gregory" {
		t.Fatalf("Calendar() = %q, want gregory", got)
	}
}
