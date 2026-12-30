package main

import (
	"context"
	"crypto/sha256"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/agentable/go-intl/tools/internal/localeprofile"
)

const outputDir = ".tmp/sizecheck"

var (
	errMissingDataVersion = errors.New("missing cldr/icu/tzdata pin")
)

type binaryCase struct {
	name   string
	source string
}

type result struct {
	name     string
	bytes    int64
	duration time.Duration
}

type dataProfile struct {
	CLDR        string
	ICU         string
	TZData      string
	LocaleCount int
	Cold        bool
	GoVersion   string
	GOOS        string
	FlagsDigest string
	GOARCH      string
}

func main() {
	os.Exit(runMain(os.Args[1:], os.Stdout, os.Stderr))
}

func runMain(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("sizecheck", flag.ContinueOnError)
	fs.SetOutput(stderr)
	cold := fs.Bool("cold", false, "use a fresh isolated Go build cache for each case")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		if _, err := fmt.Fprintf(stderr, "unknown argument %q\n", fs.Arg(0)); err != nil {
			return 1
		}
		return 2
	}
	if err := runWithDependencies(context.Background(), outputDir, runOptions{Root: ".", Cold: *cold}, defaultRunDependencies(stdout)); err != nil {
		if _, printErr := fmt.Fprintln(stderr, err); printErr != nil {
			return 1
		}
		return 1
	}
	return 0
}

type runOptions struct {
	Root string
	Cold bool
}

type runDependencies struct {
	cases  []binaryCase
	stdout io.Writer
}

func defaultRunDependencies(stdout io.Writer) runDependencies {
	return runDependencies{
		cases:  sizeCases(),
		stdout: stdout,
	}
}

func run(ctx context.Context, dir string, opts runOptions) error {
	return runWithDependencies(ctx, dir, opts, defaultRunDependencies(os.Stdout))
}

func runWithDependencies(ctx context.Context, dir string, opts runOptions, deps runDependencies) error {
	if deps.stdout == nil {
		deps.stdout = os.Stdout
	}
	if deps.cases == nil {
		deps.cases = sizeCases()
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	profile, err := readDataProfile(opts.Root)
	if err != nil {
		return err
	}
	profile.Cold = opts.Cold
	output, err := exec.CommandContext(ctx, "go", "env", "-json", "GOVERSION", "GOOS", "GOARCH", "GOFLAGS").Output()
	if err != nil {
		return fmt.Errorf("read Go build environment: %w", err)
	}
	var env struct{ GOVERSION, GOOS, GOARCH, GOFLAGS string }
	if err := json.Unmarshal(output, &env); err != nil {
		return fmt.Errorf("decode Go build environment: %w", err)
	}
	profile.GoVersion, profile.GOOS, profile.GOARCH = env.GOVERSION, env.GOOS, env.GOARCH
	if env.GOFLAGS != "" {
		// Linker flags may embed application-specific values.
		digest := sha256.Sum256([]byte(env.GOFLAGS))
		profile.FlagsDigest = fmt.Sprintf("%x", digest[:8])
	}
	caseDir := filepath.Join(dir, "cases")
	binDir := filepath.Join(dir, "bin")
	if err := os.MkdirAll(binDir, 0o750); err != nil {
		return err
	}

	results := make([]result, len(deps.cases))
	for i, tc := range deps.cases {
		pkgDir, err := writeCase(caseDir, tc)
		if err != nil {
			return err
		}
		result, err := buildCase(ctx, tc.name, pkgDir, filepath.Join(binDir, tc.name), opts.Cold)
		if err != nil {
			return err
		}
		results[i] = result
	}
	if _, err := fmt.Fprint(deps.stdout, formatResults(profile, results)); err != nil {
		return err
	}
	return nil
}

func writeCase(root string, tc binaryCase) (string, error) {
	dir := filepath.Join(root, tc.name)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", err
	}
	path := filepath.Join(dir, "main.go")
	if err := os.WriteFile(path, []byte(strings.TrimSpace(tc.source)+"\n"), 0o600); err != nil {
		return "", err
	}
	return dir, nil
}

func buildCase(ctx context.Context, name, pkgDir, out string, cold bool) (built result, err error) {
	cmd := exec.CommandContext(ctx, "go", "build", "-trimpath", "-o", out, "./"+filepath.ToSlash(pkgDir))
	if cold {
		cache, cacheErr := os.MkdirTemp("", "go-intl-sizecheck-*")
		if cacheErr != nil {
			return result{}, fmt.Errorf("create build cache for %s: %w", name, cacheErr)
		}
		defer func() {
			if cleanupErr := os.RemoveAll(cache); cleanupErr != nil {
				err = errors.Join(err, fmt.Errorf("remove build cache for %s: %w", name, cleanupErr))
			}
		}()
		cmd.Env = append(os.Environ(), "GOCACHE="+cache)
	}
	start := time.Now()
	output, err := cmd.CombinedOutput()
	if err != nil {
		return result{}, fmt.Errorf("build %s: %w\n%s", name, err, output)
	}
	info, err := os.Stat(out)
	if err != nil {
		return result{}, err
	}
	return result{name: name, bytes: info.Size(), duration: time.Since(start).Round(time.Millisecond)}, nil
}

