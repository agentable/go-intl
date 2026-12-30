package main

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunRequiresDefaultDisplayNames(t *testing.T) {
	t.Parallel()
	const base = "cldr-localenames-full/main/en/"
	for _, tc := range []struct{ kind, problem, file, data string }{
		{"language", "no names", base + "languages.json", `{"main":{"en":{"localeDisplayNames":{"languages":{"fr":null,"ku-menu-core":"Kurdish"}}}}}`},
		{"language", "alias only", base + "languages.json", `{"main":{"en":{"localeDisplayNames":{"languages":{"iw":"Hebrew"}}}}}`},
		{"region", "missing file", base + "territories.json", ""},
		{"region", "lowercase", base + "territories.json", `{"main":{"en":{"localeDisplayNames":{"territories":{"us":"United States"}}}}}`},
		{"script", "missing file", base + "scripts.json", ""},
		{"script", "lowercase", base + "scripts.json", `{"main":{"en":{"localeDisplayNames":{"scripts":{"latn":"Latin"}}}}}`},
		{"calendar", "missing file", base + "localeDisplayNames.json", ""},
		{"calendar", "shadowed key", base + "localeDisplayNames.json", `{"main":{"en":{"localeDisplayNames":{"localeDisplayPattern":{"localePattern":"{0} ({1})"},"types":{"calendar":{"gregory":"Gregorian Calendar"}}}}}}`},
		{"currency", "quantity only", "cldr-numbers-full/main/en/currencies.json", `{"main":{"en":{"numbers":{"currencies":{"USD":{"displayName-count-other":"US dollars","symbol":"$"}}}}}}`},
		{"dateTimeField", "null name", "cldr-dates-full/main/en/dateFields.json", strings.Replace(relativeTimeJSON("en"), `"displayName":"year"`, `"displayName":null`, 1)},
	} {
		t.Run(tc.kind+"/"+tc.problem, func(t *testing.T) {
			t.Parallel()
			cfg := fullProfileRunFixture(t, `{"locales":["en-US"]}`, "en")
			path := filepath.Join(cfg.CLDRDir, tc.file)
			if tc.data == "" {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			} else {
				mustWriteGenCLDRFile(t, path, tc.data)
			}
			err := Run(t.Context(), cfg, slog.New(slog.DiscardHandler))
			if err == nil || !containsAll(err.Error(), "default locale", `"en"`, "display", tc.kind) {
				t.Fatalf("Run() = %v, want missing en display names for %s", err, tc.kind)
			}
			if _, err := os.Stat(cfg.OutDir); !os.IsNotExist(err) {
				t.Fatalf("unexpected output directory, stat error = %v", err)
			}
		})
	}
}

func TestRunRequiresReachableCalendarName(t *testing.T) {
	t.Parallel()
	for _, key := range []string{"unmappedlong", "old_code", "gregorian", "foo"} {
		t.Run(key, func(t *testing.T) {
			cfg := fullProfileRunFixture(t, `{"locales":["en-US"]}`, "en")
			mustWriteGenCLDRFile(t, filepath.Join(cfg.CLDRDir, "cldr-bcp47", "bcp47", "calendar.json"), `{"keyword":{"u":{"ca":{"gregory":{"_alias":"gregorian"},"foo":{"_alias":"unmappedlong old_code"}}}}}`)
			mustWriteGenCLDRFile(t, filepath.Join(cfg.CLDRDir, "cldr-localenames-full", "main", "en", "localeDisplayNames.json"), `{"main":{"en":{"localeDisplayNames":{"localeDisplayPattern":{"localePattern":"{0} ({1})"},"types":{"calendar":{"`+key+`":"name"}}}}}}`)
			err := Run(t.Context(), cfg, slog.New(slog.DiscardHandler))
			if key == "gregorian" || key == "foo" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !containsAll(err.Error(), "default locale", "calendar") {
				t.Fatalf("Run() = %v, want inaccessible calendar", err)
			}
			if _, err := os.Stat(cfg.OutDir); !os.IsNotExist(err) {
				t.Fatalf("unexpected output, stat error = %v", err)
			}
		})
	}
}
