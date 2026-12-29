package cldrlocale_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	cldrdisplaynames "github.com/agentable/go-intl/internal/cldr/displaynames"
	cldrlist "github.com/agentable/go-intl/internal/cldr/list"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
	cldrplural "github.com/agentable/go-intl/internal/cldr/plural"
	"github.com/agentable/go-intl/internal/localematcher"
	"github.com/agentable/go-intl/internal/testcontract"
)

func TestCLDRGeneratedDataContract(t *testing.T) {
	t.Parallel()

	version := cldrlocale.Version()
	if version.CLDR == "" || version.ICU == "" || version.TZData == "" {
		t.Fatalf("Version() = %#v, want all version fields populated", version)
	}
	manifest := cldrlocale.Manifest()
	if manifest.CLDR != version.CLDR || manifest.ICU != version.ICU || manifest.TZData != version.TZData {
		t.Fatalf("Manifest versions = %#v, Version = %#v", manifest, version)
	}
	if manifest.Generator != "tools/gen-cldr" {
		t.Fatalf("Manifest().Generator = %q, want tools/gen-cldr", manifest.Generator)
	}
	if len(manifest.LocaleProfile) == 0 {
		t.Fatal("Manifest().LocaleProfile is empty")
	}
	if len(manifest.InputHashes) == 0 {
		t.Fatal("Manifest().InputHashes is empty")
	}

	loc, ok := cldrnumber.ResolveLocale("en")
	if !ok {
		t.Fatal("ResolveLocale(en) failed")
	}
	if got := loc.CompactPattern("latn", "short", 3, "other"); got == "" {
		t.Fatal("CompactPattern(latn, 3, other) returned placeholder data")
	}
}

func TestManifestReturnsClonedSlices(t *testing.T) {
	t.Parallel()

	manifest := cldrlocale.Manifest()
	if len(manifest.LocaleProfile) == 0 || len(manifest.InputHashes) == 0 {
		t.Fatal("Manifest() returned empty slices")
	}
	manifest.LocaleProfile[0] = "mutated"
	manifest.InputHashes[0].SHA256 = "mutated"

	next := cldrlocale.Manifest()
	if next.LocaleProfile[0] == "mutated" {
		t.Fatal("Manifest().LocaleProfile shares mutable backing storage")
	}
	if next.InputHashes[0].SHA256 == "mutated" {
		t.Fatal("Manifest().InputHashes shares mutable backing storage")
	}
}

func TestCLDRBackedSupportedLocalesReflectProfile(t *testing.T) {
	t.Parallel()

	profile := cldrlocale.Manifest().LocaleProfile
	for _, tc := range []struct {
		name string
		got  []string
	}{
		{name: "number.SupportedLocales", got: cldrnumber.SupportedLocales()},
		{name: "list.SupportedLocales", got: cldrlist.SupportedLocales()},
		{name: "plural.SupportedLocales", got: cldrplural.SupportedLocales()},
		{name: "displaynames.SupportedLocales", got: cldrdisplaynames.SupportedLocales()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			requireSupportedByProfile(t, tc.name, tc.got, profile)
		})
	}
}

func requireSupportedByProfile(t *testing.T, name string, supported, profile []string) {
	t.Helper()

	testcontract.AssertStringSliceSortedUnique(t, name, supported)
	if err := validateProfilePayload(supported, profile); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

func validateProfilePayload(supported, profile []string) error {
	if len(supported) == 0 {
		return fmt.Errorf("supported locales are empty")
	}
	for _, locale := range supported {
		if !slices.ContainsFunc(profile, func(requested string) bool {
			return requested == locale || strings.HasPrefix(requested, locale+"-")
		}) {
			return fmt.Errorf("payload %q is outside the profile lookup chains", locale)
		}
		if _, ok := cldrlocale.ResolveLocale(locale); !ok {
			return fmt.Errorf("payload %q has no generated kernel index", locale)
		}
	}
	matcher := localematcher.NewMatcher(supported, nil)
	for _, locale := range profile {
		if matcher.Match([]string{locale}, "", localematcher.AlgorithmLookup).Locale == "" {
			return fmt.Errorf("cannot support profile locale %q through ECMA-402 lookup", locale)
		}
	}
	return nil
}

func TestProfilePayloadCoverage(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name               string
		supported, profile []string
		wantError          string
	}{
		{"parent", []string{"en"}, []string{"en-US"}, ""},
		{"exact", []string{"en"}, []string{"en"}, ""},
		{"unrelated payload", []string{"en", "fr"}, []string{"en-US"}, "outside"},
		{"child is not parent", []string{"en-US"}, []string{"en"}, "outside"},
		{"missing coverage", []string{"en"}, []string{"en-US", "fr"}, "cannot support"},
		{"missing kernel index", []string{"zz"}, []string{"zz"}, "no generated kernel index"},
		{"empty payload", nil, []string{"en-US"}, "empty"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := validateProfilePayload(tc.supported, tc.profile)
			if tc.wantError == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Errorf("validateProfilePayload() = %v, want %q", err, tc.wantError)
			}
		})
	}
}
