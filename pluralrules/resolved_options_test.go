package pluralrules

import (
	"encoding/json/v2"
	"errors"
	"reflect"
	"regexp"
	"strconv"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/testcontract"
)

// TestResolvedOptionsJSONKeyOrder pins the marshaled key order to the ECMA-402
// §16.4.5 "Resolved Options of PluralRules Instances" table, so the JSON shape
// matches Node's Intl.PluralRules.prototype.resolvedOptions() exactly.
func TestResolvedOptionsJSONKeyOrder(t *testing.T) {
	t.Parallel()

	rules, err := New("en", Options{
		Notation:              CompactNotation,
		CompactDisplay:        ShortCompactDisplay,
		MinimumFractionDigits: new(1),
	})
	if err != nil {
		t.Fatal(err)
	}

	data, err := json.Marshal(rules.ResolvedOptions())
	if err != nil {
		t.Fatal(err)
	}

	want := []string{
		"locale",
		"type",
		"notation",
		"compactDisplay",
		"minimumIntegerDigits",
		"minimumFractionDigits",
		"maximumFractionDigits",
		"pluralCategories",
		"roundingIncrement",
		"roundingMode",
		"roundingPriority",
		"trailingZeroDisplay",
	}

	keyRe := regexp.MustCompile(`"([a-zA-Z]+)":`)
	matches := keyRe.FindAllStringSubmatch(string(data), -1)
	got := make([]string, 0, len(matches))
	for _, m := range matches {
		got = append(got, m[1])
	}

	// Filter got to only the keys we assert order for (all present keys must
	// appear in the spec order; optional absent keys like significant digits
	// are simply skipped in `want`).
	wantIndex := make(map[string]int, len(want))
	for i, k := range want {
		wantIndex[k] = i
	}
	last := -1
	for _, k := range got {
		idx, ok := wantIndex[k]
		if !ok {
			t.Fatalf("unexpected resolvedOptions key %q in %s", k, data)
		}
		if idx <= last {
			t.Errorf("resolvedOptions key %q out of ECMA-402 order\n got: %v\nwant order: %v", k, got, want)
		}
		last = idx
	}
}

func TestCategoryEncoding(t *testing.T) {
	t.Parallel()

	names := [...]string{"zero", "one", "two", "few", "many", "other"}
	for i := range 256 {
		c := Category(i)
		text, textErr := c.MarshalText()
		data, jsonErr := json.Marshal(c)
		if i >= len(names) {
			if !errors.Is(textErr, intl.ErrInvalidValue) || !errors.Is(jsonErr, intl.ErrInvalidValue) {
				t.Fatalf("Category(%d) encoded as %q (%v), JSON %s (%v)", i, text, textErr, data, jsonErr)
			}
			testcontract.AssertIntlError(t, jsonErr, intl.InvalidValue, "pluralrules", "category", strconv.Itoa(i), "")
			continue
		}
		if textErr != nil || string(text) != names[i] || jsonErr != nil || string(data) != strconv.Quote(names[i]) {
			t.Fatalf("Category(%d) encoded as %q (%v), JSON %s (%v)", i, text, textErr, data, jsonErr)
		}
		var restored Category
		if err := json.Unmarshal(data, &restored); err != nil || restored != c {
			t.Errorf("decoded %s as %d, %v", data, restored, err)
		}
	}
}

func TestResolvedPluralCategoriesRoundTrip(t *testing.T) {
	t.Parallel()
	for _, tag := range []string{"en", "ar"} {
		rules, err := New(tag, Options{})
		if err != nil {
			t.Fatal(err)
		}
		want := rules.ResolvedOptions()
		data, err := json.Marshal(want)
		if err != nil {
			t.Fatal(err)
		}
		var got ResolvedOptions
		if err := json.Unmarshal(data, &got); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("round trip %s = %#v, %v, want %#v", tag, got, err, want)
		}
	}
	for _, input := range []string{"", "One", "1", "unknown"} {
		category := Few
		if err := category.UnmarshalText([]byte(input)); !errors.Is(err, intl.ErrInvalidValue) || category != Few {
			t.Errorf("UnmarshalText(%q) = %v, category %v", input, err, category)
		}
	}
	var category Category
	if err := json.Unmarshal([]byte("99"), &category); err == nil {
		t.Fatal("accepted a numeric category")
	}
	category = Other
	if err := json.Unmarshal([]byte("null"), &category); !errors.Is(err, intl.ErrInvalidValue) || category != Other {
		t.Errorf("null decoded to %v, %v", category, err)
	}
	var opts ResolvedOptions
	err := json.Unmarshal([]byte(`{"pluralCategories":[null,"other"]}`), &opts)
	if e, ok := errors.AsType[*json.SemanticError](err); !ok || e.JSONPointer != "/pluralCategories/0" || !errors.Is(err, intl.ErrInvalidValue) {
		t.Errorf("null category error = %v", err)
	}
	testcontract.AssertIntlError(t, err, intl.InvalidValue, "pluralrules", "category", "null", "")
}
