package pluralrules

import (
	"encoding/json/v2"
	"errors"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/testcontract"
)

func TestResolvedOptionsJSONKeyOrder(t *testing.T) {
	t.Parallel()
	keyRe := regexp.MustCompile(`"([a-zA-Z]+)":`)
	for _, min := range []*int{new(1), nil} {
		rules, err := New("en", Options{Notation: CompactNotation, CompactDisplay: ShortCompactDisplay, MinimumFractionDigits: min})
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(rules.ResolvedOptions())
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"locale", "type", "notation", "compactDisplay", "minimumIntegerDigits", "minimumFractionDigits", "maximumFractionDigits"}
		if min == nil {
			want = append(want, "minimumSignificantDigits", "maximumSignificantDigits")
		}
		want = append(want, "pluralCategories", "roundingIncrement", "roundingMode", "roundingPriority", "trailingZeroDisplay")
		var got []string
		for _, m := range keyRe.FindAllStringSubmatch(string(data), -1) {
			got = append(got, m[1])
		}
		if !slices.Equal(got, want) {
			t.Errorf("resolved keys = %v, want %v", got, want)
		}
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
