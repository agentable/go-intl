package main

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunGeneratesRelativeTimeDomain(t *testing.T) {
	t.Parallel()

	// Missing short and narrow styles inherit long. Missing one inherits other.
	cfg := relativeTimeConfig(t, `"relativeTimePattern-count-one":"in {0} day",`, "")
	out := cfg.OutDir
	if err := Run(t.Context(), cfg, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatalf("Run: %v", err)
	}

	// The retired root literal renderer must not produce relative_time.go anymore.
	if _, err := os.Stat(filepath.Join(out, "relative_time.go")); !os.IsNotExist(err) {
		t.Fatalf("root relative_time.go should no longer be generated, stat err = %v", err)
	}
	// The alias wrapper is retired; the domain owns hand-written accessors.go that
	// the generator never produces.
	if _, err := os.Stat(filepath.Join(out, "relativetime", "accessors.go")); !os.IsNotExist(err) {
		t.Fatalf("relativetime/accessors.go wrapper should no longer be generated, stat err = %v", err)
	}

	path := filepath.Join(out, "relativetime", "data.go")
	payload, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read relativetime/data.go: %v", err)
	}
	if !containsAll(string(payload), "package relativetime", "//go:embed data.bin", "_relativeTimeIndexBlob", "_relativeTimeFieldBlob", "_relativeTimeSupportedBlob") {
		t.Fatalf("relativetime/data.go missing expected embedded payload:\n%s", payload)
	}
	if !containsAll(readGeneratedStringTable(t, path), "{0} second ago", "in {0} seconds", "yesterday") {
		t.Fatal("relativetime/data.bin missing expected relative time strings")
	}
}

func TestRunRejectsIncompleteRelativeTimeBeforeWriting(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, old, replacement, style, tense string }{
		{"missing unit", `"day":`, `"weekday":`, "long", "future"},
		{"missing future other", `,"relativeTimePattern-count-other":"in {0} days"`, "", "long", "future"},
		{"missing past other", `,"relativeTimePattern-count-other":"{0} days ago"`, "", "long", "past"},
		{"partial short", `"day":`, `"day-short":{"relative-type-0":"today"},"day":`, "short", "future"},
		{"empty narrow", `"day":`, `"day-narrow":{},"day":`, "narrow", "future"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := relativeTimeConfig(t, tc.old, tc.replacement)
			err := Run(t.Context(), cfg, slog.New(slog.DiscardHandler))
			if err == nil || !containsAll(err.Error(), "en", "day", tc.style, tc.tense, "other") {
				t.Fatalf("Run() = %v, want missing en day %s %s other", err, tc.style, tc.tense)
			}
			if _, err := os.Stat(cfg.OutDir); !os.IsNotExist(err) {
				t.Fatalf("expected no output before validation, stat returned %v", err)
			}
		})
	}
}

func relativeTimeConfig(t *testing.T, old, replacement string) Config {
	t.Helper()
	dir := t.TempDir()
	root := filepath.Join(dir, "node_modules")
	writeRuntimeCLDRFixtures(t, root)
	path := filepath.Join(root, "cldr-dates-full", "main", "en", "dateFields.json")
	data := relativeTimeJSON("en")
	if !strings.Contains(data, old) {
		t.Fatalf("relative time fixture is missing %q", old)
	}
	mustWriteGenCLDRFile(t, path, strings.Replace(data, old, replacement, 1))
	version := filepath.Join(dir, "VERSION")
	mustWriteGenCLDRFile(t, version, "cldr=48.1.0\nicu=78\ntzdata=2025b\n")
	return Config{
		CLDRDir:     root,
		OutDir:      filepath.Join(dir, "out"),
		VersionFile: version,
		ProfileFile: writeLocaleProfileFixture(t, dir),
		TZDataLock:  writeTZDataFixture(t),
	}
}

func writeRelativeTimeCLDRFixture(t *testing.T, root string) {
	t.Helper()
	for _, loc := range []string{"en", "zh", "zh-Hans"} {
		path := filepath.Join(root, "cldr-dates-full", "main", loc, "dateFields.json")
		mustWriteGenCLDRFile(t, path, relativeTimeJSON(loc))
	}
}

func relativeTimeJSON(locale string) string {
	return `{"main":{"` + locale + `":{"dates":{"fields":{"second":{"relative-type-0":"now","relativeTime-type-future":{"relativeTimePattern-count-one":"in {0} second","relativeTimePattern-count-other":"in {0} seconds"},"relativeTime-type-past":{"relativeTimePattern-count-one":"{0} second ago","relativeTimePattern-count-other":"{0} seconds ago"}},"minute":{"relativeTime-type-future":{"relativeTimePattern-count-one":"in {0} minute","relativeTimePattern-count-other":"in {0} minutes"},"relativeTime-type-past":{"relativeTimePattern-count-one":"{0} minute ago","relativeTimePattern-count-other":"{0} minutes ago"}},"hour":{"relativeTime-type-future":{"relativeTimePattern-count-one":"in {0} hour","relativeTimePattern-count-other":"in {0} hours"},"relativeTime-type-past":{"relativeTimePattern-count-one":"{0} hour ago","relativeTimePattern-count-other":"{0} hours ago"}},"day":{"relative-type--1":"yesterday","relative-type-0":"today","relative-type-1":"tomorrow","relativeTime-type-future":{"relativeTimePattern-count-one":"in {0} day","relativeTimePattern-count-other":"in {0} days"},"relativeTime-type-past":{"relativeTimePattern-count-one":"{0} day ago","relativeTimePattern-count-other":"{0} days ago"}},"week":{"relativeTime-type-future":{"relativeTimePattern-count-one":"in {0} week","relativeTimePattern-count-other":"in {0} weeks"},"relativeTime-type-past":{"relativeTimePattern-count-one":"{0} week ago","relativeTimePattern-count-other":"{0} weeks ago"}},"month":{"relativeTime-type-future":{"relativeTimePattern-count-one":"in {0} month","relativeTimePattern-count-other":"in {0} months"},"relativeTime-type-past":{"relativeTimePattern-count-one":"{0} month ago","relativeTimePattern-count-other":"{0} months ago"}},"quarter":{"relativeTime-type-future":{"relativeTimePattern-count-one":"in {0} quarter","relativeTimePattern-count-other":"in {0} quarters"},"relativeTime-type-past":{"relativeTimePattern-count-one":"{0} quarter ago","relativeTimePattern-count-other":"{0} quarters ago"}},"year":{"displayName":"year","relativeTime-type-future":{"relativeTimePattern-count-one":"in {0} year","relativeTimePattern-count-other":"in {0} years"},"relativeTime-type-past":{"relativeTimePattern-count-one":"{0} year ago","relativeTimePattern-count-other":"{0} years ago"}}}}}}}`
}
