package cldr

import (
	"encoding/json/v2"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/agentable/go-intl/internal/localeid"
)

// IdentityAliases contains CLDR replacements for Unicode language identifiers.
type IdentityAliases map[string]map[string]string

func loadIdentityAliases(root string) (IdentityAliases, error) {
	path := filepath.Join(root, "cldr-core", "supplemental", "aliases.json")
	raw, err := readRequiredFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Supplemental struct {
			Metadata struct {
				Alias map[string]map[string]struct {
					Replacement string `json:"_replacement"`
				} `json:"alias"`
			} `json:"metadata"`
		} `json:"supplemental"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	result := IdentityAliases{}
	for _, kind := range []string{"languageAlias", "scriptAlias", "territoryAlias", "variantAlias", "subdivisionAlias"} {
		rows := doc.Supplemental.Metadata.Alias[kind]
		if len(rows) == 0 {
			return nil, fmt.Errorf("%s: missing %s", path, kind)
		}
		result[kind] = map[string]string{}
		for from, row := range rows {
			targets := strings.Fields(row.Replacement)
			if len(targets) == 0 || strings.Join(targets, " ") != row.Replacement {
				return nil, fmt.Errorf("%s: malformed replacement for %s %s", path, kind, from)
			}
			// The runtime uses the first subdivision once. A second lookup
			// must leave the resulting Unicode extension unchanged.
			if kind == "subdivisionAlias" {
				target := strings.ToLower(targets[0])
				if len(target) == 2 {
					target += "zzzz"
				}
				if _, valid := localeid.UnicodeSubdivisionRegion(target); !valid {
					return nil, fmt.Errorf("%s: invalid subdivision replacement %s for %s", path, target, from)
				}
				targets = []string{target}
			}
			for _, target := range targets {
				switch kind {
				case "scriptAlias":
					if script, ok := localeid.CanonicalUnicodeScriptSubtag(target); !ok || script != target || len(targets) != 1 {
						return nil, fmt.Errorf("%s: invalid script replacement %q for %s", path, row.Replacement, from)
					}
				case "territoryAlias":
					if region, ok := localeid.CanonicalUnicodeRegionSubtag(target); !ok || region != target {
						return nil, fmt.Errorf("%s: invalid territory replacement %q for %s", path, target, from)
					}
				}
				if _, chained := rows[target]; chained {
					return nil, fmt.Errorf("%s: chained %s %s -> %s", path, kind, from, target)
				}
			}
			result[kind][from] = row.Replacement
		}
	}
	return result, nil
}
