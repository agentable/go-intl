package main

import (
	"bytes"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agentable/go-intl/tools/internal/generateddata"
)

func generationInputs(t *testing.T) (repo, core string) {
	t.Helper()
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	core = filepath.Join(repo, "tools", "gen-cldr", ".cldr-json", "node_modules", "cldr-core")
	if _, err := os.Stat(filepath.Join(core, "supplemental", "plurals.json")); err != nil {
		if os.IsNotExist(err) && os.Getenv("GO_INTL_REQUIRE_CLDR_SOURCE") != "1" {
			t.Skip("pinned CLDR inputs missing, run task data:verify")
		}
		t.Fatal(err)
	}
	return repo, core
}

func TestGenerationFailurePreservesTargets(t *testing.T) {
	repo, core := generationInputs(t)
	for _, mode := range []string{"auxiliary", "missing plural", "malformed plural"} {
		t.Run(mode, func(t *testing.T) {
			root := generationRoot(t, repo)
			before, err := generateddata.Read(filepath.Join(root, "internal"))
			if err != nil {
				t.Fatal(err)
			}
			stage := t.TempDir()
			plurals := filepath.Join(core, "supplemental", "plurals.json")
			if mode == "auxiliary" {
				writeTestFile(t, filepath.Join(stage, "internal", "localeid"), "blocked")
			} else {
				// Keep version checks valid so the generator reaches the bad input.
				dir := t.TempDir()
				if err := os.Symlink(filepath.Join(core, "package.json"), filepath.Join(dir, "package.json")); err != nil {
					t.Fatal(err)
				}
				plurals = filepath.Join(dir, "plurals.json")
				if mode == "malformed plural" {
					writeTestFile(t, plurals, "{")
				}
			}
			if err := generate(t.Context(), root, stage, plurals); err == nil {
				t.Fatal("generation unexpectedly succeeded")
			} else if _, ok := errors.AsType[*exec.ExitError](err); !ok {
				t.Fatalf("generator did not run: %v", err)
			}
			after, err := generateddata.Read(filepath.Join(root, "internal"))
			if err != nil {
				t.Fatal(err)
			}
			if !maps.EqualFunc(before, after, bytes.Equal) {
				t.Fatal("failed generation changed target paths or bytes")
			}
			if mode == "auxiliary" {
				// A late write failure must exercise a partially populated stage.
				if _, err := os.Stat(filepath.Join(stage, "internal", "cldr", "number", "data.go")); err != nil {
					t.Fatal(err)
				}
			} else if entries, err := os.ReadDir(stage); err != nil || len(entries) != 0 {
				t.Fatalf("invalid plural input should leave the stage empty, got %v, %v", entries, err)
			}
		})
	}
}

