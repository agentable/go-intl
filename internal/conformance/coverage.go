package conformance

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

type coverageReport struct {
	Packages []packageCoverage
	Total    packageCoverage
}

type packageCoverage struct {
	Package     string
	Fixtures    int
	Sources     int
	Manual      int
	FormatJS    int
	Node        int
	Divergences int
}

func CoverageReport(packageRoots []string) (string, error) {
	report, err := buildCoverageReport(packageRoots)
	if err != nil {
		return "", err
	}
	return formatCoverageReport(report), nil
}

func buildCoverageReport(packageRoots []string) (coverageReport, error) {
	report := coverageReport{Packages: make([]packageCoverage, len(packageRoots))}
	for i, root := range packageRoots {
		coverage, err := buildPackageCoverage(root)
		if err != nil {
			return coverageReport{}, err
		}
		report.Packages[i] = coverage
		report.Total.add(coverage)
	}
	slices.SortFunc(report.Packages, func(a, b packageCoverage) int {
		return strings.Compare(a.Package, b.Package)
	})
	return report, nil
}

func formatCoverageReport(report coverageReport) string {
	var b strings.Builder
	fmt.Fprintf(
		&b,
		"conformance coverage: fixtures=%d sources=%d manual=%d formatjs=%d node=%d divergences=%d\n",
		report.Total.Fixtures,
		report.Total.Sources,
		report.Total.Manual,
		report.Total.FormatJS,
		report.Total.Node,
		report.Total.Divergences,
	)
	for _, coverage := range report.Packages {
		fmt.Fprintf(
			&b,
			"  %s: fixtures=%d sources=%d manual=%d formatjs=%d node=%d divergences=%d\n",
			coverage.Package,
			coverage.Fixtures,
			coverage.Sources,
			coverage.Manual,
			coverage.FormatJS,
			coverage.Node,
			coverage.Divergences,
		)
	}
	return b.String()
}

func buildPackageCoverage(root string) (packageCoverage, error) {
	fixtures, err := LoadFixtures(root)
	if err != nil {
		return packageCoverage{}, err
	}
	coverage := packageCoverage{Package: filepath.Base(filepath.Clean(root)), Fixtures: len(fixtures)}
	sources := make(map[string]struct{}, len(fixtures))
	for _, fixture := range fixtures {
		sources[fixture.Source] = struct{}{}
		switch fixtureSourceKindOf(fixture.Source) {
		case fixtureSourceUnknown:
		case fixtureSourceManual:
			coverage.Manual++
		case fixtureSourceFormatJS:
			coverage.FormatJS++
		case fixtureSourceNode:
			coverage.Node++
		}
	}
	coverage.Sources = len(sources)
	divergences, err := loadDivergenceIDs(divergenceLedgerPath(root))
	if err != nil {
		return packageCoverage{}, err
	}
	coverage.Divergences = len(divergences)
	return coverage, nil
}

func (p *packageCoverage) add(other packageCoverage) {
	p.Fixtures += other.Fixtures
	p.Sources += other.Sources
	p.Manual += other.Manual
	p.FormatJS += other.FormatJS
	p.Node += other.Node
	p.Divergences += other.Divergences
}
