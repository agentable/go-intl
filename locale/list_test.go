package locale

import (
	"encoding/json/v2"
	"errors"
	"slices"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/testcontract"
)

func TestParseList(t *testing.T) {
	t.Parallel()

	got, err := ParseList("en-us", "zh-Hans-CN-u-nu-latn")
	if err != nil {
		t.Fatalf("ParseList err = %v", err)
	}
	want := []string{"en-US", "zh-Hans-CN-u-nu-latn"}
	if len(got) != len(want) {
		t.Fatalf("ParseList() length = %d, want %d", len(got), len(want))
	}
	for i := range got {
		if got[i].String() != want[i] {
			t.Fatalf("ParseList()[%d] = %q, want %q", i, got[i].String(), want[i])
		}
	}
}

func TestParseListRejectsInvalidLocale(t *testing.T) {
	t.Parallel()

	if _, err := ParseList("en-US", ""); err == nil {
		t.Fatal("ParseList with invalid locale succeeded, want error")
	}
}

func TestLocaleJSONNull(t *testing.T) {
	t.Parallel()

	loc := MustParse("fr-CA")
	err := json.Unmarshal([]byte("null"), &loc)
	if !errors.Is(err, intl.ErrInvalidValue) || loc.String() != "fr-CA" {
		t.Fatalf("null decoded to %s, error = %v", loc, err)
	}
	testcontract.AssertIntlError(t, err, intl.InvalidValue, "locale", "languageTag", "null", "")

	var row struct {
		Prefs List `json:"prefs"`
	}
	err = json.Unmarshal([]byte(`{"prefs":[null,"qaa-FR-u-nu-thai"]}`), &row)
	if e, ok := errors.AsType[*json.SemanticError](err); !ok || e.JSONPointer != "/prefs/0" || !errors.Is(err, intl.ErrInvalidValue) {
		t.Errorf("null locale list entry error = %v", err)
	}
	var prefs List
	if err := json.Unmarshal([]byte(`["und","iw","qaa-FR-u-nu-thai"]`), &prefs); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(prefs.Strings(), []string{"und", "he", "qaa-FR-u-nu-thai"}) {
		t.Errorf("decoded locales = %v", prefs)
	}
	optional := &loc
	if err := json.Unmarshal([]byte("null"), &optional); err != nil || optional != nil {
		t.Errorf("optional locale = %v, error = %v", optional, err)
	}
}

func TestListStringsPreservesListOrder(t *testing.T) {
	t.Parallel()

	enUS := parseLocaleForTest("en-us")
	zh := parseLocaleForTest("zh-Hans-CN-u-nu-latn")

	got := List{
		enUS,
		parseLocaleForTest("en-US"),
		zh,
		enUS,
	}.Strings()
	want := []string{"en-US", "en-US", "zh-Hans-CN-u-nu-latn", "en-US"}
	if !slices.Equal(got, want) {
		t.Fatalf("List.Strings() = %v, want %v", got, want)
	}
	got[0] = "mutated"
	nextWant := []string{"en-US", "zh-Hans-CN-u-nu-latn"}
	if next := (List{enUS, zh}).Strings(); !slices.Equal(next, nextWant) {
		t.Fatalf("List.Strings() after caller mutation = %v, want %v", next, nextWant)
	}
}
