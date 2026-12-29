package main

import (
	"bytes"
	"compress/flate"
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/agentable/go-intl/tools/internal/datapin"
)

func writeRuntimeCLDRFixtures(t *testing.T, root string) {
	t.Helper()
	writeBaseCLDRFixture(t, root)
	writeNumberCLDRFixture(t, root)
	writeDateCLDRFixture(t, root)
	writeTimeZoneCLDRFixture(t, root)
	writeUnitCLDRFixture(t, root)
	writeListPatternCLDRFixture(t, root)
	writeRelativeTimeCLDRFixture(t, root)
	writeDisplayNamesCLDRFixture(t, root)
	entries, err := os.ReadDir(filepath.Join(root, "cldr-localenames-full", "main", "en"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		data, err := os.ReadFile(filepath.Join(root, "cldr-localenames-full", "main", "en", entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		mustWriteGenCLDRFile(t, filepath.Join(root, "cldr-localenames-full", "main", "zh", entry.Name()), strings.ReplaceAll(string(data), `"en"`, `"zh"`))
	}
}

func TestRunGeneratesLocalesAndLikelySubtags(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	root := filepath.Join(dir, "node_modules")
	writeRuntimeCLDRFixtures(t, root)
	out := filepath.Join(dir, "out")
	if err := os.MkdirAll(out, 0o777); err != nil {
		t.Fatalf("mkdir out: %v", err)
	}
	versionPath := filepath.Join(out, "VERSION")
	if err := os.WriteFile(versionPath, []byte("cldr=48.1.0\nicu=78\ntzdata=2025b\n"), 0o666); err != nil {
		t.Fatalf("write VERSION: %v", err)
	}

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := Run(context.Background(), Config{CLDRDir: root, OutDir: out, VersionFile: versionPath, ProfileFile: writeLocaleProfileFixture(t, dir), TZDataLock: writeTZDataFixture(t)}, log); err != nil {
		t.Fatalf("Run: %v", err)
	}

	// The retired root literal renderers must no longer produce strings.go,
	// locales.go, or likely_subtags.go; the locale kernel now owns a const-only
	// data.go plus hand-written decode.go/accessors.go.
	for _, retired := range []string{"strings.go", "locales.go", "likely_subtags.go", "collations.go", "preference.go", "manifest.go", "supported.go", "locale_matching.go", "regions.go", "timezones.go"} {
		if _, err := os.Stat(filepath.Join(out, retired)); !os.IsNotExist(err) {
			t.Fatalf("root %s should no longer be generated, stat err = %v", retired, err)
		}
	}

	// The locale kernel payload is a const-only data.go carrying the registry,
	// likely-subtags, numbering, and preference blobs plus the private _data table
	// the decoder reads.
	payload, err := os.ReadFile(filepath.Join(out, "locale", "data.go"))
	if err != nil {
		t.Fatalf("read locale/data.go: %v", err)
	}
	if !containsAll(string(payload), "package cldrlocale", "//go:embed data.bin", "_localeBlob", "_likelyBareTable", "_likelyCompoundTable", "_directionBlob", "_numberingBlob") {
		t.Fatalf("locale/data.go missing expected embedded payload:\n%s", payload)
	}
	// The _data const is emitted in 64-byte chunks, so locale tags can straddle a
	// chunk boundary. Reconstruct the concatenated string literals before
	// asserting the expected tags are present.
	reconstructed := readGeneratedStringTable(t, filepath.Join(out, "locale", "data.go"))
	if !containsAll(reconstructed, "und", "en", "zh-Hans") {
		t.Fatalf("locale/data.go _data missing expected locale tags:\n%s", payload)
	}

	// The manifest is owned by the locale kernel now.
	manifest, err := os.ReadFile(filepath.Join(out, "locale", "manifest.go"))
	if err != nil {
		t.Fatalf("read locale/manifest.go: %v", err)
	}
	if !containsAll(string(manifest), "package cldrlocale", "type DataManifest struct", "func Manifest() DataManifest") {
		t.Fatalf("locale/manifest.go missing expected content:\n%s", manifest)
	}
}

func TestRunFallsBackToFullAvailableLocales(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	root := filepath.Join(dir, "node_modules")
	writeRuntimeCLDRFixtures(t, root)
	available := `{"availableLocales":{"modern":[],"full":["und","en","en-US","zh","zh-Hans","zh-Hans-CN"]}}`
	if err := os.WriteFile(filepath.Join(root, "cldr-core", "availableLocales.json"), []byte(available), 0o666); err != nil {
		t.Fatalf("write availableLocales: %v", err)
	}
	out := filepath.Join(dir, "out")
	if err := os.MkdirAll(out, 0o777); err != nil {
		t.Fatalf("mkdir out: %v", err)
	}
	versionPath := filepath.Join(out, "VERSION")
	if err := os.WriteFile(versionPath, []byte("cldr=48.1.0\nicu=78\ntzdata=2025b\n"), 0o666); err != nil {
		t.Fatalf("write VERSION: %v", err)
	}

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := Run(context.Background(), Config{CLDRDir: root, OutDir: out, VersionFile: versionPath, ProfileFile: writeLocaleProfileFixture(t, dir), TZDataLock: writeTZDataFixture(t)}, log); err != nil {
		t.Fatalf("Run: %v", err)
	}
	reconstructed := readGeneratedStringTable(t, filepath.Join(out, "locale", "data.go"))
	if !containsAll(reconstructed, "en", "en-US") {
		t.Fatalf("locale/data.go _data missing fallback locales:\n%s", reconstructed)
	}
}

func TestRunAcceptsNestedAvailableLocales(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	root := filepath.Join(dir, "node_modules")
	writeRuntimeCLDRFixtures(t, root)
	available := `{"availableLocales":{"modern":{"_cldrVersion":"48","modern":["und","en","en-US","zh","zh-Hans","zh-Hans-CN"]}}}`
	if err := os.WriteFile(filepath.Join(root, "cldr-core", "availableLocales.json"), []byte(available), 0o666); err != nil {
		t.Fatalf("write availableLocales: %v", err)
	}
	out := filepath.Join(dir, "out")
	if err := os.MkdirAll(out, 0o777); err != nil {
		t.Fatalf("mkdir out: %v", err)
	}
	versionPath := filepath.Join(out, "VERSION")
	if err := os.WriteFile(versionPath, []byte("cldr=48.1.0\nicu=78\ntzdata=2025b\n"), 0o666); err != nil {
		t.Fatalf("write VERSION: %v", err)
	}

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := Run(context.Background(), Config{CLDRDir: root, OutDir: out, VersionFile: versionPath, ProfileFile: writeLocaleProfileFixture(t, dir), TZDataLock: writeTZDataFixture(t)}, log); err != nil {
		t.Fatalf("Run: %v", err)
	}
}

func writeBaseCLDRFixture(t *testing.T, root string) {
	t.Helper()
	for _, name := range datapin.RequiredCLDRPackages() {
		if err := os.MkdirAll(filepath.Join(root, name), 0o777); err != nil {
			t.Fatalf("mkdir %s: %v", name, err)
		}
		meta := `{"name":"` + name + `","version":"48.1.0"}`
		if err := os.WriteFile(filepath.Join(root, name, "package.json"), []byte(meta), 0o666); err != nil {
			t.Fatalf("write %s package.json: %v", name, err)
		}
	}
	available := `{"availableLocales":{"modern":["und","en","en-US","zh","zh-Hans","zh-Hans-CN"]}}`
	if err := os.WriteFile(filepath.Join(root, "cldr-core", "availableLocales.json"), []byte(available), 0o666); err != nil {
		t.Fatalf("write availableLocales: %v", err)
	}
	directions := `{"scriptMetadata":{"Latn":{"rtl":"NO"}}}`
	if err := os.WriteFile(filepath.Join(root, "cldr-core", "scriptMetadata.json"), []byte(directions), 0o666); err != nil {
		t.Fatalf("write scriptMetadata: %v", err)
	}
	likely := `{"supplemental":{"likelySubtags":{"en":"en_Latn_US","zh":"zh_Hans_CN","zh_Hant":"zh_Hant_TW"}}}`
	supp := filepath.Join(root, "cldr-core", "supplemental")
	if err := os.MkdirAll(supp, 0o777); err != nil {
		t.Fatalf("mkdir supplemental: %v", err)
	}
	if err := os.WriteFile(filepath.Join(supp, "likelySubtags.json"), []byte(likely), 0o666); err != nil {
		t.Fatalf("write likelySubtags: %v", err)
	}
	mustWriteGenCLDRFile(t, filepath.Join(supp, "parentLocales.json"), `{"supplemental":{"parentLocales":{"parentLocale":{"zh-Hant":"und"}}}}`)
	aliases := `{"supplemental":{"metadata":{"alias":{"subdivisionAlias":{"cn11":{"_replacement":"cnbj"}},"languageAlias":{"iw":{"_replacement":"he"}},"scriptAlias":{"Qaai":{"_replacement":"Zinh"}},"territoryAlias":{"BU":{"_replacement":"MM"}},"variantAlias":{"heploc":{"_replacement":"alalc97"}},"zoneAlias":{"EST5EDT":{"_reason":"deprecated","_replacement":"America/New_York"}}}}}}`
	if err := os.WriteFile(filepath.Join(supp, "aliases.json"), []byte(aliases), 0o666); err != nil {
		t.Fatalf("write aliases: %v", err)
	}
	languageMatching := `{"supplemental":{"languageMatching":{"written-new":{"paradigmLocales":{"_locales":["en"]},"matchVariables":{},"languageMatch":[{"_desired":"*-*-*","_supported":"*-*-*","_distance":4}]}}}}`
	if err := os.WriteFile(filepath.Join(supp, "languageMatching.json"), []byte(languageMatching), 0o666); err != nil {
		t.Fatalf("write languageMatching: %v", err)
	}
	containment := `{"supplemental":{"territoryContainment":{"001":{"_contains":["US"]}}}}`
	if err := os.WriteFile(filepath.Join(supp, "territoryContainment.json"), []byte(containment), 0o666); err != nil {
		t.Fatalf("write territoryContainment: %v", err)
	}
	bcp47 := `{"keyword":{"u":{"ca":{"gregory":{"_alias":"gregorian"}}}}}`
	bcp47Dir := filepath.Join(root, "cldr-bcp47", "bcp47")
	if err := os.MkdirAll(bcp47Dir, 0o777); err != nil {
		t.Fatalf("mkdir bcp47: %v", err)
	}
	if err := os.WriteFile(filepath.Join(bcp47Dir, "calendar.json"), []byte(bcp47), 0o666); err != nil {
		t.Fatalf("write bcp47 fixture: %v", err)
	}
}

func writeLocaleProfileFixture(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "locale-profile.json")
	profile := `{"locales":["en","en-US","zh","zh-Hans","zh-Hans-CN"]}`
	if err := os.WriteFile(path, []byte(profile), 0o666); err != nil {
		t.Fatalf("write locale profile: %v", err)
	}
	return path
}

func containsAll(s string, needles ...string) bool {
	for _, needle := range needles {
		if !strings.Contains(s, needle) {
			return false
		}
	}
	return true
}

var (
	flateSlicePattern   = regexp.MustCompile(`flateblob\.Blob\{Data:\s*&_payload,\s*Start:\s*(\d+),\s*End:\s*(\d+),\s*RawLen:\s*(\d+)\}`)
	chunkedSlicePattern = regexp.MustCompile(`flateblob\.Chunked\{Data:\s*&_payload,\s*Start:\s*(\d+),\s*End:\s*(\d+)\}`)
	rawSlicePattern     = regexp.MustCompile(`codec\.Span\{Data:\s*&_payload,\s*Start:\s*(\d+),\s*End:\s*(\d+)\}`)
)

func readGeneratedStringTable(t *testing.T, dataGoPath string) string {
	t.Helper()
	goSrc, err := os.ReadFile(dataGoPath)
	if err != nil {
		t.Fatalf("read %s: %v", dataGoPath, err)
	}
	binPath := filepath.Join(filepath.Dir(dataGoPath), "data.bin")
	binData, err := os.ReadFile(binPath)
	if err != nil {
		t.Fatalf("read %s: %v", binPath, err)
	}
	var out strings.Builder
	for _, m := range flateSlicePattern.FindAllStringSubmatch(string(goSrc), -1) {
		start, _ := strconv.Atoi(m[1])
		end, _ := strconv.Atoi(m[2])
		zr := flate.NewReader(bytes.NewReader(binData[start:end]))
		raw, err := io.ReadAll(zr)
		_ = zr.Close()
		if err != nil {
			t.Fatalf("inflate %s[%d:%d]: %v", binPath, start, end, err)
		}
		out.Write(raw)
	}
	for _, m := range chunkedSlicePattern.FindAllStringSubmatch(string(goSrc), -1) {
		start, _ := strconv.Atoi(m[1])
		end, _ := strconv.Atoi(m[2])
		chunked := binData[start:end]
		pos := 0
		readVarint := func() int {
			var x uint64
			var shift uint
			for {
				b := chunked[pos]
				pos++
				x |= uint64(b&0x7f) << shift
				if b < 0x80 {
					return int(x)
				}
				shift += 7
			}
		}
		count := readVarint()
		for range count {
			_ = readVarint() // rawLen
			compLen := readVarint()
			zr := flate.NewReader(bytes.NewReader(chunked[pos : pos+compLen]))
			raw, err := io.ReadAll(zr)
			_ = zr.Close()
			if err != nil {
				t.Fatalf("inflate chunk %s[%d:%d]: %v", binPath, start, end, err)
			}
			out.Write(raw)
			pos += compLen
		}
	}
	for _, m := range rawSlicePattern.FindAllStringSubmatch(string(goSrc), -1) {
		start, _ := strconv.Atoi(m[1])
		end, _ := strconv.Atoi(m[2])
		out.Write(binData[start:end])
	}
	return out.String()
}
