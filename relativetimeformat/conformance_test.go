package relativetimeformat

import (
	"encoding/json/jsontext"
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

	conformance.RunFixtures(t, ".", runRelativeConformanceFixture)
}

func runRelativeConformanceFixture(t testing.TB, fixture conformance.Fixture) {
	t.Helper()

	if fixture.IsSupportedLocalesOf() {
		runSupportedLocalesFixture(t, fixture)
		return
	}

	testcontract.AssertFormatFeature(t, "relativetimeformat", fixture)
	constructorError := fixture.ErrorCode == "invalid_option"
	if fixture.ExpectedRange != nil || fixture.ExpectedRangeParts != nil || fixture.ExpectedOK != nil || fixture.ExpectedLocales != nil ||
		fixture.ErrorCode != "" && (fixture.Expected != nil || fixture.ExpectedParts != nil) ||
		constructorError && fixture.ExpectedResolved != nil {
		t.Fatalf("fixture %s: unsupported relativetimeformat observation", fixture.ID)
	}
	format, err := NewForLocales(locale.List{intltest.Locale(t, fixture.Locale)}, conformanceRelativeOptions(t, fixture))
	if constructorError {
		testcontract.AssertErrorCode(t, "NewForLocales()", err, fixture.ErrorCode, func(code string) error {
			return conformanceRelativeOptionError(t, code)
		})
		return
	}
	if err != nil {
		t.Fatal(err)
	}

	if fixture.ExpectedResolved != nil {
		testcontract.AssertResolvedOptionsJSON(t, format.ResolvedOptions(), fixture.ExpectedResolved)
	}
	if fixture.ErrorCode == "" && fixture.Expected == nil && fixture.ExpectedParts == nil {
		return
	}
	input := conformanceRelativeInput(t, fixture)
	var value float64
	if err := json.Unmarshal(input.Value, &value); err != nil {
		t.Fatal(err)
	}
	if fixture.ErrorCode != "" {
		operation := "Format()"
		if fixture.Feature == "formatToParts" {
			operation = "FormatToParts()"
			_, err = format.FormatToParts(value, input.Unit)
		} else {
			_, err = format.Format(value, input.Unit)
		}
		testcontract.AssertErrorCode(t, operation, err, fixture.ErrorCode, func(code string) error {
			return conformanceRelativeFormatError(t, code)
		})
		return
	}
	if fixture.Expected != nil {
		got, err := format.Format(value, input.Unit)
		if err != nil {
			t.Fatal(err)
		}
		if got != *fixture.Expected {
			t.Fatalf("Format(%v, %q) = %q, want %q", input.Value, input.Unit, got, *fixture.Expected)
		}
	}
	if fixture.ExpectedParts != nil {
		parts, err := format.FormatToParts(value, input.Unit)
		if err != nil {
			t.Fatal(err)
		}
		testcontract.AssertParts(t, "FormatToParts", parts, fixture.ExpectedParts, conformanceRelativePart)
	}
}

func runSupportedLocalesFixture(t testing.TB, fixture conformance.Fixture) {
	t.Helper()

	opts := conformanceRelativeOptions(t, fixture)
	testcontract.AssertSupportedLocalesOfFixture(t, fixture, intltest.LocaleListJSON, func(locales locale.List) (locale.List, error) {
		return SupportedLocalesOf(locales, opts.LocaleMatcher)
	}, func(code string) error {
		return conformanceRelativeOptionError(t, code)
	})
}

type relativeFixtureInput struct {
	Value jsontext.Value `json:"value"`
	Unit  Unit           `json:"unit"`
}

func conformanceRelativeInput(t testing.TB, fixture conformance.Fixture) relativeFixtureInput {
	t.Helper()

	var input relativeFixtureInput
	if err := json.Unmarshal(fixture.Input, &input); err != nil {
		t.Fatal(err)
	}
	if input.Value == nil {
		t.Fatal("relative time fixture input value is required")
	}
	return input
}

func conformanceRelativeOptions(t testing.TB, fixture conformance.Fixture) Options {
	t.Helper()

	var opts Options
	for key, raw := range fixture.OptionFields(t) {
		value := testcontract.StringOption(t, fixture.ID, key, raw)
		switch key {
		case "localeMatcher":
			opts.LocaleMatcher = intl.LocaleMatcher(value)
		case "numberingSystem":
			opts.NumberingSystem = value
		case "style":
			opts.Style = Style(value)
		case "numeric":
			opts.Numeric = Numeric(value)
		default:
			t.Fatalf("fixture %s: unknown option %q", fixture.ID, key)
		}
	}
	return opts
}

func conformanceRelativeOptionError(t testing.TB, code string) error {
	t.Helper()

	return testcontract.IntlErrorCode(t, "relativetimeformat option", code, "invalid_option")
}

func conformanceRelativeFormatError(t testing.TB, code string) error {
	t.Helper()

	return testcontract.IntlErrorCode(t, "relativetimeformat format", code, "invalid_value")
}

func conformanceRelativePart(part Part) conformance.Part {
	return conformance.Part{Type: string(part.Type), Value: part.Value, Unit: string(part.Unit)}
}
