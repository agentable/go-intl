package localematcher_test

import (
	"errors"
	"slices"
	"strconv"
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
		{"unknown algorithm without resources", nil, "bad", intl.ErrInvalidOption, "algorithm"},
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
		{"pseudolocale wins catalog tie", []string{"en-psaccent", "en-US"}, []string{"en"}, "", "en-psaccent"},
		{"lookup skips consecutive singletons", []string{"en-x-shop-a", "en-x-shop", "fr"}, []string{"en-u-nu-thai-x-shop-a-b-app", "fr"}, intl.Lookup, "en-x-shop"},
		{"lookup skips incomplete resource", []string{"en-x-shop-a", "fr"}, []string{"en-x-shop-a-b-app", "fr"}, intl.Lookup, "fr"},
		{"lookup keeps exact private use", []string{"en-x-shop-a", "en-x-shop"}, []string{"en-x-shop-a"}, intl.Lookup, "en-x-shop-a"},
		{"lookup truncates private use", []string{"en-US", "en"}, []string{"en-x-shop"}, intl.Lookup, "en"},
		{"tie without exact resource", []string{"en-US", "en"}, []string{"ko", "en-x-shop"}, "", "en-US"},
		{"tie across requests", []string{"fr", "en"}, []string{"fr-CA", "en"}, "", "fr"},
		{"tie with a language rule", []string{"es-US", "en-Brai-US"}, []string{"sw-US"}, "", "es-US"},
		{"reversed language rule tie", []string{"en-Brai-US", "es-US"}, []string{"sw-US"}, "", "en-Brai-US"},
		{"tie above threshold", []string{"es-US", "en-Brai-US"}, []string{"sw-CA"}, "", ""},
		{"outside Maghreb", []string{"ar-DZ", "ar-EG"}, []string{"ar-JO"}, "", "ar-EG"},
		{"outside Maghreb reversed", []string{"ar-EG", "ar-DZ"}, []string{"ar-JO"}, "", "ar-EG"},
		{"within Maghreb", []string{"ar-EG", "ar-DZ"}, []string{"ar-MA"}, "", "ar-DZ"},
		{"within Maghreb reversed", []string{"ar-DZ", "ar-EG"}, []string{"ar-MA"}, "", "ar-DZ"},
		{"Arabic region tie", []string{"ar-LB", "ar-EG"}, []string{"ar-JO"}, "", "ar-LB"},
		{"Arabic region tie reversed", []string{"ar-EG", "ar-LB"}, []string{"ar-JO"}, "", "ar-EG"},
		{"closer script", []string{"es-US", "en-Brai-US"}, []string{"sw-Brai-US"}, "", "en-Brai-US"},
		{"duplicate preference", []string{"en", "fr"}, []string{"en-AU", "EN-au", "fr"}, "", "fr"},
		{"distinct Unicode extensions", []string{"en", "fr"}, []string{"en-AU-u-nu-thai", "en-AU-u-nu-latn", "fr"}, "", "en"},
		{"later lower score", []string{"en", "fr"}, []string{"en-AU", "fr"}, "", "fr"},
		{"canonical case", []string{"EN-us"}, []string{"en-us"}, intl.Lookup, "en-US"},
		{"canonical aliases", []string{"he"}, []string{"iw"}, intl.Lookup, "he"},
		{"duplicate available", []string{"en-US", "EN-us"}, []string{"en-US"}, "", "en-US"},
		{"empty available", nil, []string{"en"}, "", ""},
		{"empty lookup resources", nil, []string{"en"}, intl.Lookup, ""},
		{"empty requested", []string{"en"}, nil, "", ""},
		{"distant language", []string{"en", "zh-Hant", "ja"}, []string{"ko"}, "", ""},
		{"well formed unknown locale", []string{"qaa-Qaaa-ZZ"}, []string{"qaa-Qaaa-ZZ"}, "", "qaa-Qaaa-ZZ"},
		{"private use containing u", []string{"en-x-u-ca-gregory"}, []string{"en-x-u-ca-gregory"}, intl.Lookup, "en-x-u-ca-gregory"},
		{"und differs from no match", []string{"und"}, []string{"und"}, intl.Lookup, "und"},
		{"skip und", []string{"en", "fr"}, []string{"und", "fr"}, "", "fr"},
		{"skip und with extension", []string{"en", "fr"}, []string{"und-u-nu-thai", "fr"}, "", "fr"},
		{"exact transformed und", []string{"en", "und-t-fr"}, []string{"und-t-fr"}, "", "und-t-fr"},
		{"unrelated transformed und", []string{"und-t-fr", "fr"}, []string{"en"}, "", ""},
		{"und with explicit script", []string{"en", "ar"}, []string{"und-Arab"}, "", "ar"},
		{"exact und resource", []string{"und", "en"}, []string{"und"}, "", "und"},
		{"und resource alone", []string{"und"}, []string{"en"}, "", ""},
		{"private und resource", []string{"und-x-archive", "fr"}, []string{"en"}, "", ""},
		{"distinct private und", []string{"und-x-archive", "fr"}, []string{"und-x-app"}, "", ""},
		{"later private und match", []string{"und-x-archive", "fr"}, []string{"ko", "und-u-nu-thai-x-archive"}, "", "und-x-archive"},
		{"lookup truncates und", []string{"und"}, []string{"und-x-app"}, intl.Lookup, "und"},
		{"shared script and region", []string{"fr-CH", "es"}, []string{"de-CH"}, "", "fr-CH"},
		{"lookup requires prefix", []string{"fr-CH", "es"}, []string{"de-CH"}, intl.Lookup, ""},
		{"different region", []string{"fr-FR", "es"}, []string{"de-CH"}, "", ""},
		{"cross-script fourth choice", []string{"zh"}, []string{"fr", "de", "es", "ug"}, "", "zh"},
		{"cross-script fifth choice", []string{"zh"}, []string{"fr", "de", "es", "en", "ug"}, "", ""},
		{"reverse cross-script request", []string{"ug"}, []string{"zh"}, "", ""},
		{"Swiss German preference", []string{"fr-CH", "de"}, []string{"gsw-CH"}, "", "de"},
		{"Swiss German resource", []string{"gsw-CH"}, []string{"de-CH"}, "", "gsw-CH"},
		{"first exact private use", []string{"en", "en-x-shop", "fr"}, []string{"en-u-nu-thai-x-shop", "fr"}, "", "en-x-shop"},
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

func TestMatcherRequestPenalty(t *testing.T) {
	t.Parallel()
	matcher, err := localematcher.New(locale.MustParseList("fr-FR"), localematcher.Options{})
	if err != nil {
		t.Fatal(err)
	}
	misses := make(locale.List, 21)
	for i := range misses {
		misses[i] = locale.MustParse("qaa-Qaaa-ZZ-x-" + strconv.Itoa(i))
	}
	fr := locale.MustParse("fr-FR-u-nu-thai")
	lookup, err := localematcher.New(locale.MustParseList("fr-FR"), localematcher.Options{Algorithm: intl.Lookup})
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := lookup.Match(slices.Concat(misses, locale.List{fr})); !ok || got.String() != "fr-FR" {
		t.Errorf("lookup choice 22 = (%s, %v), want (fr-FR, true)", got, ok)
	}
	for _, tc := range []struct {
		name      string
		requested locale.List
		wantMatch bool
	}{
		{"no match", misses, false},
		{"choice 21", slices.Concat(misses[:20], locale.List{fr}), true},
		{"choice 22", slices.Concat(misses, locale.List{fr}), false},
		{"duplicate costs nothing", slices.Concat(misses[:20], locale.List{misses[0], fr}), true},
		{"first choice", slices.Concat(locale.List{fr}, misses), true},
	} {
		got, ok := matcher.Match(tc.requested)
		if ok != tc.wantMatch || ok && got.String() != "fr-FR" {
			t.Errorf("%s: Match = (%s, %v), want match %v", tc.name, got, ok, tc.wantMatch)
		}
	}
	for _, tc := range []struct {
		resource, request string
		lastMatch         int
	}{{"en-GB", "en-AU", 21}, {"en-US", "en-CA", 20}} {
		m, err := localematcher.New(locale.MustParseList(tc.resource), localematcher.Options{})
		if err != nil {
			t.Fatal(err)
		}
		for _, position := range []int{tc.lastMatch, tc.lastMatch + 1} {
			request := slices.Concat(misses[:position-1], locale.MustParseList(tc.request))
			if got, ok := m.Match(request); ok != (position == tc.lastMatch) || ok && got.String() != tc.resource {
				t.Errorf("%s at choice %d for %s = (%s, %v), last match %d", tc.request, position, tc.resource, got, ok, tc.lastMatch)
			}
		}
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
	priority := intltest.LocaleList(t, "en", "zh-Hans", "zh-Hant")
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
			for _, loc := range priority {
				if _, exists := tc.translations[loc.String()]; exists {
					available = append(available, loc)
				}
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

func TestEmptyCatalogAndUnd(t *testing.T) {
	t.Parallel()
	requested := locale.MustParseList("und-u-nu-thai")
	und := locale.List{{}}
	for _, algorithm := range []intl.LocaleMatcher{"", intl.BestFit, intl.Lookup} {
		for _, available := range []locale.List{nil, und} {
			m, err := localematcher.New(available, localematcher.Options{Algorithm: algorithm})
			if err != nil {
				t.Fatal(err)
			}
			got, ok := m.Match(requested)
			if ok != (len(available) != 0) || ok && got.String() != "und" {
				t.Errorf("%q with %v: Match = (%s, %v)", algorithm, available, got, ok)
			}
		}
	}
}
