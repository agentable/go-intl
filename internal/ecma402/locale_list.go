package ecma402

import (
	"slices"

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

// Deduplicate full canonical tags before best fit removes Unicode extensions.
func bestFitRequests(locales locale.List) []string {
	if len(locales) == 0 {
		return nil
	}
	tags := make([]string, 0, min(len(locales), localematcher.MaxBestFitRequests))
	for _, loc := range locales {
		tag := loc.String()
		if slices.Contains(tags, tag) {
			continue
		}
		tags = append(tags, tag)
		if len(tags) == localematcher.MaxBestFitRequests {
			break
		}
	}
	return tags
}

// MatchLocales negotiates an already parsed list in preference order.
func MatchLocales(m *localematcher.Matcher, locales locale.List, fallback string, algorithm localematcher.Algorithm) localematcher.Result {
	if len(locales) == 1 {
		return m.Match([]string{locales[0].String()}, fallback, algorithm)
	}
	if algorithm == localematcher.AlgorithmLookup {
		// A repeated miss cannot change the first prefix match.
		var previous string
		for _, loc := range locales {
			tag := loc.String()
			if tag == previous {
				continue
			}
			if match := m.Match([]string{tag}, "", algorithm); match.Locale != "" {
				return match
			}
			previous = tag
		}
		return m.Match(nil, fallback, algorithm)
	}
	if len(locales) > 1 {
		if exact, ok := m.MatchExact(locales[0].String()); ok {
			return exact
		}
	}
	return m.Match(bestFitRequests(locales), fallback, algorithm)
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
	Matcher       func() *localematcher.Matcher
	Requested     locale.List
	LocaleMatcher intl.LocaleMatcher
}

// SupportedLocalesOf applies the ECMA-402 supportedLocalesOf localeMatcher
// option to a generated supported-locale set.
func SupportedLocalesOf(opts SupportedLocalesOptions) (locale.List, error) {
	if err := ValidateLocaleMatcher(opts.Owner, ValidationLocale(opts.Requested).String(), opts.LocaleMatcher); err != nil {
		return nil, err
	}
	if len(opts.Requested) == 0 {
		return locale.List{}, nil
	}
	algorithm, _ := LocaleMatcherAlgorithm(opts.LocaleMatcher)
	canonical := CanonicalLocaleList(opts.Requested)
	return localematcher.FilterLocales(opts.Matcher(), canonical, algorithm), nil
}
