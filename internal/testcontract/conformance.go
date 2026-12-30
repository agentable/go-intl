package testcontract

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"slices"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/conformance"
)

// AssertFormatFeature rejects unknown operations before inspecting constructor errors.
func AssertFormatFeature(t testing.TB, owner string, fixture conformance.Fixture) {
	t.Helper()

	if fixture.Feature != "" && fixture.Feature != "format" && fixture.Feature != "formatToParts" {
		t.Fatalf("fixture %s: unsupported %s feature %q", fixture.ID, owner, fixture.Feature)
	}
}

// StringOptions reads only requested keys. An omitted option uses the Go default.
func StringOptions(t testing.TB, id string, fields map[string]jsontext.Value) func(string) string {
	return func(key string) string {
		t.Helper()
		if raw, ok := fields[key]; ok {
			return StringOption(t, id, key, raw)
		}
		return ""
	}
}

// BoolOption preserves absence and converts an explicit JSON null to false.
func BoolOption(t testing.TB, id, key string, raw jsontext.Value) *bool {
	t.Helper()
	if raw == nil {
		return nil
	}
	var value bool
	if json.Unmarshal(raw, &value) != nil {
		t.Fatalf("fixture %s: options.%s must be a boolean or null, got %s", id, key, raw)
	}
	return &value
}

// StringOption decodes a present option without treating an empty value as omission.
func StringOption(t testing.TB, fixtureID, name string, raw jsontext.Value) string {
	t.Helper()

	// ToString(null) is a valid, unsupported numbering-system identifier.
	if name == "numberingSystem" && raw.Kind() == 'n' {
		return "null"
	}
	var value string
	if json.Unmarshal(raw, &value) != nil || value == "" {
		t.Fatalf("fixture %s: options.%s must be a nonempty string, got %s", fixtureID, name, raw)
	}
	return value
}

// AssertSupportedLocalesOfFixture verifies the shared supportedLocalesOf
// conformance fixture contract while keeping formatter-owned option parsing at
// the call site.
func AssertSupportedLocalesOfFixture[L any, S ~[]E, E interface{ String() string }](
	t testing.TB,
	fixture conformance.Fixture,
	requested func(testing.TB, []byte) L,
	run func(L) (S, error),
	wantError func(string) error,
) {
	t.Helper()

	if fixture.Expected != nil || fixture.ExpectedParts != nil || fixture.ExpectedRange != nil ||
		fixture.ExpectedRangeParts != nil || fixture.ExpectedOK != nil || fixture.ExpectedResolved != nil ||
		fixture.ErrorCode != "" && fixture.ExpectedLocales != nil {
		t.Fatalf("fixture %s: unsupported supportedLocalesOf observation", fixture.ID)
	}
	got, err := run(requested(t, fixture.Input))
	if AssertErrorCode(t, "SupportedLocalesOf()", err, fixture.ErrorCode, wantError) {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	AssertLocaleListStrings(t, "SupportedLocalesOf", got, fixture.ExpectedLocales)
}

// AssertErrorCode verifies a fixture errorCode against a package-owned error
// mapping. It reports whether the fixture expected an error and was handled.
func AssertErrorCode(t testing.TB, operation string, err error, code string, wantError func(string) error) bool {
	t.Helper()

	if code == "" {
		return false
	}
	want := wantError(code)
	if !errors.Is(err, want) {
		t.Fatalf("%s error = %v, want %v", operation, err, want)
	}
	return true
}

// IntlErrorCode maps supported conformance fixture errorCode spellings to the
// root sentinel they expect while call sites keep their allowed-code boundary.
func IntlErrorCode(t testing.TB, owner, code string, allowed ...string) error {
	t.Helper()

	if len(allowed) > 0 && !slices.Contains(allowed, code) {
		t.Fatalf("unsupported %s errorCode %q", owner, code)
		return nil
	}
	switch code {
	case "invalid_option":
		return intl.ErrInvalidOption
	case "unsupported_option":
		return intl.ErrUnsupportedOption
	case "invalid_value":
		return intl.ErrInvalidValue
	default:
		t.Fatalf("unsupported %s errorCode %q", owner, code)
		return nil
	}
}
