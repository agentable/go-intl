package locale

// List is an ordered Intl locale request list.
//
// A nil or empty List represents omitted locales at constructor boundaries.
type List []Locale

// ParseList parses locale identifiers into an ordered request list.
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

// Canonicalize implements ECMA-402 Intl.getCanonicalLocales over parsed locales,
// preserving request order while keeping only the first occurrence of each
// canonical identifier.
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
	return out
}

// Strings returns the canonical locale identifiers in list order.
func (l List) Strings() []string {
	out := make([]string, len(l))
	for i, loc := range l {
		out[i] = loc.String()
	}
	return out
}
