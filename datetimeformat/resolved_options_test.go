package datetimeformat

import "testing"

func TestDateTimeFormatResolvedOptionsPointerSnapshot(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{
		Hour:                   NumericFieldStyle,
		Hour12:                 new(true),
		FractionalSecondDigits: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	resolved := format.ResolvedOptions()
	if resolved.Hour12 == nil || !*resolved.Hour12 {
		t.Fatalf("ResolvedOptions().Hour12 = %v, want true", resolved.Hour12)
	}
	if resolved.FractionalSecondDigits != 3 {
		t.Fatalf("ResolvedOptions().FractionalSecondDigits = %d, want 3", resolved.FractionalSecondDigits)
	}

	*resolved.Hour12 = false

	got := format.ResolvedOptions()
	if got.Hour12 == nil || !*got.Hour12 {
		t.Fatalf("ResolvedOptions().Hour12 after caller mutation = %v, want true", got.Hour12)
	}
}
