package numberformat

import "testing"

func TestNumberFormatResolvedOptionsPointerSnapshot(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{
		MinimumFractionDigits: new(2),
		MaximumFractionDigits: new(2),
	})
	if err != nil {
		t.Fatal(err)
	}
	resolved := format.ResolvedOptions()
	if resolved.MinimumFractionDigits == nil || *resolved.MinimumFractionDigits != 2 {
		t.Fatalf("ResolvedOptions().MinimumFractionDigits = %v, want 2", resolved.MinimumFractionDigits)
	}

	*resolved.MinimumFractionDigits = 0

	got := format.ResolvedOptions()
	if got.MinimumFractionDigits == nil || *got.MinimumFractionDigits != 2 {
		t.Fatalf("ResolvedOptions().MinimumFractionDigits after caller mutation = %v, want 2", got.MinimumFractionDigits)
	}
}
