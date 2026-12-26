package listformat

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	cldrlist "github.com/agentable/go-intl/internal/cldr/list"
	"github.com/agentable/go-intl/internal/pattern"
)

func TestCompileListTemplatesRejectsMalformedData(t *testing.T) {
	t.Parallel()

	const valid = "{0} and {1}"
	for _, tc := range []struct {
		role     string
		patterns cldrlist.ListPattern
	}{
		{"pair", cldrlist.ListPattern{Pair: "{", Start: valid, Middle: valid, End: valid}},
		{"start", cldrlist.ListPattern{Pair: valid, Start: "{0}", Middle: valid, End: valid}},
		{"middle", cldrlist.ListPattern{Pair: valid, Start: valid, Middle: "{0}{1}{1}", End: valid}},
		{"end", cldrlist.ListPattern{Pair: valid, Start: valid, Middle: valid, End: "{0}{1}{2}"}},
	} {
		got, err := compileListTemplates(tc.patterns, "en")
		if got != nil || !errors.Is(err, pattern.ErrInvalid) || !strings.Contains(err.Error(), "en "+tc.role) {
			t.Errorf("%s: got (%v, %v), want no templates and a contextual invalid pattern error", tc.role, got, err)
		}
	}
}

func TestListFormatPreservesTemplateOrderAndParts(t *testing.T) {
	t.Parallel()
	templates, err := compileListTemplates(cldrlist.ListPattern{
		Pair: "P{1}/{0}Q", Start: "S{0}<{1}>s", Middle: "M{1}|{0}m", End: "E{1}+{0}e",
	}, "en")
	if err != nil {
		t.Fatal(err)
	}
	format := &ListFormat{templates: templates}
	for _, tc := range []struct {
		list  []string
		text  string
		parts []Part
	}{
		{nil, "", []Part{}},
		{[]string{"東京"}, "東京", []Part{{PartElement, "東京"}}},
		{[]string{"", "東京"}, "P東京/Q", []Part{{PartLiteral, "P"}, {PartElement, "東京"}, {PartLiteral, "/"}, {PartElement, ""}, {PartLiteral, "Q"}}},
		{[]string{"A", "B", "東京"}, "SA<E東京+Be>s", []Part{
			{PartLiteral, "S"}, {PartElement, "A"}, {PartLiteral, "<"}, {PartLiteral, "E"}, {PartElement, "東京"}, {PartLiteral, "+"}, {PartElement, "B"}, {PartLiteral, "e"}, {PartLiteral, ">s"},
		}},
		{[]string{"A", "B", "C", "D", "東京"}, "SA<MME東京+De|Cm|Bm>s", []Part{
			{PartLiteral, "S"}, {PartElement, "A"}, {PartLiteral, "<"}, {PartLiteral, "M"}, {PartLiteral, "M"},
			{PartLiteral, "E"}, {PartElement, "東京"}, {PartLiteral, "+"}, {PartElement, "D"}, {PartLiteral, "e"},
			{PartLiteral, "|"}, {PartElement, "C"}, {PartLiteral, "m"},
			{PartLiteral, "|"}, {PartElement, "B"}, {PartLiteral, "m"}, {PartLiteral, ">s"},
		}},
	} {
		if got := format.Format(tc.list); got != tc.text {
			t.Errorf("Format(%q) = %q, want %q", tc.list, got, tc.text)
		}
		if got := format.FormatToParts(tc.list); !reflect.DeepEqual(got, tc.parts) {
			t.Errorf("FormatToParts(%q) = %#v, want %#v", tc.list, got, tc.parts)
		}
	}
}
