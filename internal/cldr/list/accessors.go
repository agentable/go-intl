// Hand-written accessor layer for the list domain.

package list

import (
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
)

// Maximize forwards to the shared locale kernel.
func Maximize(tag string) string {
	return cldrlocale.Maximize(tag)
}

// ResolveLocale resolves a tag to its kernel locale handle.
func ResolveLocale(tag string) (Locale, bool) {
	return cldrlocale.ResolveLocale(tag)
}

// Pattern returns the list pattern for a (locale, type, style) tuple.
func Pattern(locale Locale, typ, style string) ListPattern {
	ti := listTypeIndex(typ)
	si := listStyleIndex(style)
	if ti < 0 || si < 0 {
		return ListPattern{}
	}
	matrix, ok := patternsByLocale.Get(locale)
	if !ok {
		return ListPattern{}
	}
	return matrix[ti][si]
}

func listTypeIndex(typ string) int {
	switch typ {
	case "", "conjunction":
		return 0
	case "disjunction":
		return 1
	case "unit":
		return 2
	default:
		return -1
	}
}

func listStyleIndex(style string) int {
	switch style {
	case "", "long":
		return 0
	case "short":
		return 1
	case "narrow":
		return 2
	default:
		return -1
	}
}

// SupportedLocales returns the list-supported locale tags in sorted-locale order.
func SupportedLocales() []string {
	return supported.Get()
}
