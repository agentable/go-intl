package listformat

import (
	"encoding/json/v2"
	"testing"
)

func TestFormatToPartsEmptyIsSlice(t *testing.T) {
	t.Parallel()

	f, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}

	parts := f.FormatToParts(nil)
	if parts == nil {
		t.Error("FormatToParts([]) = nil, want empty non-nil slice")
	}
	data, err := json.Marshal(parts)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "[]" {
		t.Errorf("json.Marshal(FormatToParts([])) = %s, want []", data)
	}
}
