package ecma402

import (
	"errors"
	"slices"
	"testing"

	intl "github.com/agentable/go-intl"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/internal/localematcher"
	"github.com/agentable/go-intl/locale"
)

func TestBestFitRequestsTreatsNilAndEmptyAsOmitted(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		locales locale.List
	}{
		{name: "nil", locales: nil},
		{name: "empty", locales: locale.List{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := bestFitRequests(tc.locales); got != nil {
				t.Fatalf("bestFitRequests(%s) = %v, want nil", tc.name, got)
			}
		})
	}
}

func TestBestFitRequestsDedupesCanonicalLocalesAndClones(t *testing.T) {
	t.Parallel()

	locales := locale.List{intltest.Locale(t, "en-us"), intltest.Locale(t, "fr"), intltest.Locale(t, "en-US")}
	got := bestFitRequests(locales)
	want := []string{"en-US", "fr"}
	if !slices.Equal(got, want) {
		t.Fatalf("bestFitRequests() = %v, want %v", got, want)
	}

	got[0] = "mutated"
	next := bestFitRequests(locales)
	if !slices.Equal(next, want) {
		t.Fatalf("bestFitRequests() after caller mutation = %v, want %v", next, want)
	}
}

func TestCanonicalLocaleListDedupesCanonicalLocales(t *testing.T) {
	t.Parallel()

	locales := locale.List{intltest.Locale(t, "en-us"), intltest.Locale(t, "fr"), intltest.Locale(t, "en-US")}
	got := CanonicalLocaleList(locales)
	want := []string{"en-US", "fr"}
	if !slices.Equal(got.Strings(), want) {
		t.Fatalf("CanonicalLocaleList() = %v, want %v", got.Strings(), want)
	}
}

func TestValidationLocaleUsesFirstCanonicalRequestOrDefault(t *testing.T) {
	t.Parallel()

	got := ValidationLocale(locale.List{intltest.Locale(t, "fr-ca"), intltest.Locale(t, "en-US")})
	if got.String() != "fr-CA" {
		t.Fatalf("ValidationLocale(requested) = %q, want fr-CA", got.String())
	}

	got = ValidationLocale(nil)
	if got.String() != DefaultLocale() {
		t.Fatalf("ValidationLocale(nil) = %q, want %q", got.String(), DefaultLocale())
	}
}

func TestValidationLocaleUsesDefaultLocaleOverride(t *testing.T) {
	restore := OverrideDefaultLocaleForTest("fr")
	t.Cleanup(restore)

	got := ValidationLocale(nil)
	if got.String() != "fr" {
		t.Fatalf("ValidationLocale(nil) = %q, want fr", got.String())
	}
}

func TestSupportedLocalesCanonicalizesBeforeFiltering(t *testing.T) {
	t.Parallel()

	requested := locale.List{intltest.Locale(t, "fr-ca"), intltest.Locale(t, "en-US"), intltest.Locale(t, "fr-CA"), intltest.Locale(t, "xh")}
	got, err := SupportedLocalesOf(SupportedLocalesOptions{Matcher: localematcher.NewMatcher([]string{"en-US", "fr"}, nil), Requested: requested, LocaleMatcher: intl.Lookup})
	if err != nil {
		t.Fatal(err)
	}
	want := locale.List{intltest.Locale(t, "fr-CA"), intltest.Locale(t, "en-US")}
	if len(got) != len(want) {
		t.Fatalf("SupportedLocales() length = %d, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if got[i].String() != want[i].String() {
			t.Fatalf("SupportedLocales()[%d] = %q, want %q", i, got[i].String(), want[i].String())
		}
	}
}

func TestSupportedLocalesOfAppliesLocaleMatcherOption(t *testing.T) {
	t.Parallel()

	requested := locale.List{intltest.Locale(t, "en-US"), intltest.Locale(t, "fr-CA")}
	got, err := SupportedLocalesOf(SupportedLocalesOptions{
		Owner:         "testformat",
		Matcher:       localematcher.NewMatcher([]string{"en", "fr"}, nil),
		Requested:     requested,
		LocaleMatcher: intl.Lookup,
	})
	if err != nil {
		t.Fatalf("SupportedLocalesOf(lookup) error = %v", err)
	}
	want := locale.List{intltest.Locale(t, "en-US"), intltest.Locale(t, "fr-CA")}
	if len(got) != len(want) {
		t.Fatalf("SupportedLocalesOf() length = %d, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if got[i].String() != want[i].String() {
			t.Fatalf("SupportedLocalesOf()[%d] = %q, want %q", i, got[i].String(), want[i].String())
		}
	}

	got, err = SupportedLocalesOf(SupportedLocalesOptions{
		Owner:     "testformat",
		Matcher:   localematcher.NewMatcher([]string{"en", "fr"}, nil),
		Requested: requested,
	})
	if err != nil {
		t.Fatalf("SupportedLocalesOf(omitted matcher) error = %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("SupportedLocalesOf(omitted matcher) length = %d, want %d: %v", len(got), len(want), got)
	}

	got, err = SupportedLocalesOf(SupportedLocalesOptions{
		Owner:         "testformat",
		Matcher:       localematcher.NewMatcher([]string{"en"}, nil),
		Requested:     requested,
		LocaleMatcher: intl.LocaleMatcher("fast"),
	})
	if got != nil {
		t.Fatalf("SupportedLocalesOf(invalid matcher) = %v, want nil", got)
	}
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("SupportedLocalesOf(invalid matcher) error = %v, want ErrInvalidOption", err)
	}
	optErr, ok := errors.AsType[*intl.Error](err)
	if !ok {
		t.Fatalf("SupportedLocalesOf(invalid matcher) error = %T, want *intl.Error", err)
	}
	if optErr.Owner != "testformat" || optErr.Name != "localeMatcher" || optErr.Value != "fast" || optErr.Locale != "en-US" || optErr.Expected != `one of "lookup", "best fit"` {
		t.Fatalf(`intl.Error = %+v, want testformat localeMatcher fast en-US expected one of "lookup", "best fit"`, optErr)
	}
}

