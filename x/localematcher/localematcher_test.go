package localematcher_test

import (
	"errors"
	"strings"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/locale"
	"github.com/agentable/go-intl/x/localematcher"
)

func TestMatcherLookupRequiresAvailableResource(t *testing.T) {
	t.Parallel()
	matcher, err := localematcher.New(intltest.LocaleList(t, "de-DE"), localematcher.Options{Algorithm: intl.Lookup})
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := matcher.Match(intltest.LocaleList(t, "de-AT")); ok {
		t.Fatalf("lookup returned unavailable resource %q", got.String())
	}
	if got, ok := matcher.Match(intltest.LocaleList(t, "de-DE")); !ok || got.String() != "de-DE" {
		t.Fatalf("exact lookup = (%s, %v), want (de-DE, true)", got.String(), ok)
	}
}

func TestMatcherLookupContinuesAfterUnavailableParent(t *testing.T) {
	t.Parallel()
	matcher, err := localematcher.New(intltest.LocaleList(t, "de-DE", "en"), localematcher.Options{Algorithm: intl.Lookup})
	if err != nil {
		t.Fatal(err)
	}
	got, ok := matcher.Match(intltest.LocaleList(t, "de-AT", "en"))
	if !ok || got.String() != "en" {
		t.Fatalf("lookup = (%s, %v), want (en, true)", got.String(), ok)
	}
}

func TestNewValidation(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name      string
		tags      []string
		algorithm intl.LocaleMatcher
		want      error
		field     string
	}{
		{"unknown algorithm", []string{"en"}, intl.LocaleMatcher("invalid"), intl.ErrInvalidOption, "algorithm"},
		{"algorithm casing", []string{"en"}, intl.LocaleMatcher("LOOKUP"), intl.ErrInvalidOption, "algorithm"},
		{"available keyword", []string{"en-u-ca-gregory"}, "", intl.ErrInvalidValue, "availableLocales"},
		{"available attribute", []string{"en-u-foobar"}, "", intl.ErrInvalidValue, "availableLocales"},
		{"available wins evaluation order", []string{"en-u-nu-latn"}, intl.LocaleMatcher("invalid"), intl.ErrInvalidValue, "availableLocales"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := localematcher.New(intltest.LocaleList(t, tc.tags...), localematcher.Options{Algorithm: tc.algorithm})
			if got != nil || !errors.Is(err, tc.want) {
				t.Fatalf("New = (%v, %v), want nil, %v", got, err, tc.want)
			}
			detail, ok := errors.AsType[*intl.Error](err)
			if !ok || detail.Owner != "localematcher" || detail.Name != tc.field {
				t.Fatalf("error context = %#v", detail)
			}
		})
	}
}

func TestMatcherMatch(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name                 string
		available, requested []string
		algorithm            intl.LocaleMatcher
		want                 string
	}{
		{"proposal example", []string{"fr", "en"}, []string{"fr-XX", "en"}, "", "fr"},
		{"traditional Chinese", []string{"en", "zh-Hans", "zh-Hant", "ja"}, []string{"zh-HK"}, "", "zh-Hant"},
		{"simplified Chinese", []string{"en", "zh-Hans", "zh-Hant", "ja"}, []string{"zh-SG"}, "", "zh-Hans"},
		{"best fit returns actual resource", []string{"zh-Hant"}, []string{"zh-TW"}, "", "zh-Hant"},
		{"lookup does not add alias", []string{"zh-Hant-HK"}, []string{"zh-HK"}, intl.Lookup, ""},
		{"lookup does not add parent", []string{"zh-Hans"}, []string{"zh-SG"}, intl.Lookup, ""},
		{"lookup actual parent", []string{"de"}, []string{"de-AT"}, intl.Lookup, "de"},
		{"lookup strips unicode extension", []string{"en-US"}, []string{"en-US-u-ca-buddhist"}, intl.Lookup, "en-US"},
		{"best fit strips unicode extension", []string{"en-US"}, []string{"en-US-u-nu-thai"}, "", "en-US"},
		{"exact second request", []string{"en", "en-US"}, []string{"ko", "en-US-u-nu-thai"}, "", "en-US"},
		{"exact resource first", []string{"en-US", "en"}, []string{"ko", "en-US-u-nu-thai"}, "", "en-US"},
		{"exact without extension", []string{"en", "en-US"}, []string{"ko", "en-US"}, "", "en-US"},
		{"exact first request", []string{"en", "en-US"}, []string{"en-US-u-nu-thai"}, "", "en-US"},
		{"exact generic resource", []string{"en-US", "en"}, []string{"ko", "en"}, "", "en"},
		{"exact private use", []string{"en", "en-x-shop"}, []string{"ko", "en-u-nu-thai-x-shop"}, "", "en-x-shop"},
		{"tie on first request", []string{"en-US", "en"}, []string{"en-x-shop"}, "", "en-US"},
		{"reversed tie", []string{"en", "en-US"}, []string{"en-x-shop"}, "", "en"},
		{"tie with extension", []string{"en-US", "en"}, []string{"en-u-nu-thai-x-shop"}, "", "en-US"},
		{"lookup skips consecutive singletons", []string{"en-x-shop-a", "en-x-shop", "fr"}, []string{"en-u-nu-thai-x-shop-a-b-app", "fr"}, intl.Lookup, "en-x-shop"},
		{"lookup skips incomplete resource", []string{"en-x-shop-a", "fr"}, []string{"en-x-shop-a-b-app", "fr"}, intl.Lookup, "fr"},
		{"lookup keeps exact private use", []string{"en-x-shop-a", "en-x-shop"}, []string{"en-x-shop-a"}, intl.Lookup, "en-x-shop-a"},
		{"lookup truncates private use", []string{"en-US", "en"}, []string{"en-x-shop"}, intl.Lookup, "en"},
		{"tie without exact resource", []string{"en-US", "en"}, []string{"ko", "en-x-shop"}, "", "en-US"},
		{"tie across requests", []string{"fr", "en"}, []string{"fr-CA", "en"}, "", "fr"},
		{"later lower score", []string{"en", "fr"}, []string{"en-AU", "fr"}, "", "fr"},
		{"canonical case", []string{"EN-us"}, []string{"en-us"}, intl.Lookup, "en-US"},
		{"canonical aliases", []string{"he"}, []string{"iw"}, intl.Lookup, "he"},
		{"duplicate available", []string{"en-US", "EN-us"}, []string{"en-US"}, "", "en-US"},
		{"empty available", nil, []string{"en"}, "", ""},
		{"empty requested", []string{"en"}, nil, "", ""},
		{"distant language", []string{"en", "zh-Hant", "ja"}, []string{"ko"}, "", ""},
		{"well formed unknown locale", []string{"qaa-Qaaa-ZZ"}, []string{"qaa-Qaaa-ZZ"}, "", "qaa-Qaaa-ZZ"},
		{"private use containing u", []string{"en-x-u-ca-gregory"}, []string{"en-x-u-ca-gregory"}, intl.Lookup, "en-x-u-ca-gregory"},
		{"und differs from no match", []string{"und"}, []string{"und"}, intl.Lookup, "und"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			matcher, err := localematcher.New(intltest.LocaleList(t, tc.available...), localematcher.Options{Algorithm: tc.algorithm})
			if err != nil {
				t.Fatal(err)
			}
			got, ok := matcher.Match(intltest.LocaleList(t, tc.requested...))
			if ok != (tc.want != "") || ok && got.String() != tc.want {
				t.Fatalf("Match = (%s, %v), want (%s, %v)", got.String(), ok, tc.want, tc.want != "")
			}
		})
	}
}

