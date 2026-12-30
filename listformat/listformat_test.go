package listformat

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/internal/testcontract"
	"github.com/agentable/go-intl/locale"
)

func TestListFormatResolvedOptionsDefaults(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{})
	if err != nil {
		t.Fatalf("New(en-US) error = %v", err)
	}

	got := format.ResolvedOptions()
	if got.Locale.String() != "en-US" {
		t.Fatalf("ResolvedOptions().Locale = %q, want en-US", got.Locale.String())
	}
	if got.Type != Conjunction {
		t.Fatalf("ResolvedOptions().Type = %q, want %q", got.Type, Conjunction)
	}
	if got.Style != LongStyle {
		t.Fatalf("ResolvedOptions().Style = %q, want %q", got.Style, LongStyle)
	}
}

func TestListFormatRejectsInvalidOptions(t *testing.T) {
	t.Parallel()

	loc := intltest.Locale(t, "iw-il")
	tests := []struct {
		name         string
		opts         Options
		wantName     string
		wantValue    string
		wantExpected string
	}{
		{
			name:         "locale matcher",
			opts:         Options{LocaleMatcher: "bad", Type: "bad", Style: "bad"},
			wantName:     "localeMatcher",
			wantValue:    "bad",
			wantExpected: `one of "lookup", "best fit"`,
		},
		{
			name:         "type",
			opts:         Options{Type: "bad", Style: "bad"},
			wantName:     "type",
			wantValue:    "bad",
			wantExpected: `one of "conjunction", "disjunction", "unit"`,
		},
		{
			name:         "style",
			opts:         Options{Style: Style("bad")},
			wantName:     "style",
			wantValue:    "bad",
			wantExpected: `one of "long", "short", "narrow"`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, singleErr := New("iw-il", tc.opts)
			_, listErr := NewForLocales(locale.List{loc}, tc.opts)
			for name, err := range map[string]error{"New": singleErr, "NewForLocales": listErr} {
				if !errors.Is(err, intl.ErrInvalidOption) {
					t.Fatalf("%s() error = %v, want intl.ErrInvalidOption", name, err)
				}
				testcontract.AssertOptionError(t, err, "listformat", intl.InvalidOption, tc.wantName, tc.wantValue, "he-IL")
				testcontract.AssertOptionExpected(t, err, tc.wantExpected)
			}
		})
	}
}

func TestListFormatFormatConjunctionLong(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{})
	if err != nil {
		t.Fatalf("New(en-US) error = %v", err)
	}

	if got := format.Format([]string{"A", "B", "C"}); got != "A, B, and C" {
		t.Fatalf("Format(A, B, C) = %q, want %q", got, "A, B, and C")
	}
}

func TestListFormatFormatBoundaryLengths(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{})
	if err != nil {
		t.Fatalf("New(en-US) error = %v", err)
	}

	tests := []struct {
		name string
		list []string
		want string
	}{
		{name: "empty", list: nil, want: ""},
		{name: "single", list: []string{"A"}, want: "A"},
		{name: "pair", list: []string{"A", "B"}, want: "A and B"},
		{name: "many", list: []string{"A", "B", "C", "D"}, want: "A, B, C, and D"},
		{name: "multiple middle elements", list: []string{"A", "B", "C", "D", "E"}, want: "A, B, C, D, and E"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := format.Format(tc.list); got != tc.want {
				t.Fatalf("Format(%v) = %q, want %q", tc.list, got, tc.want)
			}
		})
	}
}

func TestListFormatFormatTreatsElementPlaceholdersAsText(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{})
	if err != nil {
		t.Fatalf("New(en-US) error = %v", err)
	}

	if got := format.Format([]string{"{1}", "B"}); got != "{1} and B" {
		t.Fatalf("Format({1}, B) = %q, want %q", got, "{1} and B")
	}
}

func TestListFormatFormatEqualsFormatToPartsJoin(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{})
	if err != nil {
		t.Fatalf("New(en-US) error = %v", err)
	}

	tests := []struct {
		name string
		list []string
	}{
		{name: "empty", list: nil},
		{name: "single", list: []string{"A"}},
		{name: "pair", list: []string{"A", "B"}},
		{name: "many", list: []string{"A", "B", "C", "D"}},
		{name: "placeholder text", list: []string{"{1}", "B"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := format.Format(tc.list)
			if want := listPartsText(format.FormatToParts(tc.list)); got != want {
				t.Fatalf("Format(%v) = %q, want joined FormatToParts %q", tc.list, got, want)
			}
		})
	}
}

func TestListFormatFormatToPartsPair(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{})
	if err != nil {
		t.Fatalf("New(en-US) error = %v", err)
	}

	got := format.FormatToParts([]string{"A", "B"})
	want := []Part{
		{Type: PartElement, Value: "A"},
		{Type: PartLiteral, Value: " and "},
		{Type: PartElement, Value: "B"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts(A, B) = %#v, want %#v", got, want)
	}
}

func TestListFormatFormatToPartsBoundaryLengths(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{})
	if err != nil {
		t.Fatalf("New(en-US) error = %v", err)
	}

	tests := []struct {
		name string
		list []string
		want []Part
	}{
		{name: "empty", list: nil, want: []Part{}},
		{name: "single empty element", list: []string{""}, want: []Part{{Type: PartElement, Value: ""}}},
		{
			name: "single",
			list: []string{"A"},
			want: []Part{{Type: PartElement, Value: "A"}},
		},
		{
			name: "many",
			list: []string{"A", "B", "C"},
			want: []Part{
				{Type: PartElement, Value: "A"},
				{Type: PartLiteral, Value: ", "},
				{Type: PartElement, Value: "B"},
				{Type: PartLiteral, Value: ", and "},
				{Type: PartElement, Value: "C"},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := format.FormatToParts(tc.list); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("FormatToParts(%q) = %#v, want %#v", tc.list, got, tc.want)
			}
		})
	}
}

func listPartsText(parts []Part) string {
	var b strings.Builder
	for _, part := range parts {
		b.WriteString(part.Value)
	}
	return b.String()
}

func TestSupportedLocalesOf(t *testing.T) {
	t.Parallel()

	requested := locale.List{intltest.Locale(t, "fr-FR"), intltest.Locale(t, "en-US"), intltest.Locale(t, "zh-Hans-CN")}
	got, err := SupportedLocalesOf(requested, intl.Lookup)
	if err != nil {
		t.Fatalf("SupportedLocalesOf() error = %v", err)
	}
	testcontract.AssertLocaleListStrings(t, "SupportedLocalesOf()", got, []string{"fr-FR", "en-US", "zh-Hans-CN"})
}

func TestSupportedLocalesOfRejectsInvalidLocaleMatcher(t *testing.T) {
	t.Parallel()

	requested := locale.List{intltest.Locale(t, "en-US")}
	_, err := SupportedLocalesOf(requested, intl.LocaleMatcher("bogus"))
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("SupportedLocalesOf() error = %v, want intl.ErrInvalidOption", err)
	}
	testcontract.AssertOptionError(t, err, "listformat", intl.InvalidOption, "localeMatcher", "bogus", "en-US")
	testcontract.AssertOptionExpected(t, err, `one of "lookup", "best fit"`)
}
