package conformance

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCoverageReportCountsFixturesAndDivergences(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	packageDir := filepath.Join(root, "numberformat")
	writeCoverageFixtureFile(t, packageDir, "manual/basic.json", `[
		{"id":"nf-manual","source":"manual","locale":"en-US","options":{},"input":1,"expected":"1"}
	]`)
	writeCoverageFixtureFile(t, packageDir, "formatjs/basic.json", `[
		{"id":"nf-formatjs","source":"formatjs:packages/intl-numberformat/tests/basic.test.ts","locale":"en-US","options":{},"input":2,"expected":"2"}
	]`)
	writeCoverageFixtureFile(t, packageDir, "node-v26/basic.json", `[
		{"id":"nf-node-v26-basic","source":"node:v26.15.0:numberFormats","locale":"en-US","options":{},"input":3,"expected":"3"}
	]`)
	writeDivergenceFile(t, packageDir, "id: nf-formatjs\nsource: formatjs:packages/intl-numberformat/tests/basic.test.ts\nowner: numberformat\nstatus: accepted\nreason: accepted reference mismatch\nreview_after: 2026-11-01\nremoval_path: refresh the native reference\n")

	report, err := buildCoverageReport([]string{packageDir})
	if err != nil {
		t.Fatalf("buildCoverageReport() error = %v", err)
	}
	if report.Total.Fixtures != 3 || report.Total.Sources != 3 || report.Total.Manual != 1 || report.Total.FormatJS != 1 || report.Total.Node != 1 {
		t.Fatalf("coverage totals = %+v, want one manual, formatjs, and node fixture", report.Total)
	}
	if report.Total.Divergences != 1 {
		t.Fatalf("coverage audit totals = %+v, want one divergence", report.Total)
	}
	output := formatCoverageReport(report)
	for _, want := range []string{"numberformat:", "fixtures=3", "divergences=1"} {
		if !strings.Contains(output, want) {
			t.Fatalf("formatCoverageReport() = %q, want %q", output, want)
		}
	}
	wrapperOutput, err := CoverageReport([]string{packageDir})
	if err != nil {
		t.Fatalf("CoverageReport() error = %v", err)
	}
	if wrapperOutput != output {
		t.Fatalf("CoverageReport() = %q, want %q", wrapperOutput, output)
	}
}

func TestCoverageReportSortsPackages(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	zetaDir := filepath.Join(root, "zeta")
	alphaDir := filepath.Join(root, "alpha")
	writeCoverageFixtureFile(t, zetaDir, "manual/basic.json", `[
		{"id":"zeta-basic","source":"manual","locale":"en-US","options":{},"input":1,"expected":"1"}
	]`)
	writeCoverageFixtureFile(t, alphaDir, "node-v26/basic.json", `[
		{"id":"alpha-node-v26-basic","source":"node:v26.0.0:alpha","locale":"en-US","options":{},"input":1,"expected":"1"}
	]`)

	report, err := buildCoverageReport([]string{zetaDir, alphaDir})
	if err != nil {
		t.Fatalf("buildCoverageReport() error = %v", err)
	}
	if len(report.Packages) != 2 || report.Packages[0].Package != "alpha" || report.Packages[1].Package != "zeta" {
		t.Fatalf("buildCoverageReport().Packages = %+v, want alpha then zeta", report.Packages)
	}
	if report.Total.Fixtures != 2 || report.Total.Sources != 2 {
		t.Fatalf("buildCoverageReport() = %+v, want two fixtures", report)
	}
}

