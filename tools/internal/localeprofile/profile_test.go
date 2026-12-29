package localeprofile

import (
	"crypto/sha256"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
)

func TestManifestMatchesLocaleProfile(t *testing.T) {
	t.Parallel()

	path := filepath.Join("..", "..", "locale-profile.json")
	profile, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	manifest := cldrlocale.Manifest()
	if !slices.Equal(manifest.LocaleProfile, profile.Locales) {
		t.Fatalf("manifest locales = %v, want %v", manifest.LocaleProfile, profile.Locales)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := cldrlocale.InputHash{Name: "tools/locale-profile.json", SHA256: fmt.Sprintf("%x", sha256.Sum256(raw))}
	if !slices.Contains(manifest.InputHashes, want) {
		t.Errorf("manifest missing profile digest %s", want.SHA256)
	}
}

func TestProfileNormalize(t *testing.T) {
	t.Parallel()

	profile := Profile{
		Locales: []string{"zh-hans-cn", "en", "und", "en", "", "iw", "hy-SU", "hy-RU"},
	}
	if err := profile.Normalize(); err != nil {
		t.Fatalf("Normalize() error = %v", err)
	}
	if got, want := strings.Join(profile.Locales, ","), "en,he,hy-AM,hy-RU,zh-Hans-CN"; got != want {
		t.Fatalf("Locales = %q, want %q", got, want)
	}
}

func TestProfileRejectsInvalidLocaleIdentities(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, locales, invalid string }{
		{"empty subtag", `["en","en--US"]`, "en--US"},
		{"extension", `["en-u-nu-latn"]`, "en-u-nu-latn"},
		{"duplicate casing", `["en-US","en-us"]`, "en-us"},
		{"duplicate alias", `["he","iw"]`, "iw"},
		{"duplicate regional alias", `["hy-AM","hy-SU"]`, "hy-SU"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			path := writeProfileTestFile(t, `{"locales":`+tc.locales+`}`)
			if _, err := Read(path); err == nil || !strings.Contains(err.Error(), tc.invalid) {
				t.Fatalf("Read() error = %v, want invalid locale %q", err, tc.invalid)
			}
		})
	}
}

func TestProfileRejectsEmpty(t *testing.T) {
	t.Parallel()

	profile := Profile{Locales: []string{"und", ""}}
	err := profile.Normalize()
	if err == nil || !strings.Contains(err.Error(), "locales is empty") {
		t.Fatalf("Normalize() error = %v, want containing %q", err, "locales is empty")
	}
}

func TestReadRejectsUnknownKeys(t *testing.T) {
	t.Parallel()

	path := writeProfileTestFile(t, `{"locales":["en"],"pluralLocales":["fr"]}`)
	_, err := Read(path)
	if err == nil || !strings.Contains(err.Error(), `unknown field "pluralLocales"`) {
		t.Fatalf("Read() error = %v, want unknown pluralLocales field", err)
	}
	if !errors.Is(err, json.ErrUnknownName) {
		t.Fatalf("Read() error = %v, want a wrapped json.ErrUnknownName", err)
	}
	semantic, ok := errors.AsType[*json.SemanticError](err)
	if !ok {
		t.Fatalf("Read() error = %v, want a wrapped *json.SemanticError", err)
	}
	if semantic.JSONPointer != "/pluralLocales" {
		t.Errorf("Read() error JSON pointer = %q, want /pluralLocales", semantic.JSONPointer)
	}
}

func TestReadRejectsTrailingValues(t *testing.T) {
	t.Parallel()

	path := writeProfileTestFile(t, `{"locales":["en"]} {"locales":["fr"]}`)
	_, err := Read(path)
	if err == nil || !strings.Contains(err.Error(), "multiple JSON values") {
		t.Fatalf("Read() error = %v, want multiple JSON values", err)
	}
	if _, ok := errors.AsType[*jsontext.SyntacticError](err); !ok {
		t.Fatalf("Read() error = %v, want a wrapped *jsontext.SyntacticError", err)
	}
}

func writeProfileTestFile(t *testing.T, data string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "locale-profile.json")
	if err := os.WriteFile(path, []byte(data), 0o666); err != nil {
		t.Fatalf("write profile: %v", err)
	}
	return path
}
