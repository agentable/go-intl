package main

import (
	"encoding/json/jsontext"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/agentable/go-intl/internal/unitid"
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

func fullProfileRunFixture(t *testing.T, profile, locale string) Config {
	t.Helper()
	cfg := profileRunFixture(t, profile, locale)
	cfg.LocaleIDOut = filepath.Join(cfg.OutDir, "unicode_alias_data.go")
	cfg.LocaleMatcherOut = filepath.Join(cfg.OutDir, "profile_data.go")
	cfg.TimeZoneOut = filepath.Join(cfg.OutDir, "registry_data.go")

	var patterns strings.Builder
	for _, key := range unitid.SanctionedUnitIdentifiers() {
		patterns.WriteString(`"` + key + `":{"unitPattern-count-other":"{0} unit"},`)
	}
	width := `{` + patterns.String() + `"per":{"compoundUnitPattern":"{0}/{1}"}}`
	dir := filepath.Join(cfg.CLDRDir, "cldr-units-full", "main")
	locales, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range locales {
		tag := entry.Name()
		doc := `{"main":{"` + tag + `":{"units":{"long":` + width + `,"short":` + width + `,"narrow":` + width + `}}}}`
		mustWriteGenCLDRFile(t, filepath.Join(dir, tag, "units.json"), doc)
	}
	return cfg
}

func TestRunRequiresCompleteUnitWidthsForFullOutput(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		key, unit string
		count     int
	}{
		{"length-meter", "meter", 1},
		{"duration-second", "second", -1},
	} {
		t.Run(tc.key, func(t *testing.T) {
			t.Parallel()
			cfg := fullProfileRunFixture(t, `{"locales":["en-US"]}`, "en")
			path := filepath.Join(cfg.CLDRDir, "cldr-units-full", "main", "en-US", "units.json")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			row := `"` + tc.key + `":{"unitPattern-count-other":"{0} unit"},`
			mustWriteGenCLDRFile(t, path, strings.Replace(string(data), row, "", tc.count))
			err = Run(t.Context(), cfg, slog.New(slog.DiscardHandler))
			if err == nil || !containsAll(err.Error(), "en-US", "long", tc.unit) {
				t.Fatalf("Run() = %v, want missing en-US long %s", err, tc.unit)
			}
			if _, err := os.Stat(cfg.OutDir); !os.IsNotExist(err) {
				t.Fatalf("unexpected output directory, stat error = %v", err)
			}
		})
	}
}

func TestRunRequiresCompleteDateNamesForFullOutput(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ name, old, replacement, field string }{
		{"month", `"1":"January",`, "", "months.format.wide.1"},
		{"weekday", `"sun":"Sun",`, "", "days.format.abbreviated.sun"},
		{"era", `"0":"B",`, "", "eras.narrow.0"},
		{"empty era", `"1":"AD"`, `"1":""`, "eras.abbreviated.1"},
		{"stand-alone", `"stand-alone":{"wide":{"1":"January",`, `"stand-alone":{"wide":{`, "months.stand-alone.wide.1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := fullProfileRunFixture(t, `{"locales":["en-US"]}`, "en")
			// Both calendars must agree, even when they share a missing name.
			for _, file := range []string{"ca-gregorian.json", "ca-generic.json"} {
				path := filepath.Join(cfg.CLDRDir, "cldr-dates-full", "main", "en-US", file)
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				mustWriteGenCLDRFile(t, path, strings.Replace(string(data), tc.old, tc.replacement, 1))
			}
			err := Run(t.Context(), cfg, slog.New(slog.DiscardHandler))
			if err == nil || !containsAll(err.Error(), cfg.CLDRDir, "en-US", tc.field) {
				t.Fatalf("Run() = %v, want missing en-US %s", err, tc.field)
			}
			if _, err := os.Stat(cfg.OutDir); !os.IsNotExist(err) {
				t.Fatalf("unexpected output directory, stat error = %v", err)
			}
		})
	}
}

func TestRunRequiresCurrencyDataForNumberLocales(t *testing.T) {
	t.Parallel()
	cfg := fullProfileRunFixture(t, `{"locales":["en-US"]}`, "en")
	// The en currency table is available, but NumberFormat uses the en-US handle.
	path := filepath.Join(cfg.CLDRDir, "cldr-numbers-full", "main", "en-US", "currencies.json")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	err := Run(t.Context(), cfg, slog.New(slog.DiscardHandler))
	if err == nil || !containsAll(err.Error(), "en-US", "currency") {
		t.Fatalf("Run() = %v, want missing en-US currency data", err)
	}
	if _, err := os.Stat(cfg.OutDir); !os.IsNotExist(err) {
		t.Fatalf("unexpected output directory, stat error = %v", err)
	}
}

func TestRunRejectsMissingPatternParents(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ parent, filename string }{
		{"en-001", "listPatterns.json"},
		{"und", "dateFields.json"},
	} {
		t.Run(tc.filename, func(t *testing.T) {
			t.Parallel()
			cfg := fullProfileRunFixture(t, `{"locales":["en-US"]}`, "en")
			// Both files normally inherit en. Supply the other one directly.
			if tc.filename == "dateFields.json" {
				mustWriteGenCLDRFile(t, filepath.Join(cfg.CLDRDir, "cldr-misc-full", "main", "en-US", "listPatterns.json"), listPatternsJSON("en-US"))
			} else {
				mustWriteGenCLDRFile(t, filepath.Join(cfg.CLDRDir, "cldr-dates-full", "main", "en-US", "dateFields.json"), relativeTimeJSON("en-US"))
			}
			mustWriteGenCLDRFile(t, filepath.Join(cfg.CLDRDir, "cldr-core", "supplemental", "parentLocales.json"),
				`{"supplemental":{"parentLocales":{"parentLocale":{"en-US":"`+tc.parent+`"}}}}`)
			err := Run(t.Context(), cfg, slog.New(slog.DiscardHandler))
			if err == nil || !containsAll(err.Error(), cfg.CLDRDir, "en-US", tc.filename, tc.parent) {
				t.Fatalf("Run() = %v, want missing en-US %s with parent %s", err, tc.filename, tc.parent)
			}
			if _, err := os.Stat(cfg.OutDir); !os.IsNotExist(err) {
				t.Fatalf("unexpected output directory, stat error = %v", err)
			}
		})
	}
}

func TestRunRequiresDefaultLocaleForFullOutput(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ tag, data string }{{"zh", "zh"}, {"en-US", "en"}} {
		t.Run(tc.tag, func(t *testing.T) {
			t.Parallel()
			cfg := fullProfileRunFixture(t, `{"locales":["`+tc.tag+`"]}`, tc.data)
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

func TestRunReportsInvalidPluralSource(t *testing.T) {
	t.Parallel()
	cfg := profileRunFixture(t, `{"locales":["en-US"]}`, "en")
	cfg.PluralsFile = filepath.Join(cfg.CLDRDir, "cldr-core", "supplemental", "candidate.json")
	log := slog.New(slog.DiscardHandler)
	if err := Run(t.Context(), cfg, log); !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), cfg.PluralsFile) {
		t.Fatalf("missing plural input: %v", err)
	}
	mustWriteGenCLDRFile(t, cfg.PluralsFile, "{")
	err := Run(t.Context(), cfg, log)
	if _, ok := errors.AsType[*jsontext.SyntacticError](err); !ok || !strings.Contains(err.Error(), cfg.PluralsFile) {
		t.Fatalf("malformed plural input: %v", err)
	}
	if _, err := os.Stat(cfg.OutDir); !os.IsNotExist(err) {
		t.Fatalf("unexpected output, stat error = %v", err)
	}
}