func TestDivergenceIDLoaderRequiresAuditableActiveEntries(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	path := filepath.Join(root, "divergences.md")
	writeDivergenceFileAt(t, path, "id: missing-source\nowner: numberformat\nstatus: accepted\nreason: mismatch\nreview_after: 2026-11-01\nremoval_path: refresh the native reference\n")
	if _, err := loadDivergenceIDs(path); !errors.Is(err, errMissingDivergenceField) {
		t.Fatalf("loadDivergenceIDs() error = %v, want missing field", err)
	} else {
		assertMissingDivergenceField(t, err, divergenceFieldSource)
	}

	writeDivergenceFileAt(t, path, "id: missing-owner\nsource: manual:one\nstatus: accepted\nreason: mismatch\nreview_after: 2026-11-01\nremoval_path: refresh the native reference\n")
	if _, err := loadDivergenceIDs(path); !errors.Is(err, errMissingDivergenceField) {
		t.Fatalf("loadDivergenceIDs() error = %v, want missing owner field", err)
	} else {
		assertMissingDivergenceField(t, err, divergenceFieldOwner)
	}

	writeDivergenceFileAt(t, path, "id: missing-removal\nsource: manual:one\nowner: numberformat\nstatus: accepted\nreason: mismatch\nreview_after: 2026-11-01\n")
	if _, err := loadDivergenceIDs(path); !errors.Is(err, errMissingDivergenceField) {
		t.Fatalf("loadDivergenceIDs() error = %v, want missing removal_path field", err)
	} else {
		assertMissingDivergenceField(t, err, divergenceFieldRemovalPath)
	}

	writeDivergenceFileAt(t, path, `
id: duplicate
source: manual:one
owner: numberformat
status: accepted
reason: mismatch
review_after: 2026-11-01
removal_path: refresh the native reference

id: duplicate
source: manual:two
owner: numberformat
status: accepted
reason: mismatch
review_after: 2026-11-01
removal_path: refresh the native reference
`)
	if _, err := loadDivergenceIDs(path); !errors.Is(err, errDuplicateDivergenceID) {
		t.Fatalf("loadDivergenceIDs() error = %v, want duplicate id", err)
	}

	writeDivergenceFileAt(t, path, `
id: invalid-status
source: manual:one
owner: numberformat
status: pending
reason: mismatch
review_after: 2026-11-01
removal_path: refresh the native reference
`)
	if _, err := loadDivergenceIDs(path); !errors.Is(err, errInvalidDivergenceStatus) {
		t.Fatalf("loadDivergenceIDs() error = %v, want invalid status", err)
	}

	writeDivergenceFileAt(t, path, `
id: invalid-date
source: manual:one
owner: numberformat
status: accepted
reason: mismatch
review_after: soon
removal_path: refresh the native reference
`)
	if _, err := loadDivergenceIDs(path); !errors.Is(err, errInvalidDivergenceReviewDate) {
		t.Fatalf("loadDivergenceIDs() error = %v, want invalid review date", err)
	}

	writeDivergenceFileAt(t, path, `
id: active
source: manual:one
owner: numberformat
status: accepted
reason: mismatch
review_after: 2026-11-01
removal_path: refresh the native reference

id: historical
source: manual:historical
owner: numberformat
status: resolved
reason: old mismatch
review_after: 2026-11-01
removal_path: retained as audited history
`)
	ids, err := loadDivergenceIDs(path)
	if err != nil {
		t.Fatalf("loadDivergenceIDs() error = %v", err)
	}
	if _, ok := ids["active"]; !ok {
		t.Fatalf("loadDivergenceIDs() = %v, want active id", ids)
	}
	if _, ok := ids["historical"]; ok {
		t.Fatalf("loadDivergenceIDs() = %v, want resolved id excluded", ids)
	}
}

