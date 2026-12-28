package listformat

import "testing"

func TestFormatEqualsConcatOfParts(t *testing.T) {
	t.Parallel()

	f, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}

	lists := [][]string{
		nil,
		{"a"},
		{"a", "b"},
		{"a", "b", "c"},
		{"a", "b", "c", "d", "e"},
	}
	for _, list := range lists {
		got := f.Format(list)
		want := ""
		for _, p := range f.FormatToParts(list) {
			want += p.Value
		}
		if got != want {
			t.Errorf("Format(%v) = %q, concat(FormatToParts) = %q", list, got, want)
		}
		if app := string(f.AppendFormat(nil, list)); app != got {
			t.Errorf("AppendFormat(%v) = %q, want %q", list, app, got)
		}
	}
}
