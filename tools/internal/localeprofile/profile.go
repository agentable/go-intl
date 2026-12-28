// Package localeprofile owns the tools/locale-profile.json contract shared by
// CLDR-backed generators.
package localeprofile

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	"github.com/agentable/go-intl/internal/localeid"
)

// Profile is the maintained record for generated CLDR coverage.
// CLDR-backed surfaces derive payloads from this shared locale list; surfaces
// backed by another runtime engine keep their supported-locale sets separate.
type Profile struct {
	Locales []string `json:"locales"`
}

// Read loads and normalizes a tools/locale-profile.json file.
func Read(path string) (Profile, error) {
	raw, err := os.ReadFile(path) // #nosec G304 -- profile path is a maintainer-supplied generator input.
	if err != nil {
		return Profile{}, fmt.Errorf("read locale profile %s: %w", path, err)
	}
	var profile Profile
	if err := unmarshalProfile(raw, &profile); err != nil {
		return Profile{}, fmt.Errorf("parse locale profile %s: %w", path, err)
	}
	if err := profile.Normalize(); err != nil {
		return Profile{}, fmt.Errorf("invalid locale profile %s: %w", path, err)
	}
	return profile, nil
}

func unmarshalProfile(raw []byte, profile *Profile) error {
	err := json.Unmarshal(raw, profile, json.RejectUnknownMembers(true))
	if err == nil {
		return nil
	}
	if errors.Is(err, json.ErrUnknownName) {
		if semantic, ok := errors.AsType[*json.SemanticError](err); ok {
			name := strings.TrimPrefix(string(semantic.JSONPointer), "/")
			return fmt.Errorf("unknown field %q: %w", name, err)
		}
	}
	if _, ok := errors.AsType[*jsontext.SyntacticError](err); ok && strings.Contains(err.Error(), "after top-level value") {
		return fmt.Errorf("multiple JSON values: %w", err)
	}
	return err
}

// Normalize canonicalizes language IDs, removes sentinel entries and sorts the
// result. Only identical input strings may share a canonical identity.
func (p *Profile) Normalize() error {
	originals := make(map[string]string, len(p.Locales))
	for _, raw := range p.Locales {
		if raw == "" {
			continue
		}
		tag, err := localeid.ParseLanguageID(raw, cldrlocale.MaximizeSubtags)
		if err != nil {
			return fmt.Errorf("locale %q: %w", raw, err)
		}
		id := tag.String()
		if id == "und" {
			continue
		}
		if prev, ok := originals[id]; ok && prev != raw {
			return fmt.Errorf("locales %q and %q share canonical identity %q", prev, raw, id)
		}
		originals[id] = raw
	}
	if len(originals) == 0 {
		return fmt.Errorf("locales is empty")
	}
	p.Locales = slices.Sorted(maps.Keys(originals))
	return nil
}
