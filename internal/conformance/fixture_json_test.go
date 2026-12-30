package conformance

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"strings"
	"testing"
)

func TestFixtureJSONRequiresPartFields(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ fields, want string }{
		{`"expectedParts":[{"type":"element","value":""}]`, ""},
		{`"expectedParts":[{"type":"element","value":"a"},{"type":"element"}]`, "expectedParts[1].value"},
		{`"expectedParts":[{"type":"element","value":null}]`, "expectedParts[0].value"},
		{`"expectedParts":[{"value":"a"}]`, "expectedParts[0].type"},
		{`"expectedRangeParts":[{"type":"integer","source":"shared"}]`, "expectedRangeParts[0].value"},
		{`"expectedRangeParts":[{"type":"integer","value":"1","source":null}]`, "expectedRangeParts[0].source"},
	} {
		data := []byte(`[{"id":"part-probe",` + tc.fields + `}]`)
		_, err := decodeFixtures("parts.json", data)
		if tc.want == "" {
			if err != nil {
				t.Fatalf("empty element rejected: %v", err)
			}
			continue
		}
		if !errors.Is(err, errInvalidFixtureShape) || !strings.Contains(err.Error(), "part-probe") || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("decodeFixtures(%s) = %v, want fixture ID and %s", data, err, tc.want)
		}
	}
}

func TestExplicitFeatureRequiresObservation(t *testing.T) {
	t.Parallel()
	f := Fixture{ID: "probe", Source: "manual", Locale: "en", Options: jsontext.Value(`{}`), Input: jsontext.Value(`[]`), ExpectedResolved: jsontext.Value(`{}`)}
	for _, tc := range []struct{ feature, field string }{
		{"format", "expected"},
		{"select", "expected"},
		{"selectRange", "expected"},
		{"formatRange", "expectedRange"},
		{"formatToParts", "expectedParts"},
		{"formatRangeToParts", "expectedRangeParts"},
	} {
		probe := f
		probe.Feature = tc.feature
		err := validateFixtureShape("probe.json", probe)
		if !errors.Is(err, errInvalidFixtureShape) || !strings.Contains(err.Error(), tc.field) || !strings.Contains(err.Error(), f.ID) {
			t.Errorf("%s missing %s: %v", tc.feature, tc.field, err)
		}
	}
	f.Feature, f.ErrorCode, f.ExpectedResolved = "selectRange", "invalid_option", nil
	if err := validateFixtureShape("probe.json", f); err != nil {
		t.Fatal(err)
	}
}

func TestFixtureJSONPreservesEmptyExpectations(t *testing.T) {
	t.Parallel()

	f := Fixture{
		ID: "empty", Source: "manual:presence", Locale: "en",
		Options: jsontext.Value(`{}`), Input: jsontext.Value(`1`),
		Expected: new(""), ExpectedOK: new(false), ExpectedLocales: []string{},
		ExpectedParts: []Part{}, ExpectedRange: new(""), ExpectedRangeParts: []RangePart{},
		ExpectedResolved: jsontext.Value(`{}`),
	}
	data, err := json.Marshal([]Fixture{f})
	if err != nil {
		t.Fatal(err)
	}
	var records []map[string]jsontext.Value
	if err := json.Unmarshal(data, &records); err != nil {
		t.Fatal(err)
	}
	for field, want := range map[string]string{
		"expected": `""`, "expectedOk": `false`, "expectedLocales": `[]`,
		"expectedParts": `[]`, "expectedRange": `""`, "expectedRangeParts": `[]`,
		"expectedResolvedOptions": `{}`,
	} {
		if got := string(records[0][field]); got != want {
			t.Errorf("encoded %s = %q, want %q", field, got, want)
		}
	}
	if _, err := decodeFixtures("empty.json", data); err != nil {
		t.Fatalf("decodeFixtures() rejected encoded observations: %v", err)
	}
}

func TestFixtureJSONOmitsAbsentExpectations(t *testing.T) {
	t.Parallel()

	f := Fixture{
		ID: "text", Source: "manual:presence", Locale: "en",
		Options: jsontext.Value(`{}`), Input: jsontext.Value(`1`), Expected: new("1"),
	}
	data, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	var record map[string]jsontext.Value
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"expectedOk", "expectedLocales", "expectedParts", "expectedRange", "expectedRangeParts", "expectedResolvedOptions"} {
		if value, ok := record[field]; ok {
			t.Errorf("absent %s encoded as %s", field, value)
		}
	}
}
