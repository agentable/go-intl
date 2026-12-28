package listformat

import (
	"encoding/json/v2"
	"testing"
)

func TestFormatToPartsEmptyJSON(t *testing.T) {
	t.Parallel()

	f, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		list []string
		want string
	}{
		{nil, "[]"},
		{[]string{""}, `[{"type":"element","value":""}]`},
	} {
		parts := f.FormatToParts(tc.list)
		if parts == nil {
			t.Fatalf("FormatToParts(%q) = nil, want a non-nil slice", tc.list)
		}
		data, err := json.Marshal(parts)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != tc.want {
			t.Errorf("json.Marshal(FormatToParts(%q)) = %s, want %s", tc.list, data, tc.want)
		}
	}
}
