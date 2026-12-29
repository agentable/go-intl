package main

import (
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestRunRejectsUnbackedProfileBeforeWriting(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, profile, remove, domain string }{
		{"no source", `{"locales":["xx-YY"]}`, "", "number"},
		{"missing parent domain", `{"locales":["en-US"]}`, "cldr-misc-full/main/en/listPatterns.json", "list"},
		{"missing domain", `{"locales":["en"]}`, "cldr-misc-full/main/en/listPatterns.json", "list"},
		{"missing number parent rule", `{"locales":["en-US"]}`, "", `cardinal rule for active locale "en"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := profileRunFixture(t, tc.profile, "en-US")
			if tc.remove != "" {
				if err := os.Remove(filepath.Join(cfg.CLDRDir, tc.remove)); err != nil {
					t.Fatal(err)
				}
			}
			sentinel := filepath.Join(cfg.OutDir, "existing.go")
			mustWriteGenCLDRFile(t, sentinel, "unchanged")
			err := Run(t.Context(), cfg, slog.New(slog.DiscardHandler))
			if err == nil {
				t.Fatal("Run accepted an unbacked profile")
			}
			for _, part := range []string{tc.domain, cfg.CLDRDir} {
				if !strings.Contains(err.Error(), part) {
					t.Errorf("error %q missing %q", err, part)
				}
			}
			entries, err := os.ReadDir(cfg.OutDir)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 1 {
				t.Fatalf("failure wrote output: %v", entries)
			}
			got, err := os.ReadFile(sentinel)
			if err != nil || string(got) != "unchanged" {
				t.Fatalf("existing output = %q, %v", got, err)
			}
		})
	}
}

func TestRunRequiresUnitDataForNumberLocales(t *testing.T) {
	t.Parallel()
	cfg := profileRunFixture(t, `{"locales":["en-US"]}`, "en")
	// The parent still has units, but numbers select the child directly.
	if err := os.Remove(filepath.Join(cfg.CLDRDir, "cldr-units-full", "main", "en-US", "units.json")); err != nil {
		t.Fatal(err)
	}
	err := Run(t.Context(), cfg, slog.New(slog.DiscardHandler))
	if err == nil || !containsAll(err.Error(), "en-US", "unit") {
		t.Fatalf("Run() = %v, want missing en-US unit data", err)
	}
	if _, err := os.Stat(cfg.OutDir); !os.IsNotExist(err) {
		t.Fatalf("unexpected output directory, stat error = %v", err)
	}
}

func TestRunRequiresDefaultLocaleForFullOutput(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ tag, data string }{{"zh", "zh"}, {"en-US", "en"}} {
		t.Run(tc.tag, func(t *testing.T) {
			t.Parallel()
			cfg := profileRunFixture(t, `{"locales":["`+tc.tag+`"]}`, tc.data)
			cfg.LocaleIDOut = filepath.Join(cfg.OutDir, "unicode_alias_data.go")
			cfg.LocaleMatcherOut = filepath.Join(cfg.OutDir, "profile_data.go")
			cfg.TimeZoneOut = filepath.Join(cfg.OutDir, "registry_data.go")
			err := Run(t.Context(), cfg, slog.New(slog.DiscardHandler))
			if tc.data == "en" {
				// en-US loads en as a parent even if the profile omits en.
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !containsAll(err.Error(), "default locale", "en", "number") {
				t.Fatalf("Run() = %v, want missing number data for default locale en", err)
			}
			if _, err := os.Stat(cfg.OutDir); !os.IsNotExist(err) {
				t.Fatalf("unexpected output directory, stat error = %v", err)
			}
		})
	}
}

func TestRunLoadsProfileLookupParents(t *testing.T) {
	t.Parallel()
	for locale, dataLocale := range map[string]string{"en-US": "en", "zh-Hans-CN": "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			t.Parallel()
			cfg := profileRunFixture(t, `{"locales":["`+locale+`"]}`, dataLocale)
			root := cfg.CLDRDir
			if dataLocale != "en" {
				for _, pkg := range []string{"cldr-numbers-full", "cldr-dates-full", "cldr-misc-full", "cldr-units-full", "cldr-localenames-full"} {
					parent := filepath.Join(root, pkg, "main", "en")
					entries, err := os.ReadDir(parent)
					if err != nil {
						t.Fatal(err)
					}
					for _, entry := range entries {
						data, err := os.ReadFile(filepath.Join(parent, entry.Name()))
						if err != nil {
							t.Fatal(err)
						}
						mustWriteGenCLDRFile(t, filepath.Join(root, pkg, "main", dataLocale, entry.Name()), strings.ReplaceAll(string(data), `"en"`, strconv.Quote(dataLocale)))
					}
				}
			}
			mustWriteGenCLDRFile(t, filepath.Join(root, "cldr-core", "availableLocales.json"), `{"availableLocales":{"modern":["`+dataLocale+`"]}}`)
			if err := Run(t.Context(), cfg, slog.New(slog.DiscardHandler)); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"cardinal_rules.go", "ordinal_rules.go", "range_rules.go"} {
				rules, err := os.ReadFile(filepath.Join(cfg.PluralOut, name))
				if err != nil {
					t.Fatal(err)
				}
				if !containsAll(string(rules), strconv.Quote(dataLocale), strconv.Quote(locale)) {
					t.Errorf("%s does not cover %q and %q", name, locale, dataLocale)
				}
			}
			manifest, err := os.ReadFile(filepath.Join(cfg.OutDir, "locale", "manifest.go"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(manifest), strconv.Quote(locale)) || strings.Contains(string(manifest), strconv.Quote(dataLocale)) {
				t.Errorf("manifest must only list the configured locale %q", locale)
			}
			for _, domain := range []string{"number", "date", "currency", "timezone", "unit", "list", "relativetime", "displaynames", "locale"} {
				if _, err := os.Stat(filepath.Join(cfg.OutDir, domain, "data.go")); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func profileRunFixture(t *testing.T, profile, locale string) Config {
	t.Helper()
	base := t.TempDir()
	cfg := Config{
		CLDRDir:     filepath.Join(base, "node_modules"),
		OutDir:      filepath.Join(base, "out"),
		PluralOut:   filepath.Join(base, "out", "plural"),
		VersionFile: filepath.Join(base, "VERSION"),
		ProfileFile: filepath.Join(base, "profile.json"),
		TZDataLock:  writeTZDataFixture(t),
	}
	writeRuntimeCLDRFixtures(t, cfg.CLDRDir)
	mustWriteGenCLDRFile(t, cfg.VersionFile, "cldr=48.1.0\nicu=78\ntzdata=2025b\n")
	mustWriteGenCLDRFile(t, cfg.ProfileFile, profile)
	dir := filepath.Join(cfg.CLDRDir, "cldr-core", "supplemental")
	for name, kind := range map[string]string{"plurals.json": "cardinal", "ordinals.json": "ordinal"} {
		mustWriteGenCLDRFile(t, filepath.Join(dir, name), `{"supplemental":{"plurals-type-`+kind+`":{"`+locale+`":{"pluralRule-count-other":""}}}}`)
	}
	mustWriteGenCLDRFile(t, filepath.Join(dir, "pluralRanges.json"), `{"supplemental":{"plurals":{"`+locale+`":{"pluralRange-start-other-end-other":"other"}}}}`)
	return cfg
}
