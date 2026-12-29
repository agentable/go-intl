package listformat

import (
	"slices"
	"testing"
)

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

func TestRegionalSpanishConnectors(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		tag       string
		kind      Type
		items     []string
		connector string
		want      string
	}{
		{"es-MX", Conjunction, []string{"uno", "iglesia"}, " e ", "uno e iglesia"},
		{"es-MX", Conjunction, []string{"uno", "hielo"}, " y ", "uno y hielo"},
		{"es-419", Disjunction, []string{"uno", "dos", "11 horas"}, " u ", "uno, dos u 11 horas"},
		{"es-419", Disjunction, []string{"uno", "dos", "11\u00a0horas"}, " o ", "uno, dos o 11\u00a0horas"},
	} {
		f, err := New(tc.tag, Options{Type: tc.kind})
		if err != nil {
			t.Fatal(err)
		}
		if got := f.ResolvedOptions().Locale.String(); got != tc.tag {
			t.Errorf("ResolvedOptions().Locale = %q, want %q", got, tc.tag)
		}
		if got := f.Format(tc.items); got != tc.want {
			t.Errorf("%s Format(%q) = %q, want %q", tc.tag, tc.items, got, tc.want)
		}
		if got := string(f.AppendFormat([]byte("+"), tc.items)); got != "+"+tc.want {
			t.Errorf("%s AppendFormat(%q) = %q, want %q", tc.tag, tc.items, got, "+"+tc.want)
		}
		parts := f.FormatToParts(tc.items)
		last := tc.items[len(tc.items)-1]
		ending := []Part{{PartLiteral, tc.connector}, {PartElement, last}}
		if n := len(parts); n < 2 || !slices.Equal(parts[n-2:], ending) {
			t.Errorf("%s FormatToParts(%q) = %#v, want ending %#v", tc.tag, tc.items, parts, ending)
		}
	}
}