func TestUndeterminedLocalePreferences(t *testing.T) {
	t.Parallel()
	matcher := localematcher.NewMatcher([]string{"en", "fr"}, cldrlocale.Maximize)
	requested := locale.List{{}, locale.MustParse("und-u-nu-thai"), locale.MustParse("und-x-app"), locale.MustParse("fr"), locale.MustParse("en")}
	got, err := SupportedLocalesOf(SupportedLocalesOptions{Matcher: matcher, Requested: requested})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.Strings(), []string{"fr", "en"}) {
		t.Errorf("SupportedLocalesOf(%v) = %v, want [fr en]", requested, got)
	}
	resolved := ResolveConstructorLocale(ConstructorLocaleOptions{Matcher: matcher, Locales: requested})
	if resolved.Locale.String() != "fr" || resolved.DataLocale != "fr" {
		t.Errorf("ResolveConstructorLocale(%v) = %s, data %s, want fr", requested, resolved.Locale, resolved.DataLocale)
	}
}

func TestExactFirstPreferenceKeepsDataAndExtension(t *testing.T) {
	t.Parallel()
	matcher := localematcher.NewMatcher([]string{"en", "fr"}, cldrlocale.Maximize)
	requested := locale.MustParseList("fr-FR-u-nu-thai", "en", "fr-FR-u-nu-thai")
	for _, algorithm := range []intl.LocaleMatcher{intl.BestFit, intl.Lookup} {
		resolved := ResolveConstructorLocale(ConstructorLocaleOptions{
			Matcher:               matcher,
			Locales:               requested,
			LocaleMatcher:         algorithm,
			RelevantExtensionKeys: NumberingSystemExtensionKeys(),
			LocaleData:            cldrnumber.NumberLocaleData{},
		})
		if resolved.Locale.String() != "fr-FR-u-nu-thai" || resolved.DataLocale != "fr" || resolved.Extension(UnicodeExtensionKeyNumberingSystem) != "thai" {
			t.Errorf("%s: ResolveConstructorLocale = %#v, want fr-FR-u-nu-thai with fr data", algorithm, resolved)
		}
		got, err := SupportedLocalesOf(SupportedLocalesOptions{Matcher: matcher, Requested: requested, LocaleMatcher: algorithm})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got.Strings(), []string{"fr-FR-u-nu-thai", "en"}) {
			t.Errorf("%s: SupportedLocalesOf = %v, want [fr-FR-u-nu-thai en]", algorithm, got)
		}
	}
}

func TestConstructorNumberingSystemPreferences(t *testing.T) {
	t.Parallel()
	matcher := localematcher.NewMatcher([]string{"en", "fr"}, cldrlocale.Maximize)
	for _, tc := range []struct {
		tags                           []string
		option, wantLocale, wantSystem string
	}{
		{[]string{"fr-u-ca-gregory-nu-thai", "en"}, "", "fr-u-nu-thai", "thai"},
		{[]string{"fr-u-ca-gregory-nu-thai", "en"}, "latn", "fr", "latn"},
		{[]string{"und", "fr-u-nu-thai"}, "", "fr-u-nu-thai", "thai"},
		{[]string{"und", "und-x-shop", "fr-u-nu-thai"}, "", "fr-u-nu-thai", "thai"},
	} {
		var buf [1]UnicodeExtensionOption
		got := ResolveConstructorLocale(ConstructorLocaleOptions{
			Matcher:               matcher,
			Locales:               locale.MustParseList(tc.tags...),
			RelevantExtensionKeys: NumberingSystemExtensionKeys(),
			OptionValues:          NumberingSystemExtensionOptions(&buf, tc.option),
			LocaleData:            cldrnumber.NumberLocaleData{},
		})
		if system := got.Extension(UnicodeExtensionKeyNumberingSystem); got.Locale.String() != tc.wantLocale || system != tc.wantSystem {
			t.Errorf("ResolveConstructorLocale(%v, %q) = (%s, %s), want (%s, %s)", tc.tags, tc.option, got.Locale, system, tc.wantLocale, tc.wantSystem)
		}
	}
}
