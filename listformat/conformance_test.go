package listformat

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

	conformance.RunFixtures(t, ".", runListConformanceFixture)
}

func runListConformanceFixture(t testing.TB, fixture conformance.Fixture) {
	t.Helper()

	if fixture.IsSupportedLocalesOf() {
		runSupportedLocalesFixture(t, fixture)
		return
	}
	testcontract.AssertFormatFeature(t, "listformat", fixture)
	if fixture.ExpectedRange != nil || fixture.ExpectedRangeParts != nil || fixture.ExpectedOK != nil || fixture.ExpectedLocales != nil ||
		fixture.ErrorCode != "" && (fixture.Expected != nil || fixture.ExpectedParts != nil || fixture.ExpectedResolved != nil) {
		t.Fatalf("fixture %s: unsupported listformat observation", fixture.ID)
	}

	format, err := NewForLocales(locale.List{intltest.Locale(t, fixture.Locale)}, conformanceListOptions(t, fixture))
	if testcontract.AssertErrorCode(t, "NewForLocales()", err, fixture.ErrorCode, func(code string) error {
		return conformanceListConstructorError(t, code)
	}) {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if fixture.ExpectedResolved != nil {
		testcontract.AssertResolvedOptionsJSON(t, format.ResolvedOptions(), fixture.ExpectedResolved)
	}
	if fixture.Expected == nil && fixture.ExpectedParts == nil {
		return
	}
	input := conformanceStringListInput(t, fixture)
	if fixture.Expected != nil {
		if got := format.Format(input); got != *fixture.Expected {
			t.Fatalf("Format(%v) = %q, want %q", input, got, *fixture.Expected)
		}
	}
	if fixture.ExpectedParts != nil {
		parts := format.FormatToParts(input)
		testcontract.AssertParts(t, "FormatToParts", parts, fixture.ExpectedParts, conformanceListPart)
	}
}

func runSupportedLocalesFixture(t testing.TB, fixture conformance.Fixture) {
	t.Helper()

	opts := conformanceListOptions(t, fixture)
	testcontract.AssertSupportedLocalesOfFixture(t, fixture, intltest.LocaleListJSON, func(locales locale.List) (locale.List, error) {
		return SupportedLocalesOf(locales, opts.LocaleMatcher)
	}, func(code string) error {
		return conformanceListSupportedLocalesError(t, code)
	})
}

func conformanceListConstructorError(t testing.TB, code string) error {
	t.Helper()

	return testcontract.IntlErrorCode(t, "listformat constructor", code, "invalid_option")
}

func conformanceListSupportedLocalesError(t testing.TB, code string) error {
	t.Helper()

	return testcontract.IntlErrorCode(t, "listformat supportedLocalesOf", code, "invalid_option")
}

func conformanceStringListInput(t testing.TB, fixture conformance.Fixture) []string {
	t.Helper()

	if fixture.Input.Kind() != '[' {
		t.Fatalf("fixture %s: input must be an array", fixture.ID)
	}
	var elements []*string
	if err := json.Unmarshal(fixture.Input, &elements); err != nil {
		t.Fatalf("fixture %s: %v", fixture.ID, err)
	}
	input := make([]string, len(elements))
	for i, element := range elements {
		if element == nil {
			t.Fatalf("fixture %s: input[%d] must be a string", fixture.ID, i)
		}
		input[i] = *element
	}
	return input
}

func conformanceListPart(part Part) conformance.Part {
	return conformance.Part{Type: string(part.Type), Value: part.Value}
}

func conformanceListOptions(t testing.TB, fixture conformance.Fixture) Options {
	t.Helper()

	var opts Options
	for key, raw := range fixture.OptionFields(t) {
		value := testcontract.StringOption(t, fixture.ID, key, raw)
		switch key {
		case "localeMatcher":
			opts.LocaleMatcher = intl.LocaleMatcher(value)
		case "type":
			opts.Type = Type(value)
		case "style":
			opts.Style = Style(value)
		default:
			t.Fatalf("fixture %s: unknown option %q", fixture.ID, key)
		}
	}
	return opts
}