func TestDivergenceIDLoaderRejectsMalformedRecords(t *testing.T) {
	t.Parallel()

	valid := func(extra string) string {
		return "id: entry\nsource: manual:one\nowner: numberformat\nstatus: accepted\nreason: mismatch\nreview_after: 2026-11-01\nremoval_path: refresh the native reference\n" + extra
	}
	tests := []struct {
		name string
		data string
		want error
	}{
		{name: "unknown field", data: valid("ticket: 42\n"), want: errUnknownDivergenceField},
		{name: "duplicate field", data: valid("owner: pluralrules\n"), want: errDuplicateDivergenceField},
		{name: "malformed line", data: valid("not a field\n"), want: errMalformedDivergenceLine},
		{name: "field before id", data: "owner: numberformat\n", want: errMissingDivergenceField},
		{name: "missing status", data: "id: partial\nsource: manual:one\nowner: numberformat\nreason: mismatch\nreview_after: 2026-11-01\nremoval_path: later\n", want: errMissingDivergenceField},
		{name: "trailing partial record", data: valid("\nid: trailing\nsource: manual:two\n"), want: errMissingDivergenceField},
		{name: "resolved invalid date", data: "id: history\nsource: manual:one\nowner: numberformat\nstatus: resolved\nreason: old\nreview_after: someday\nremoval_path: historical\n", want: errInvalidDivergenceReviewDate},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "divergences.md")
			writeDivergenceFileAt(t, path, tc.data)
			if _, err := loadDivergenceIDs(path); !errors.Is(err, tc.want) {
				t.Fatalf("loadDivergenceIDs() error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestDivergenceIDLoaderAllowsBlankLinesAndComments(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "divergences.md")
	writeDivergenceFileAt(t, path, "# Divergence ledger\n\nid: active\nsource: manual:one\nowner: numberformat\nstatus: accepted\nreason: mismatch\nreview_after: 2026-11-01\nremoval_path: later\n# End record\n")
	ids, err := loadDivergenceIDs(path)
	if err != nil {
		t.Fatalf("loadDivergenceIDs() error = %v", err)
	}
	if _, ok := ids["active"]; !ok || len(ids) != 1 {
		t.Fatalf("loadDivergenceIDs() = %v, want active only", ids)
	}
}

func assertMissingDivergenceField(t *testing.T, err error, field divergenceField) {
	t.Helper()

	detail, ok := errors.AsType[*missingDivergenceFieldError](err)
	if !ok {
		t.Fatalf("error = %T, want *missingDivergenceFieldError", err)
	}
	if detail.Field != field {
		t.Fatalf("missing divergence field = %q, want %q", detail.Field, field)
	}
}

func TestValidateDivergencesAuditsActiveEntries(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	packageDir := filepath.Join(root, "numberformat")
	if err := os.MkdirAll(packageDir, 0o777); err != nil {
		t.Fatal(err)
	}
	if err := ValidateDivergences(packageDir); err != nil {
		t.Fatalf("ValidateDivergences(missing file) error = %v, want nil", err)
	}

	writeConformanceFixtureFile(t, packageDir, `[
		{"id":"nf-basic","source":"manual","locale":"en-US","options":{},"input":1,"expected":"1.0"},
		{"id":"adopted","source":"manual","locale":"en-US","options":{},"input":1,"expected":"1","expectedParts":[{"type":"integer","value":"1"}],"expectedResolvedOptions":{"locale":"en-US"}}
	]`)

	missingRoot := filepath.Join(root, "missing")
	if err := ValidateDivergences(missingRoot); !errors.Is(err, errMissingPackageRoot) {
		t.Fatalf("ValidateDivergences(missing root) error = %v, want missing package root", err)
	}

	writeDivergenceFile(t, packageDir, "id: nf-basic\nsource: manual\nowner: numberformat\nstatus: accepted\nreason: accepted reference mismatch\nadopted_fixture: adopted\nreview_after: 2026-11-01\nremoval_path: refresh the native reference\n")
	if err := ValidateDivergences(packageDir); err != nil {
		t.Fatalf("ValidateDivergences() error = %v, want nil", err)
	}

	writeDivergenceFile(t, packageDir, "id: nf-missing\nsource: manual\nowner: numberformat\nstatus: accepted\nreason: accepted reference mismatch\nreview_after: 2026-11-01\nremoval_path: refresh the native reference\n")
	err := ValidateDivergences(packageDir)
	if !errors.Is(err, errUnknownDivergence) {
		t.Fatalf("ValidateDivergences() error = %v, want unknown divergence", err)
	}

	writeDivergenceFile(t, packageDir, "id: nf-basic\nsource: formatjs:wrong\nowner: numberformat\nstatus: accepted\nreason: accepted reference mismatch\nreview_after: 2026-11-01\nremoval_path: refresh the native reference\n")
	err = ValidateDivergences(packageDir)
	if !errors.Is(err, errDivergenceSourceMismatch) {
		t.Fatalf("ValidateDivergences() error = %v, want source mismatch", err)
	}
}

func TestValidateDivergencesRequiresDateTimeFormatNativeWitness(t *testing.T) {
	t.Parallel()

	packageDir := filepath.Join(t.TempDir(), "datetimeformat")
	writeCoverageFixtureFile(t, packageDir, "formatjs/range.json", `[
		{"id":"dtf-formatjs-range","source":"formatjs:packages/intl-datetimeformat/tests/format-range.test.ts","locale":"en","options":{},"input":{"start":"2021-01-10T00:00:00Z","end":"2021-01-20T00:00:00Z"},"expectedRange":"Jan 10 - Jan 20","expectedRangeParts":[{"type":"month","value":"Jan","source":"startRange"}]}
	]`)
	writeCoverageFixtureFile(t, packageDir, "node-v26/range.json", `[
		{"id":"datetimeformat-node-v26-range","source":"node:v26.0.0:datetimeformat:p4-deep-contract","locale":"en","options":{},"input":{"start":"2021-01-10T00:00:00Z","end":"2021-01-20T00:00:00Z"},"expectedRange":"Jan 10 - Jan 20","expectedRangeParts":[{"type":"month","value":"Jan","source":"shared"}]}
	]`)
	writeCoverageFixtureFile(t, packageDir, "manual/range.json", `[
		{"id":"datetimeformat-manual-range","source":"manual","locale":"en","options":{},"input":{"start":"2021-01-10T00:00:00Z","end":"2021-01-20T00:00:00Z"},"expectedRange":"Jan 10 - Jan 20"}
	]`)

	divergence := func(nativeWitness string) string {
		lines := []string{
			"id: dtf-formatjs-range",
			"source: formatjs:packages/intl-datetimeformat/tests/format-range.test.ts",
			"owner: datetimeformat",
			"status: accepted",
			"reason: accepted DateTimeFormat range mismatch",
		}
		if nativeWitness != "" {
			lines = append(lines, "native_witness: "+nativeWitness)
		}
		lines = append(lines,
			"review_after: 2026-11-01",
			"removal_path: refresh the native reference",
			"",
		)
		return strings.Join(lines, "\n")
	}

	tests := []struct {
		name          string
		nativeWitness string
		want          error
	}{
		{name: "missing native witness", want: errMissingDivergenceWitness},
		{name: "unknown native witness", nativeWitness: "datetimeformat-node-v26-missing", want: errUnknownDivergenceWitness},
		{name: "native witness must come from node", nativeWitness: "datetimeformat-manual-range", want: errInvalidDivergenceWitness},
		{name: "native witness must have an observable expectation", nativeWitness: "datetimeformat-node-v26-empty", want: errInvalidFixtureShape},
		{name: "valid native witness", nativeWitness: "datetimeformat-node-v26-range"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.nativeWitness == "datetimeformat-node-v26-empty" {
				writeCoverageFixtureFile(t, packageDir, "node-v26/no-expectation.json", `[
					{"id":"datetimeformat-node-v26-empty","source":"node:v26.0.0:datetimeformat:p4-deep-contract","locale":"en","options":{},"input":{"start":"2021-01-10T00:00:00Z","end":"2021-01-20T00:00:00Z"}}
				]`)
				t.Cleanup(func() {
					if err := os.Remove(filepath.Join(conformanceFixturesPath(packageDir), "node-v26", "no-expectation.json")); err != nil {
						t.Fatal(err)
					}
				})
			}
			writeDivergenceFile(t, packageDir, divergence(tc.nativeWitness))

			err := ValidateDivergences(packageDir)
			if !errors.Is(err, tc.want) {
				t.Fatalf("ValidateDivergences() error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestValidateFixtureRootsRejectsDuplicateIDsAcrossRoots(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	localeDir := filepath.Join(root, "locale")
	numberDir := filepath.Join(root, "numberformat")
	writeConformanceFixtureFile(t, localeDir, `[
		{"id":"shared-id","source":"manual","locale":"en-US","options":{},"input":"en-US","expected":"en-US"}
	]`)
	writeConformanceFixtureFile(t, numberDir, `[
		{"id":"shared-id","source":"manual","locale":"en-US","options":{},"input":1,"expected":"1"}
	]`)

	err := ValidateFixtureRoots([]string{localeDir, numberDir})
	if !errors.Is(err, errDuplicateFixtureID) {
		t.Fatalf("ValidateFixtureRoots() error = %v, want duplicate fixture id", err)
	}
}

func TestValidateFixtureRootsAcceptsDistinctIDs(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	first := filepath.Join(root, "first")
	second := filepath.Join(root, "second")
	writeConformanceFixtureFile(t, first, `[
		{"id":"first-id","source":"manual","locale":"en-US","options":{},"input":1,"expected":"1"}
	]`)
	writeConformanceFixtureFile(t, second, `[
		{"id":"second-id","source":"manual","locale":"en-US","options":{},"input":2,"expected":"2"}
	]`)

	if err := ValidateFixtureRoots([]string{first, second}); err != nil {
		t.Fatalf("ValidateFixtureRoots() error = %v, want nil", err)
	}
}

func writeConformanceFixtureFile(t *testing.T, packageDir, data string) {
	t.Helper()

	writeCoverageFixtureFile(t, packageDir, "manual/basic.json", data)
}

func writeCoverageFixtureFile(t *testing.T, packageDir, rel, data string) {
	t.Helper()

	path := filepath.Join(packageDir, "testdata", "conformance", rel)
	writeConformanceTestFile(t, path, data)
}

func writeDivergenceFile(t *testing.T, packageDir, data string) {
	t.Helper()

	path := filepath.Join(packageDir, "testdata", "divergences.md")
	writeDivergenceFileAt(t, path, data)
}

func writeDivergenceFileAt(t *testing.T, path, data string) {
	t.Helper()

	writeConformanceTestFile(t, path, data)
}

func writeConformanceTestFile(t *testing.T, path, data string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o666); err != nil {
		t.Fatal(err)
	}
}

func TestDateTimeNodeWitnessReferences(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"self", "mutual", "native only", "node as manual"} {
		t.Run(mode, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "datetimeformat")
			writeCoverageFixtureFile(t, root, "node-v26/test.json", `[
 {"id":"datetimeformat-node-v26-a","source":"node:v26.0.0:datetimeformat","locale":"en","options":{},"input":"2020-01-01T00:00:00Z","expected":"Jan 1"},
 {"id":"datetimeformat-node-v26-b","source":"node:v26.0.0:datetimeformat","locale":"en","options":{},"input":"2020-01-01T00:00:00Z","expected":"1 Jan","expectedParts":[{"type":"day","value":"1"},{"type":"literal","value":" "},{"type":"month","value":"Jan"}]}]`)
			entry := func(id, witness string) string {
				return "id: " + id + "\nsource: node:v26.0.0:datetimeformat\nowner: datetimeformat\nstatus: accepted\nreason: test\nadopted_fixture: " + witness + "\nreview_after: 2999-01-01\nremoval_path: test\n"
			}
			ledger := entry("datetimeformat-node-v26-a", "datetimeformat-node-v26-b")
			want := errInvalidDivergenceWitness
			switch mode {
			case "native only":
				ledger = strings.Replace(ledger, "adopted_fixture:", "native_witness:", 1)
				want = errMissingDivergenceWitness
			case "self":
				ledger = entry("datetimeformat-node-v26-a", "datetimeformat-node-v26-a")
			case "mutual":
				ledger += entry("datetimeformat-node-v26-b", "datetimeformat-node-v26-a")
			}
			writeDivergenceFile(t, root, ledger)
			err := ValidateDivergences(root)
			if !errors.Is(err, want) {
				t.Fatalf("%s witness: %v, want %v", mode, err, want)
			}
			if (mode == "self" || mode == "mutual") && !strings.Contains(err.Error(), "is skipped") {
				t.Fatalf("expected skipped witness error, got %v", err)
			}
		})
	}
}

func TestNumberFormatAdoptedFixture(t *testing.T) {
	root := filepath.Join(t.TempDir(), "numberformat")
	writeCoverageFixtureFile(t, root, "formatjs/original.json", `[
		{"id":"original","source":"formatjs:numberformat","locale":"en","options":{"style":"decimal","notation":"compact"},"input":10000000000000000,"expected":"10000T"}
	]`)
	const ledger = `id: original
source: formatjs:numberformat
owner: numberformat
status: accepted
reason: grouping
review_after: 2999-01-01
removal_path: refresh reference
`
	t.Chdir(root)
	writeDivergenceFile(t, ".", ledger)
	if err := ValidateDivergences("."); !errors.Is(err, errMissingDivergenceWitness) {
		t.Fatalf("missing adoption = %v", err)
	}

	const adoption = ledger + "adopted_fixture: replacement\n"
	writeDivergenceFile(t, ".", adoption)
	check := func(want error) {
		t.Helper()

		err := ValidateDivergences(".")
		if !errors.Is(err, want) || err != nil && (!strings.Contains(err.Error(), "original") || !strings.Contains(err.Error(), "replacement")) {
			t.Fatalf("ValidateDivergences() = %v, want %v with both IDs", err, want)
		}
	}
	check(errUnknownDivergenceWitness)

	const valid = `[{"id":"replacement","source":"manual","locale":"en","options":{"notation":"compact","style":"decimal"},
		"input":10000000000000000,"expected":"10,000T","expectedParts":[{"type":"integer","value":"10"}],"expectedResolvedOptions":{"locale":"en"}}]`
	for _, tc := range []struct{ from, to string }{
		{`"locale":"en"`, `"locale":"fr"`},
		{`"style":"decimal"`, `"style":"percent"`},
		{`10000000000000000`, `"10000000000000000"`},
		{`10000000000000000`, `10000000000000001`},
		{`"expected":"10,000T"`, `"expected":"10000T"`},
		{`"expected":"10,000T",`, ``},
		{`"expectedParts":[{"type":"integer","value":"10"}],`, ``},
		{`,"expectedResolvedOptions":{"locale":"en"}`, ``},
	} {
		writeCoverageFixtureFile(t, ".", "manual/adopted.json", strings.Replace(valid, tc.from, tc.to, 1))
		check(errInvalidDivergenceWitness)
	}
	writeCoverageFixtureFile(t, ".", "manual/adopted.json", valid)
	check(nil)
	writeDivergenceFile(t, ".", adoption+strings.NewReplacer("original", "replacement", "formatjs:numberformat", "manual").Replace(ledger))
	check(errInvalidDivergenceWitness)
}

func TestDateTimeWitnessMustCoverOriginalRange(t *testing.T) {
	t.Parallel()

	root := filepath.Join(t.TempDir(), "datetimeformat")
	writeCoverageFixtureFile(t, root, "formatjs/range.json", `[
		{"id":"original","source":"formatjs:date","locale":"en","options":{},"input":{"start":"2021-01-10T00:00:00Z","end":"2021-01-20T00:00:00Z"},"expectedRange":"Jan 10 - Jan 20"}
	]`)
	writeCoverageFixtureFile(t, root, "node-v26/errors.json", `[
		{"id":"datetimeformat-node-v26-bad-calendar","source":"node:v26.0.0:datetimeformat:errors","locale":"en","options":{"calendar":"bad!"},"input":"2021-01-10T00:00:00Z","errorCode":"invalid_option"}
	]`)
	const ledger = `id: original
source: formatjs:date
owner: datetimeformat
status: accepted
reason: spacing
review_after: 2999-01-01
removal_path: refresh reference
native_witness: `
	writeDivergenceFile(t, root, ledger+"datetimeformat-node-v26-bad-calendar")
	if err := ValidateDivergences(root); !errors.Is(err, errInvalidDivergenceWitness) ||
		!strings.Contains(err.Error(), "original") || !strings.Contains(err.Error(), "datetimeformat-node-v26-bad-calendar") {
		t.Errorf("error fixture as range witness = %v", err)
	}

	writeDivergenceFile(t, root, ledger+"datetimeformat-node-v26-replacement")
	const valid = `[{"id":"datetimeformat-node-v26-replacement","source":"node:v26.0.0:datetimeformat","locale":"en","options":{"timeZone":"UTC"},
		"input":{"end":"2021-01-20T00:00:00Z","start":"2021-01-10T00:00:00Z"},"expectedRange":"Jan 10 – Jan 20",
		"expectedRangeParts":[{"type":"month","value":"Jan","source":"shared"}]}]`
	for _, data := range []string{
		strings.NewReplacer("01-10", "01-20", "01-20", "01-10").Replace(valid),
		strings.Replace(valid, "UTC", "Europe/Paris", 1),
		strings.Replace(valid, "UTC", "EST", 1),
		strings.Replace(valid, "Jan 10 – Jan 20", "Jan 10 - Jan 20", 1),
		strings.Replace(valid, `[{"type":"month","value":"Jan","source":"shared"}]`, `[]`, 1),
	} {
		writeCoverageFixtureFile(t, root, "node-v26/range.json", data)
		if err := ValidateDivergences(root); !errors.Is(err, errInvalidDivergenceWitness) {
			t.Errorf("invalid range witness %s = %v", data, err)
		}
	}
	writeCoverageFixtureFile(t, root, "node-v26/range.json", valid)
	if err := ValidateDivergences(root); err != nil {
		t.Fatalf("range witness with explicit UTC = %v", err)
	}
	writeDivergenceFile(t, root, strings.Replace(ledger, "owner: datetimeformat", "owner: other", 1)+"datetimeformat-node-v26-replacement")
	if err := ValidateDivergences(root); err == nil || !strings.Contains(err.Error(), "owner") {
		t.Fatalf("mismatched owner = %v", err)
	}
}

func TestRelativeTimeDivergenceRequiresDifferentObservations(t *testing.T) {
	t.Parallel()

	root := filepath.Join(t.TempDir(), "relativetimeformat")
	writeDivergenceFile(t, root, `id: test-node-v26-original
source: node:v26.15.0:relativetimeformat
owner: relativetimeformat
status: accepted
reason: unit attribution
adopted_fixture: adopted
review_after: 2999-01-01
removal_path: resolve when observations agree
`)
	writeCoverageFixtureFile(t, root, "node-v26/day.json", `[{"id":"test-node-v26-original","source":"node:v26.15.0:relativetimeformat",
		"locale":"en","options":{},"input":{"value":1,"unit":"day"},"expected":"in 1 day",
		"expectedParts":[{"type":"literal","value":"in "},{"type":"integer","value":"1","unit":"day"},{"type":"literal","value":" day"}],
		"expectedResolvedOptions":{"locale":"en","numeric":"always"}}]`)
	const adopted = `[{"id":"adopted","source":"manual","locale":"en","options":{},"input":{"value":1,"unit":"day"},"expected":"in 1 day",
		"expectedParts":[{"type":"literal","value":"in "},{"type":"integer","value":"1","unit":"day"},{"type":"literal","value":" day"}],
		"expectedResolvedOptions":{"numeric":"always","locale":"en"}}]`
	for _, data := range []string{
		strings.Replace(adopted, `"value":"1","unit":"day"`, `"value":"1"`, 1),
		strings.Replace(adopted, "always", "auto", 1),
	} {
		writeCoverageFixtureFile(t, root, "manual/day.json", data)
		if err := ValidateDivergences(root); err != nil {
			t.Fatalf("distinct observations: %v", err)
		}
	}
	writeCoverageFixtureFile(t, root, "manual/day.json", adopted)
	if err := ValidateDivergences(root); !errors.Is(err, errInvalidDivergenceWitness) || !strings.Contains(err.Error(), "resolved") {
		t.Fatalf("matching observations = %v, want guidance to resolve the divergence", err)
	}
}

func TestListFormatAdoptedFixture(t *testing.T) {
	t.Parallel()

	root := filepath.Join(t.TempDir(), "listformat")
	const ledger = `id: test-node-v26-original
source: node:v26.15.0:listformat
owner: listformat
status: accepted
reason: preserve empty elements
review_after: 2999-01-01
removal_path: replay
`
	writeCoverageFixtureFile(t, root, "node-v26/list.json", `[{"id":"test-node-v26-original","source":"node:v26.15.0:listformat","locale":"en","options":{},"input":[""],"expected":"","expectedParts":[]}]`)
	check := func(want error) {
		t.Helper()
		if err := ValidateDivergences(root); !errors.Is(err, want) {
			t.Errorf("ValidateDivergences = %v, want %v", err, want)
		}
	}
	writeDivergenceFile(t, root, ledger)
	check(errMissingDivergenceWitness)
	writeDivergenceFile(t, root, ledger+"adopted_fixture: adopted\n")
	check(errUnknownDivergenceWitness)
	const adopted = `[{"id":"adopted","source":"manual","locale":"en","options":{},"input":[""],"expected":"","expectedParts":[{"type":"element","value":""}]}]`
	for _, invalid := range []string{
		strings.Replace(adopted, `[""]`, `["x"]`, 1),
		strings.Replace(adopted, `[{"type":"element","value":""}]`, `[]`, 1),
		strings.Replace(adopted, `,"expectedParts":[{"type":"element","value":""}]`, "", 1),
	} {
		writeCoverageFixtureFile(t, root, "manual/list.json", invalid)
		check(errInvalidDivergenceWitness)
	}
	writeCoverageFixtureFile(t, root, "manual/list.json", adopted)
	check(nil)

	// An empty list has a present but empty array of parts.
	writeCoverageFixtureFile(t, root, "node-v26/list.json", `[{"id":"test-node-v26-original","source":"node:v26.15.0:listformat","locale":"en","options":{},"input":[],"expected":"unexpected"}]`)
	writeCoverageFixtureFile(t, root, "manual/list.json", `[{"id":"adopted","source":"manual","locale":"en","options":{},"input":[],"expected":"","expectedParts":[]}]`)
	check(nil)
}

func TestDisplayNamesDivergenceRequiresNameAndPresence(t *testing.T) {
	t.Parallel()

	root := filepath.Join(t.TempDir(), "displaynames")
	writeDivergenceFile(t, root, `id: test-node-v26-original
source: node:v26.15.0:displaynames
owner: displaynames
status: accepted
reason: empty name
adopted_fixture: adopted
review_after: 2999-01-01
removal_path: replay
`)
	const lookup = `"locale":"en","feature":"of","options":{"type":"language","fallback":"none"},"input":"zz"`
	writeCoverageFixtureFile(t, root, "node-v26/name.json", `[{"id":"test-node-v26-original","source":"node:v26.15.0:displaynames",`+lookup+`,"expected":"","expectedOk":false}]`)
	const prefix = `[{"id":"adopted","source":"manual",` + lookup
	for _, result := range []string{`"expected":"name"`, `"expectedOk":true`, `"expected":"","expectedOk":false`} {
		writeCoverageFixtureFile(t, root, "manual/name.json", prefix+","+result+"}]")
		if err := ValidateDivergences(root); !errors.Is(err, errInvalidDivergenceWitness) {
			t.Errorf("incomplete or identical result %s = %v", result, err)
		}
	}
	// A present empty name differs from an absent name.
	writeCoverageFixtureFile(t, root, "manual/name.json", prefix+`,"expected":"","expectedOk":true}]`)
	if err := ValidateDivergences(root); err != nil {
		t.Fatal(err)
	}
}

func TestPluralRangeWitness(t *testing.T) {
	t.Parallel()
	root := filepath.Join(t.TempDir(), "pluralrules")
	const fields = `"locale":"en","feature":"selectRange","options":{},"input":{"start":-1,"end":1}`
	writeCoverageFixtureFile(t, root, "node-v26/range.json", `[{"id":"test-node-v26-range","source":"node:v26.15.0:pluralrules",`+fields+`,"expected":"other"}]`)
	writeDivergenceFile(t, root, `id: test-node-v26-range
source: node:v26.15.0:pluralrules
owner: pluralrules
status: accepted
reason: difference
adopted_fixture: adopted
review_after: 2999-01-01
removal_path: replay
`)
	const manual = `[{"id":"adopted","source":"manual",` + fields + `,"expected":"one"}]`
	for _, invalid := range []string{
		strings.Replace(manual, `"one"`, `"other"`, 1),
		strings.Replace(manual, `"end":1`, `"end":2`, 1),
		strings.Replace(manual, "selectRange", "select", 1),
	} {
		writeCoverageFixtureFile(t, root, "manual/range.json", invalid)
		if err := ValidateDivergences(root); !errors.Is(err, errInvalidDivergenceWitness) {
			t.Errorf("invalid range witness %s: %v", invalid, err)
		}
	}
	writeCoverageFixtureFile(t, root, "manual/range.json", manual)
	if err := ValidateDivergences(root); err != nil {
		t.Fatal(err)
	}
}

func TestTextDivergenceRequiresIndependentResult(t *testing.T) {
	t.Parallel()
	for _, owner := range []string{"locale", "pluralrules", "displaynames"} {
		root := filepath.Join(t.TempDir(), owner)
		writeCoverageFixtureFile(t, root, "node-v26/text.json", `[{"id":"test-node-v26-original","source":"node:v26.15.0:`+owner+`","locale":"en","feature":"canonicalize","options":{},"input":"sgn-NO","expected":"nsl"}]`)
		writeDivergenceFile(t, root, "id: test-node-v26-original\nsource: node:v26.15.0:"+owner+"\nowner: "+owner+"\nstatus: accepted\nreason: difference\nadopted_fixture: adopted\nreview_after: 2999-01-01\nremoval_path: replay\n")
		if err := ValidateDivergences(root); err == nil {
			t.Errorf("%s skipped without an adopted result", owner)
		}
		if owner == "locale" {
			writeCoverageFixtureFile(t, root, "manual/text.json", `[{"id":"adopted","source":"manual","locale":"en","feature":"canonicalize","options":{},"input":"sgn-NO","expected":"nsi"}]`)
			if err := ValidateDivergences(root); err != nil {
				t.Errorf("text adoption = %v", err)
			}
		}
	}
}
