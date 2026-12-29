package conformance

import "testing"

func TestFixtureSupportedLocalesOfFeature(t *testing.T) {
	t.Parallel()

	if fixture := (Fixture{Feature: FeatureSupportedLocalesOf}); !fixture.IsSupportedLocalesOf() {
		t.Fatalf("Fixture{%s}.IsSupportedLocalesOf() = false, want true", FeatureSupportedLocalesOf)
	}
	if fixture := (Fixture{Feature: "format"}); fixture.IsSupportedLocalesOf() {
		t.Fatal(`Fixture{Feature: "format"}.IsSupportedLocalesOf() = true, want false`)
	}
}

func TestNodeFixtureRequiresVersionDirectory(t *testing.T) {
	t.Parallel()
	f := Fixture{ID: "numberformat-node-v26-case", Source: "node:v26.15.0:numberformat"}
	for _, path := range []string{"node/case.json", "archive/case.json", "node-v25/case.json"} {
		if err := validateFixtureSourceDirectory(path, path, f); err == nil {
			t.Errorf("accepted %s", path)
		}
	}
	if fixtureSourceMatchesDirectory("node-v26.15", Fixture{ID: "test-node-v26.15-case", Source: f.Source}) {
		t.Error("accepted minor version directory")
	}
	const nested = "node-v26/archive/case.json"
	if err := validateFixtureSourceDirectory(nested, nested, f); err != nil {
		t.Fatal(err)
	}
}

func TestFixtureRequiredExpected(t *testing.T) {
	t.Parallel()

	expected := "hello"
	if got := (Fixture{Expected: &expected}).RequiredExpected(t); got != expected {
		t.Fatalf("RequiredExpected() = %q, want %q", got, expected)
	}
}
