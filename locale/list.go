package locale

import "github.com/agentable/go-intl/internal/localematcher"

// List is an ordered Intl locale request list.
//
// A nil or empty List represents omitted locales at constructor boundaries.
type List []Locale

// ParseList preserves tag order and duplicates. An invalid tag, including an
// empty string, causes the entire call to fail. Use [Canonicalize] to remove
// duplicates after parsing.
func ParseList(tags ...string) (List, error) {
	out := make(List, len(tags))
	for i, tag := range tags {
		loc, err := Parse(tag)
		if err != nil {
			return nil, err
		}
		out[i] = loc
	}
	return out, nil
}

// MustParseList parses locale identifiers into an ordered request list and
// panics on invalid input. Use it only for known-good static constants.
func MustParseList(tags ...string) List {
	list, err := ParseList(tags...)
	if err != nil {
		panic(err)
	}
	return list
}

// Canonicalize returns a new list containing the first occurrence of each
// canonical identifier in request order, as in Intl.getCanonicalLocales.
func Canonicalize(locales List) List {
	if len(locales) == 0 {
		return List{}
	}
	out := make(List, 0, len(locales))
	seen := make(map[string]struct{}, len(locales))
	for _, loc := range locales {
		tag := loc.String()
		if tag == "" {
			continue
		}
		if _, dup := seen[tag]; dup {
			continue
		}
		seen[tag] = struct{}{}
		out = append(out, loc)
	}
	return localematcher.TrimExcessCapacity(out)
}

// Strings returns the canonical locale identifiers in list order.
func (l List) Strings() []string {
	out := make([]string, len(l))
	for i, loc := range l {
		out[i] = loc.String()
	}
	return out
}
