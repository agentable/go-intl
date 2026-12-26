package testcontract

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agentable/go-intl/internal/conformance"
)

// AssertFixture runs fixture in-process through the package's conformance
// runner and verifies that it either succeeds (wantFailure == "") or fails
// with diagnostics containing wantFailure.
func AssertFixture(t *testing.T, packageName string, fixture conformance.Fixture, run func(testing.TB, conformance.Fixture), wantFailure string) {
	t.Helper()

	AssertFixtureSuite(t, packageName, fixture, nil, run, wantFailure)
}

// AssertFixtureSuite checks the conformance runner in-process against a
// temporary suite root with optional ledger files (such as divergences.md).
func AssertFixtureSuite(t *testing.T, packageName string, fixture conformance.Fixture, files map[string]string, run func(testing.TB, conformance.Fixture), wantFailure string) string {
	t.Helper()

	root := filepath.Join(t.TempDir(), packageName)
	dir := filepath.Join(root, "testdata", "conformance", "manual")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal([]conformance.Fixture{fixture})
	if err != nil {
		t.Fatal(err)
	}
	name := "observation.json"
	if fixture.ErrorCode != "" {
		name = "errors.json"
	}
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
		t.Fatal(err)
	}
	for fileName, content := range files {
		if err := os.WriteFile(filepath.Join(root, "testdata", fileName), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	failed, output := conformance.RunSuiteInProcess(t, root, run)
	if wantFailure == "" {
		if failed {
			t.Fatalf("fixture runner rejected declared observations:\n%s", output)
		}
		return output
	}
	if !failed {
		t.Fatalf("fixture runner accepted incorrect observation, want %q\n%s", wantFailure, output)
	}
	if !strings.Contains(output, wantFailure) {
		t.Fatalf("fixture runner failure = %s, want %q", output, wantFailure)
	}
	return output
}
