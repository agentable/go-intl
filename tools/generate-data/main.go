package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json/v2"
	"flag"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	"github.com/agentable/go-intl/tools/internal/generateddata"
)

func main() {
	root := flag.String("root", ".", "repository root")
	flag.Parse()
	if err := run(context.Background(), *root); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, root string) error {
	root, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	// Go resolves -C before matching absolute overlay paths.
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(root, ".tmp"), 0o750); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(filepath.Join(root, ".tmp"), "generated-")
	if err != nil {
		return err
	}
	if err := generate(ctx, root, stage, filepath.Join(root, "tools", "gen-cldr", ".cldr-json", "node_modules", "cldr-core", "supplemental", "plurals.json")); err != nil {
		return fmt.Errorf("generation failed; working tree unchanged; candidate retained at %s: %w", stage, err)
	}
	if err := install(filepath.Join(root, "internal"), filepath.Join(stage, "internal")); err != nil {
		return fmt.Errorf("installation failed (may be partial); candidate retained at %s: %w", stage, err)
	}
	return os.RemoveAll(stage)
}

// generate writes only to the candidate tree. The unified generator validates its inputs.
func generate(ctx context.Context, root, stage, plurals string) error {
	toolsDir := filepath.Join(root, "tools")
	cldr := filepath.Join(toolsDir, "gen-cldr")
	args := []string{
		"./gen-cldr",
		"-cldr-dir", filepath.Join(cldr, ".cldr-json", "node_modules"),
		"-out", filepath.Join(stage, "internal", "cldr"),
		"-version-file", filepath.Join(root, "internal", "cldr", "VERSION"),
		"-profile", filepath.Join(toolsDir, "locale-profile.json"),
		"-localeid-out", filepath.Join(stage, "internal", "localeid", "unicode_alias_data.go"),
		"-localematcher-out", filepath.Join(stage, "internal", "localematcher", "profile_data.go"),
		"-tzdata-lock", filepath.Join(cldr, "tzdata.json"),
		"-timezone-out", filepath.Join(stage, "internal", "tz", "registry", "registry_data.go"),
		"-plural-out", filepath.Join(stage, "internal", "cldr", "plural"),
		"-plurals-file", plurals,
	}
	invoke := func(flags ...string) error {
		// Arguments are repository-owned generator commands; no shell is used.
		cmd := exec.CommandContext(ctx, "go", slices.Concat([]string{"-C", toolsDir, "run"}, flags, args)...) // #nosec G204
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("gen-cldr: %w", err)
		}
		return nil
	}
	if err := invoke(); err != nil {
		return err
	}
	// Profile normalization uses compiled aliases and likely subtags. If they
	// changed, build the generator against the candidate before installing it.
	overlay, err := identityOverlay(root, stage)
	if err != nil || overlay == "" {
		return err
	}
	return invoke("-overlay", overlay)
}

func identityOverlay(root, stage string) (string, error) {
	replace := map[string]string{}
	for _, path := range []string{"internal/localeid/unicode_alias_data.go", "internal/cldr/locale/data.go", "internal/cldr/locale/data.bin"} {
		current, candidate := filepath.Join(root, path), filepath.Join(stage, path)
		old, err := os.ReadFile(current) // #nosec G304 -- fixed repository paths.
		if err != nil {
			return "", err
		}
		fresh, err := os.ReadFile(candidate) // #nosec G304 -- fixed candidate paths.
		if err != nil {
			return "", err
		}
		if !bytes.Equal(old, fresh) {
			replace[current] = candidate
		}
	}
	if len(replace) == 0 {
		return "", nil
	}
	data, err := json.Marshal(map[string]map[string]string{"Replace": replace})
	if err != nil {
		return "", err
	}
	path := filepath.Join(stage, "overlay.json")
	return path, os.WriteFile(path, data, 0o600)
}

func install(target, candidate string) error {
	current, err := generateddata.Read(target)
	if err != nil {
		return err
	}
	fresh, err := generateddata.Read(candidate)
	if err != nil {
		return err
	}
	if len(fresh) == 0 {
		return fmt.Errorf("empty candidate %s", candidate)
	}
	dir, err := os.OpenRoot(target)
	if err != nil {
		return err
	}
	defer func() { _ = dir.Close() }()
	// Check the entire destination set before replacing anything handwritten.
	for path := range fresh {
		if _, owned := current[path]; owned {
			continue
		}
		if _, err := dir.Lstat(path); err == nil {
			return fmt.Errorf("refuse to replace handwritten file %s", path)
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	for _, path := range slices.Sorted(maps.Keys(fresh)) {
		if err := dir.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			return fmt.Errorf("mkdir %s: %w", path, err)
		}
		if err := replaceGeneratedFile(dir, path, fresh[path]); err != nil {
			return fmt.Errorf("install %s: %w", path, err)
		}
	}
	for _, path := range slices.Sorted(maps.Keys(current)) {
		if _, ok := fresh[path]; !ok {
			if err := dir.Remove(path); err != nil {
				return fmt.Errorf("remove obsolete %s: %w", path, err)
			}
		}
	}
	return nil
}

// Replace the directory entry so a hard-linked backup keeps its original bytes.
func replaceGeneratedFile(dir *os.Root, path string, data []byte) error {
	tmp := path + ".tmp-" + rand.Text()
	file, err := dir.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = dir.Rename(tmp, path)
	}
	if err != nil {
		_ = dir.Remove(tmp)
	}
	return err
}