func TestMatcherSnapshotsInputs(t *testing.T) {
	t.Parallel()
	available := intltest.LocaleList(t, "de-DE")
	matcher, err := localematcher.New(available, localematcher.Options{Algorithm: intl.Lookup})
	if err != nil {
		t.Fatal(err)
	}
	available[0] = intltest.LocaleList(t, "en")[0]
	if got, ok := matcher.Match(intltest.LocaleList(t, "de-AT")); ok {
		t.Fatalf("changed available: %s", got.String())
	}
	if got, ok := matcher.Match(intltest.LocaleList(t, "de-DE")); !ok || got.String() != "de-DE" {
		t.Fatalf("changed available: (%s,%v)", got.String(), ok)
	}
}

func TestMatcherPerKeyCatalog(t *testing.T) {
	t.Parallel()
	requested := intltest.LocaleList(t, "zh-SG")
	for _, tc := range []struct {
		name         string
		translations map[string]string
		want         string
	}{
		{"title", map[string]string{"en": "Title", "zh-Hans": "标题", "zh-Hant": "標題"}, "标题"},
		{"summary", map[string]string{"en": "Summary", "zh-Hant": "摘要"}, "摘要"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			available := make(locale.List, 0, len(tc.translations))
			for tag := range tc.translations {
				available = append(available, intltest.LocaleList(t, tag)[0])
			}
			matcher, err := localematcher.New(available, localematcher.Options{})
			if err != nil {
				t.Fatal(err)
			}
			matched, ok := matcher.Match(requested)
			if !ok {
				t.Fatal("no match")
			}
			if got := tc.translations[matched.String()]; got != tc.want {
				t.Fatalf("translation = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMatcherConcurrentRequests(t *testing.T) {
	t.Parallel()
	matcher, err := localematcher.New(intltest.LocaleList(t, "en", "en-US", "zh-Hans", "zh-Hant"), localematcher.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for range 16 {
		for _, tc := range []struct {
			requested []string
			want      string
		}{
			{[]string{"zh-HK"}, "zh-Hant"},
			{[]string{"zh-SG"}, "zh-Hans"},
			{[]string{"ko"}, ""},
			{[]string{"en-US"}, "en-US"},
			{[]string{"ko", "en-US-u-nu-thai"}, "en-US"},
			{[]string{"ko", "en"}, "en"},
		} {
			t.Run(strings.Join(tc.requested, ","), func(t *testing.T) {
				t.Parallel()
				requested := intltest.LocaleList(t, tc.requested...)
				for range 20 {
					got, ok := matcher.Match(requested)
					if ok != (tc.want != "") || ok && got.String() != tc.want {
						t.Fatalf("Match = (%s,%v), want %s", got.String(), ok, tc.want)
					}
				}
			})
		}
	}
}

func TestZeroMatcher(t *testing.T) {
	t.Parallel()
	var matcher localematcher.Matcher
	if got, ok := matcher.Match(intltest.LocaleList(t, "en")); ok {
		t.Fatalf("zero matcher = %s", got.String())
	}
}
