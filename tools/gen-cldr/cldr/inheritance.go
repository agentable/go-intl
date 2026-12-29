package cldr

import (
	"encoding/json/v2"
	"fmt"
	"path/filepath"
	"strings"
)

// localeParents holds ordinary CLDR parent overrides. An explicit parent
// of und ends inheritance even if a shorter tag has data.
type localeParents map[string]string

func (parents localeParents) next(tag string) string {
	parent, ok := parents[tag]
	if !ok {
		return parentLocale(tag)
	}
	if parent == undefinedLocale {
		return ""
	}
	return parent
}

func readLocaleParents(root string) (localeParents, error) {
	path := filepath.Join(root, "cldr-core", "supplemental", "parentLocales.json")
	raw, err := readRequiredFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Supplemental struct {
			ParentLocales struct {
				ParentLocale localeParents `json:"parentLocale"`
			} `json:"parentLocales"`
		} `json:"supplemental"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	parents := doc.Supplemental.ParentLocales.ParentLocale
	if len(parents) == 0 {
		return nil, fmt.Errorf("%s missing parentLocale map", path)
	}
	for child, parent := range parents {
		if child == "" || parent == "" {
			return nil, fmt.Errorf("%s invalid parent locale %q for %q", path, parent, child)
		}
		seen := make(map[string]bool)
		for tag := child; tag != ""; tag = parents.next(tag) {
			if seen[tag] {
				return nil, fmt.Errorf("%s parent locale cycle at %q", path, tag)
			}
			seen[tag] = true
		}
	}
	return parents, nil
}

// List and relative-time records are inherited as a whole. A missing explicit
// parent cannot be replaced by a shorter tag from a different branch.
func inheritedLocaleData[T ~map[string]V, V any](root string, locales []string, parents localeParents, read func(string, string) (T, error)) (map[string]T, error) {
	loaded := make(map[string]T)
	lookup := func(tag string) (T, error) {
		if data, ok := loaded[tag]; ok {
			return data, nil
		}
		data, err := read(root, tag)
		if err == nil {
			loaded[tag] = data
		}
		return data, err
	}
	out := make(map[string]T, len(locales))
	for _, locale := range locales {
		for tag := locale; tag != "" && tag != undefinedLocale; tag = parentLocale(tag) {
			data, err := lookup(tag)
			if err != nil {
				return nil, err
			}
			if len(data) == 0 {
				parent, explicit := parents[tag]
				if !explicit {
					continue
				}
				// Load an unlisted parent without advertising it as a locale.
				if parent != undefinedLocale {
					data, err = lookup(parent)
					if err != nil {
						return nil, err
					}
				}
				if len(data) == 0 {
					return nil, fmt.Errorf("no data for %q or its explicit parent %q", tag, parent)
				}
			}
			out[locale] = data
			break
		}
	}
	return out, nil
}

func parentLocale(locale string) string {
	pos := strings.LastIndex(locale, "-")
	if pos < 0 {
		return ""
	}
	return locale[:pos]
}