func formatResults(profile dataProfile, results []result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "data-profile: locales=%d cldr=%s icu=%s tzdata=%s cold=%t\n", profile.LocaleCount, profile.CLDR, profile.ICU, profile.TZData, profile.Cold)
	cache := "inherited"
	if profile.Cold {
		cache = "isolated-per-case"
	}
	flags := profile.FlagsDigest
	if flags == "" {
		flags = "none"
	}
	fmt.Fprintf(&b, "build-environment: go=%s target=%s/%s cache=%s goflags=%s\n", profile.GoVersion, profile.GOOS, profile.GOARCH, cache, flags)
	var baseline int64
	for _, r := range results {
		if r.name == "empty" {
			baseline = r.bytes
			break
		}
	}
	fmt.Fprintf(&b, "%-22s %12s %12s %12s\n", "case", "bytes", "delta", "build")
	for _, r := range results {
		fmt.Fprintf(&b, "%-22s %12d %12d %12s\n", r.name, r.bytes, r.bytes-baseline, r.duration)
	}
	return b.String()
}

func readDataProfile(root string) (dataProfile, error) {
	version, err := readVersionFile(filepath.Join(root, "internal", "cldr", "VERSION"))
	if err != nil {
		return dataProfile{}, err
	}
	count, err := readLocaleProfileCount(filepath.Join(root, "tools", "locale-profile.json"))
	if err != nil {
		return dataProfile{}, err
	}
	version.LocaleCount = count
	return version, nil
}

func readVersionFile(path string) (dataProfile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return dataProfile{}, fmt.Errorf("read version file %s: %w", path, err)
	}
	var profile dataProfile
	for line := range strings.SplitSeq(string(data), "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		switch key {
		case "cldr":
			profile.CLDR = value
		case "icu":
			profile.ICU = value
		case "tzdata":
			profile.TZData = value
		}
	}
	if profile.CLDR == "" || profile.ICU == "" || profile.TZData == "" {
		return dataProfile{}, fmt.Errorf("read version file %s: %w", path, errMissingDataVersion)
	}
	return profile, nil
}

func readLocaleProfileCount(path string) (int, error) {
	profile, err := localeprofile.Read(path)
	if err != nil {
		return 0, err
	}
	return len(profile.Locales), nil
}

func sizeCases() []binaryCase {
	return []binaryCase{
		{
			name: "empty",
			source: `package main

func main() {}`,
		},
		{
			name: "cldr-available",
			source: `package main

import cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"

func main() {
	_ = cldrlocale.AvailableLocales()
}`,
		},
		{
			name: "root-intl",
			source: `package main

import intl "github.com/agentable/go-intl"

func main() {
	_ = intl.ErrInvalidOption
}`,
		},
		directFormatterCase("numberformat", "numberformat"),
		{
			name: "numberformat-units",
			source: `package main

import "github.com/agentable/go-intl/numberformat"

func main() {
	println(len(numberformat.SupportedUnits()))
}`,
		},
		{
			name: "numberformat-render",
			source: `package main

import "github.com/agentable/go-intl/numberformat"

func main() {
	f, err := numberformat.New("en", numberformat.Options{})
	if err != nil {
		panic(err)
	}
	println(f.FormatFloat(1234.5))
}`,
		},
		directFormatterCase("datetimeformat", "datetimeformat"),
		{
			name: "datetimeformat-timezones",
			source: `package main

import "github.com/agentable/go-intl/datetimeformat"

func main() {
	println(len(datetimeformat.SupportedTimeZones()))
}`,
		},
		directFormatterCase("pluralrules", "pluralrules"),
		directFormatterCase("listformat", "listformat"),
		directFormatterCase("relativetimeformat", "relativetimeformat"),
		directFormatterCase("durationformat", "durationformat"),
		{
			name: "displaynames",
			source: `package main

import "github.com/agentable/go-intl/displaynames"

func main() {
	_, _ = displaynames.New("en", displaynames.Language, displaynames.Options{})
}`,
		},
		{
			name: "all-formatters",
			source: `package main

import (
	"github.com/agentable/go-intl/datetimeformat"
	"github.com/agentable/go-intl/displaynames"
	"github.com/agentable/go-intl/durationformat"
	"github.com/agentable/go-intl/listformat"
	"github.com/agentable/go-intl/numberformat"
	"github.com/agentable/go-intl/pluralrules"
	"github.com/agentable/go-intl/relativetimeformat"
)

func main() {
	_, _ = numberformat.New("en", numberformat.Options{})
	_, _ = datetimeformat.New("en", datetimeformat.Options{})
	_, _ = pluralrules.New("en", pluralrules.Options{})
	_, _ = listformat.New("en", listformat.Options{})
	_, _ = relativetimeformat.New("en", relativetimeformat.Options{})
	_, _ = durationformat.New("en", durationformat.Options{})
	_, _ = displaynames.New("en", displaynames.Language, displaynames.Options{})
}`,
		},
	}
}

func directFormatterCase(name, pkg string) binaryCase {
	return binaryCase{
		name: name,
		source: fmt.Sprintf(`package main

import "github.com/agentable/go-intl/%s"

func main() {
	_, _ = %s.New("en", %s.Options{})
}`, pkg, pkg, pkg),
	}
}
