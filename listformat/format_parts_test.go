package listformat

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestFormatEqualsConcatOfParts(t *testing.T) {
	t.Parallel()

	f, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}

	long := make([]string, 1, 257)
	long[0] = "first"
	for i := range 32 {
		long = append(long, "", "same", "same", ", ", "{1}", "\x00", "🍎", strconv.Itoa(i))
	}
	lists := [][]string{
		nil,
		{"a"},
		{"a", "b"},
		{"a", "b", "c"},
		{"a", "b", "c", "d", "e"},
		long,
	}
	for _, list := range lists {
		original := slices.Clone(list)
		got := f.Format(list)
		var text strings.Builder
		var elements []string
		for _, p := range f.FormatToParts(list) {
			text.WriteString(p.Value)
			if p.Type == PartElement {
				elements = append(elements, p.Value)
			}
		}
		if got != text.String() || string(f.AppendFormat([]byte(">"), list)) != ">"+got {
			t.Errorf("inconsistent output for %d elements: %q, parts %q", len(list), got, text.String())
		}
		if !slices.Equal(elements, original) || !slices.Equal(list, original) {
			t.Errorf("element order or input changed for %d elements", len(list))
		}
	}
}

func TestLocalizedConnectors(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		tag       string
		kind      Type
		style     Style
		items     []string
		connector string
		want      string
	}{
		{"he", Conjunction, LongStyle, []string{"A", "B", "C"}, " ו-", "A, B ו-C"},
		{"he", Conjunction, LongStyle, []string{"A", "B", "ב"}, " ו", "A, B וב"},
		{"he", Conjunction, LongStyle, []string{"A", "B", ""}, " ו", "A, B ו"},
		{"es", Disjunction, LongStyle, []string{"A", "8", ""}, " o ", "A, 8 o "},
		{"es", Conjunction, LongStyle, []string{"A", "H"}, " y ", "A y H"},
		{"es", Disjunction, LongStyle, []string{"A", "B", "h"}, " o ", "A, B o h"},
		{"es", Conjunction, LongStyle, []string{"A", "B", "HIELO"}, " y ", "A, B y HIELO"},
		{"he", Conjunction, LongStyle, []string{"A", "\ufb01"}, " ו-", "A ו-\ufb01"},
		{"es-MX", Conjunction, LongStyle, []string{"uno", "iglesia"}, " e ", "uno e iglesia"},
		{"es-MX", Conjunction, LongStyle, []string{"uno", "hielo"}, " y ", "uno y hielo"},
		{"es-419", Disjunction, LongStyle, []string{"uno", "dos", "11 horas"}, " u ", "uno, dos u 11 horas"},
		{"es-419", Disjunction, LongStyle, []string{"uno", "dos", "11\u00a0horas"}, " o ", "uno, dos o 11\u00a0horas"},
		{"da", Disjunction, LongStyle, []string{"A", "B"}, " eller ", "A eller B"},
		{"da", Disjunction, ShortStyle, []string{"A", "B"}, " el. ", "A el. B"},
		{"da", Disjunction, NarrowStyle, []string{"A", "B", "C"}, " el. ", "A, B el. C"},
		{"he", Conjunction, LongStyle, []string{"A", "\u200fב"}, " ו-", "A ו-\u200fב"},
		{"he", Conjunction, LongStyle, []string{"A", "ב\u200f"}, " ו", "A וב\u200f"},
		{"he", Conjunction, LongStyle, []string{"A", "B", "\u0301ב"}, " ו-", "A, B ו-\u0301ב"},
		{"he", Conjunction, LongStyle, []string{"A", "B", "\u05b0A"}, " ו", "A, B ו\u05b0A"},
	} {
		f, err := New(tc.tag, Options{Type: tc.kind, Style: tc.style})
		if err != nil {
			t.Fatal(err)
		}
		if got := f.ResolvedOptions().Locale.String(); got != tc.tag {
			t.Errorf("ResolvedOptions().Locale = %q, want %q", got, tc.tag)
		}
		if got := f.Format(tc.items); got != tc.want {
			t.Errorf("%s Format(%q) = %q, want %q", tc.tag, tc.items, got, tc.want)
		}
		want := "+" + tc.want
		for _, capacity := range []int{len(want) - 1, len(want)} {
			buf := make([]byte, 1, capacity)
			buf[0] = '+'
			got := f.AppendFormat(buf, tc.items)
			if string(got) != want || (capacity == len(want) && &got[0] != &buf[0]) {
				t.Errorf("%s AppendFormat(%q, cap %d) = %q, cap %d, want %q", tc.tag, tc.items, capacity, got, cap(got), want)
			}
		}
		parts := f.FormatToParts(tc.items)
		last := tc.items[len(tc.items)-1]
		ending := []Part{{PartLiteral, tc.connector}, {PartElement, last}}
		if n := len(parts); n < 2 || !slices.Equal(parts[n-2:], ending) {
			t.Errorf("%s FormatToParts(%q) = %#v, want ending %#v", tc.tag, tc.items, parts, ending)
		}
	}
}