func TestGenerationUsesCandidateAliasesOnFirstInstall(t *testing.T) {
	repo, _ := generationInputs(t)
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "tools", "locale-profile.json"), `{"locales":["en","iw"]}`)
	for _, path := range []string{"go.mod", "errors.go", "types.go", "locale", "tools/go.mod", "tools/gen-cldr", "tools/internal"} {
		if err := os.Symlink(filepath.Join(repo, path), filepath.Join(root, path)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.CopyFS(filepath.Join(root, "internal"), os.DirFS(filepath.Join(repo, "internal"))); err != nil {
		t.Fatal(err)
	}
	// Simulate a prior release that mapped iw to a different supported locale.
	aliases := filepath.Join(root, "internal", "localeid", "unicode_alias_data.go")
	data, err := os.ReadFile(aliases)
	if err != nil {
		t.Fatal(err)
	}
	stale := strings.Replace(string(data), `from: "iw", to: "he"`, `from: "iw", to: "is"`, 1)
	if stale == string(data) {
		t.Fatal("missing iw alias in fixture")
	}
	writeTestFile(t, aliases, stale)
	if err := run(t.Context(), root); err != nil {
		t.Fatal(err)
	}
	rules, err := os.ReadFile(filepath.Join(root, "internal", "cldr", "plural", "supported.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(rules, []byte(`"he"`)) || bytes.Contains(rules, []byte(`"is"`)) {
		t.Fatalf("installed plural rules use stale aliases:\n%s", rules)
	}
	// Check the installed manifest against the compiled locale indexes.
	cmd := exec.CommandContext(t.Context(), "go", "-C", root, "test", "./internal/cldr/locale", "-run", "^TestCLDRBackedSupportedLocalesReflectProfile$")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("installed locale coverage: %v\n%s", err, out)
	}
}

func TestInstallPreservesHardLink(t *testing.T) {
	target, candidate := t.TempDir(), t.TempDir()
	path := filepath.Join("cldr", "number", "data.bin")
	backup := filepath.Join(target, "testdata", "backup.bin")
	writeTestFile(t, backup, "GICL old")
	current := filepath.Join(target, path)
	if err := os.MkdirAll(filepath.Dir(current), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(backup, current); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(candidate, path), "GICL fresh")
	if err := install(target, candidate); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{backup: "GICL old", current: "GICL fresh"} {
		if got, err := os.ReadFile(file); err != nil || string(got) != want {
			t.Errorf("%s = %q, %v, want %q", file, got, err, want)
		}
	}
}

func TestInstallPreservesHandwrittenFiles(t *testing.T) {
	target, candidate := t.TempDir(), t.TempDir()
	sample := filepath.Join(target, "cldr", "codec", "testdata", "truncated.bin")
	obsolete := filepath.Join(target, "cldr", "retired", "data.bin")
	writeTestFile(t, sample, "GICL truncated")
	writeTestFile(t, obsolete, "GICL old")
	writeTestFile(t, filepath.Join(candidate, "cldr", "number", "data.bin"), "GICL fresh")
	writeTestFile(t, filepath.Join(target, "number", "obsolete.go"), "// Code generated by tools/gen-cldr; DO NOT EDIT.\nold")
	writeTestFile(t, filepath.Join(target, "number", "decode.go"), "handwritten")
	writeTestFile(t, filepath.Join(candidate, "number", "data.go"), "// Code generated by tools/gen-cldr; DO NOT EDIT.\nfresh")
	if err := install(target, candidate); err != nil {
		t.Fatal(err)
	}
	actual, err := generateddata.Read(target)
	if err != nil {
		t.Fatal(err)
	}
	expected, err := generateddata.Read(candidate)
	if err != nil {
		t.Fatal(err)
	}
	if !maps.EqualFunc(actual, expected, bytes.Equal) {
		t.Fatal("installed set differs from candidate")
	}
	if data, err := os.ReadFile(filepath.Join(target, "number", "decode.go")); err != nil || string(data) != "handwritten" {
		t.Fatal("handwritten file changed")
	}
	if data, err := os.ReadFile(sample); err != nil || string(data) != "GICL truncated" {
		t.Errorf("sample = %q, %v, want original bytes", data, err)
	}
	if _, err := os.Stat(obsolete); !os.IsNotExist(err) {
		t.Errorf("stat retired payload = %v, want missing file", err)
	}
	if data, err := os.ReadFile(filepath.Join(target, "cldr", "number", "data.bin")); err != nil || string(data) != "GICL fresh" {
		t.Errorf("installed payload = %q, %v, want candidate bytes", data, err)
	}
	writeTestFile(t, filepath.Join(candidate, "number", "decode.go"), "// Code generated by tools/gen-cldr; DO NOT EDIT.\ncollision")
	if err := install(target, candidate); err == nil || !strings.Contains(err.Error(), "handwritten") {
		t.Fatalf("collision not rejected: %v", err)
	}
}

func generationRoot(t *testing.T, repo string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.Symlink(filepath.Join(repo, "tools"), filepath.Join(root, "tools")); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(repo, "internal", "cldr", "VERSION"))
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, "internal", "cldr", "VERSION"), string(data))
	writeTestFile(t, filepath.Join(root, "internal", "cldr", "number", "data.go"), "// Code generated by tools/gen-cldr; DO NOT EDIT.\nold")
	writeTestFile(t, filepath.Join(root, "internal", "cldr", "number", "decode.go"), "handwritten")
	return root
}
func writeTestFile(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}
