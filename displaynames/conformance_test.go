package displaynames

import (
	"encoding/json/v2"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/conformance"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/internal/testcontract"
	"github.com/agentable/go-intl/locale"
)

func TestUnifiedConformanceFixtures(t *testing.T) {
	t.Parallel()

	conformance.RunFixtures(t, ".", runDisplayNamesConformanceFixture)
}

func runDisplayNamesConformanceFixture(t testing.TB, fixture conformance.Fixture) {
	t.Helper()

	if fixture.ExpectedParts != nil || fixture.ExpectedRange != nil || fixture.ExpectedRangeParts != nil {
		t.Fatal("unsupported displaynames observation")
	}
	if fixture.ErrorCode != "" {
		if fixture.Expected != nil || fixture.ExpectedOK != nil || fixture.ExpectedLocales != nil || fixture.ErrorCode == "invalid_option" && fixture.ExpectedResolved != nil {
			t.Fatal("unsupported displaynames observation")
		}
	}
	if fixture.IsSupportedLocalesOf() {
		if fixture.Expected != nil || fixture.ExpectedOK != nil || fixture.ExpectedResolved != nil {
			t.Fatal("unsupported displaynames observation")
		}
		_, opts := conformanceDisplayNamesOptions(t, fixture)
		testcontract.AssertSupportedLocalesOfFixture(t, fixture, intltest.LocaleListJSON, func(locales locale.List) (locale.List, error) {
			return SupportedLocalesOf(locales, opts.LocaleMatcher)
		}, func(code string) error { return conformanceDisplayNamesConstructorError(t, code) })
		return
	}
	if fixture.Feature != "" && fixture.Feature != "of" && fixture.Feature != "resolvedOptions" {
		t.Fatal("unsupported displaynames feature")
	}
	if fixture.ExpectedLocales != nil {
		t.Fatal("unsupported displaynames observation")
	}

	typ, opts := conformanceDisplayNamesOptions(t, fixture)
	format, err := NewForLocales(locale.List{intltest.Locale(t, fixture.Locale)}, typ, opts)
	if fixture.ErrorCode == "invalid_option" {
		testcontract.AssertErrorCode(t, "NewForLocales()", err, fixture.ErrorCode, func(code string) error {
			return conformanceDisplayNamesConstructorError(t, code)
		})
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if fixture.ExpectedResolved != nil {
		testcontract.AssertResolvedOptionsJSON(t, format.ResolvedOptions(), fixture.ExpectedResolved)
	}
	if fixture.Expected == nil && fixture.ExpectedOK == nil && fixture.ErrorCode == "" {
		return
	}
	var input string
	if err := json.Unmarshal(fixture.Input, &input); err != nil {
		t.Fatal(err)
	}
	got, ok, err := format.Of(input)
	if testcontract.AssertErrorCode(t, "Of()", err, fixture.ErrorCode, func(code string) error {
		return conformanceDisplayNamesOfError(t, code)
	}) {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if fixture.ExpectedOK != nil && ok != *fixture.ExpectedOK {
		t.Fatalf("Of(%q) ok = %v, want %v", input, ok, *fixture.ExpectedOK)
	}
	if fixture.Expected != nil && got != *fixture.Expected {
		t.Fatalf("Of(%q) = %q, want %q", input, got, *fixture.Expected)
	}
}

func conformanceDisplayNamesOptions(t testing.TB, fixture conformance.Fixture) (Type, Options) {
	t.Helper()

	var options struct {
		LocaleMatcher   intl.LocaleMatcher `json:"localeMatcher"`
		Type            Type               `json:"type"`
		Style           Style              `json:"style"`
		Fallback        Fallback           `json:"fallback"`
		LanguageDisplay LanguageDisplay    `json:"languageDisplay"`
	}
	if err := json.Unmarshal(fixture.Options, &options); err != nil {
		t.Fatal(err)
	}
	return options.Type, Options{
		LocaleMatcher:   options.LocaleMatcher,
		Style:           options.Style,
		Fallback:        options.Fallback,
		LanguageDisplay: options.LanguageDisplay,
	}
}

func conformanceDisplayNamesConstructorError(t testing.TB, code string) error {
	t.Helper()

	return testcontract.IntlErrorCode(t, "displaynames constructor", code, "invalid_option")
}

func conformanceDisplayNamesOfError(t testing.TB, code string) error {
	t.Helper()

	return testcontract.IntlErrorCode(t, "displaynames Of", code, "invalid_value")
}
