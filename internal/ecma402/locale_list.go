package ecma402

import (
	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/localematcher"
	"github.com/agentable/go-intl/locale"
)

// ParseSingleLocale parses a single optional BCP 47 tag into a locale.List.
// An empty tag returns (nil, nil), selecting the default locale.
func ParseSingleLocale(tag string) (locale.List, error) {
	if tag == "" {
		return nil, nil
	}
	loc, err := locale.Parse(tag)
	if err != nil {
		return nil, err
	}
	return locale.List{loc}, nil
}

// CanonicalLocaleList returns the first occurrence of each canonical locale
// while preserving request order.
func CanonicalLocaleList(locales locale.List) locale.List {
	return locale.Canonicalize(locales)
}

// RequestedLocaleStrings returns the canonical requested locale identifiers.
func RequestedLocaleStrings(locales locale.List) []string {
	if len(locales) == 0 {
		return nil
	}
	if len(locales) == 1 {
		return []string{locales[0].String()}
	}
	canonical := CanonicalLocaleList(locales)
	out := make([]string, len(canonical))
	for i, loc := range canonical {
		out[i] = loc.String()
	}
	return out
}

// ValidationLocale returns the locale used when option validation needs a
// concrete locale for error context before locale negotiation has resolved.
func ValidationLocale(locales locale.List) locale.Locale {
	if len(locales) > 0 {
		return locales[0]
	}
	return defaultLocaleValue()
}

// SupportedLocalesOptions carries the formatter-owned inputs to SupportedLocalesOf.
type SupportedLocalesOptions struct {
	Owner         string
	Matcher       *localematcher.Matcher
	Requested     locale.List
	LocaleMatcher intl.LocaleMatcher
}

// SupportedLocalesOf applies the ECMA-402 supportedLocalesOf localeMatcher
// option to a generated supported-locale set.
func SupportedLocalesOf(opts SupportedLocalesOptions) (locale.List, error) {
	if err := ValidateLocaleMatcher(opts.Owner, ValidationLocale(opts.Requested).String(), opts.LocaleMatcher); err != nil {
		return nil, err
	}
	algorithm, _ := LocaleMatcherAlgorithm(opts.LocaleMatcher)
	canonical := CanonicalLocaleList(opts.Requested)
	return localematcher.FilterLocales(opts.Matcher, canonical, algorithm), nil
}
