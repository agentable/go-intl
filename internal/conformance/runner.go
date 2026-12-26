package conformance

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func RunFixtures(t *testing.T, root string, run func(testing.TB, Fixture)) {
	t.Helper()

	suite, err := loadRunSuite(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, fixture := range suite.fixtures {
		t.Run(fixture.ID, func(t *testing.T) {
			t.Parallel()
			if reason, ok := suite.skipReasons[fixture.ID]; ok {
				t.Skipf("skipping %s: %s", fixture.ID, reason)
			}
			run(t, fixture)
		})
	}
}

// RunSuiteInProcess loads and validates a fixture suite under root and executes
// each non-skipped fixture in-process via a recording testing.TB, returning
// whether any fixture or ledger check failed along with captured diagnostics.
func RunSuiteInProcess(t testing.TB, root string, run func(testing.TB, Fixture)) (bool, string) {
	t.Helper()

	suite, err := loadRunSuite(root)
	if err != nil {
		return true, err.Error()
	}
	var out strings.Builder
	failed := false
	for _, fixture := range suite.fixtures {
		if _, ok := suite.skipReasons[fixture.ID]; ok {
			continue
		}
		rec := &recordingTB{TB: t}
		var wg sync.WaitGroup
		wg.Go(func() {
			run(rec, fixture)
		})
		wg.Wait()
		if rec.failed {
			failed = true
		}
		if rec.buf.Len() > 0 {
			out.WriteString(rec.buf.String())
		}
	}
	return failed, out.String()
}

type recordingTB struct {
	testing.TB
	mu     sync.Mutex
	failed bool
	buf    strings.Builder
}

func (r *recordingTB) Helper() {}

func (r *recordingTB) Fail() {
	r.mu.Lock()
	r.failed = true
	r.mu.Unlock()
}

func (r *recordingTB) Failed() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.failed
}

func (r *recordingTB) FailNow() {
	r.Fail()
	runtime.Goexit()
}

func (r *recordingTB) Log(args ...any) {
	r.mu.Lock()
	_, _ = fmt.Fprintln(&r.buf, args...)
	r.mu.Unlock()
}

func (r *recordingTB) Logf(format string, args ...any) {
	r.mu.Lock()
	fmt.Fprintf(&r.buf, format, args...)
	r.buf.WriteByte('\n')
	r.mu.Unlock()
}

func (r *recordingTB) Error(args ...any) {
	r.Log(args...)
	r.Fail()
}

func (r *recordingTB) Errorf(format string, args ...any) {
	r.Logf(format, args...)
	r.Fail()
}

func (r *recordingTB) Fatal(args ...any) {
	r.Log(args...)
	r.FailNow()
}

func (r *recordingTB) Fatalf(format string, args ...any) {
	r.Logf(format, args...)
	r.FailNow()
}

type runSuite struct {
	fixtures    []Fixture
	skipReasons map[string]string
}

func loadRunSuite(root string) (runSuite, error) {
	if err := validatePackageRoot(root); err != nil {
		return runSuite{}, err
	}
	fixtures, err := LoadFixtures(root)
	if err != nil {
		return runSuite{}, err
	}
	divergences, err := loadActiveDivergences(divergenceLedgerPath(root))
	if err != nil {
		return runSuite{}, err
	}
	if err := validateDivergenceEntries(divergenceLedgerPath(root), fixtures, divergences); err != nil {
		return runSuite{}, err
	}
	reasons := make(map[string]string, len(divergences))
	for id := range divergences {
		reasons[id] = "divergence listed in " + divergenceLedgerRelativePath()
	}
	index := fixturesByID(fixtures)
	for _, divergence := range divergences {
		if err := validateDivergenceNativeWitness(divergenceLedgerPath(root), divergence, index, reasons); err != nil {
			return runSuite{}, err
		}
	}
	return runSuite{fixtures: fixtures, skipReasons: reasons}, nil
}
