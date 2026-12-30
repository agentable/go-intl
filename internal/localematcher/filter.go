package localematcher

import "slices"

type localeIdentifier interface {
	String() string
}

// FilterLocales filters a private, canonicalized list in place, retaining
// request order and the original Unicode extensions.
func FilterLocales[T localeIdentifier](compiled *Matcher, requested []T, matcher Algorithm) []T {
	supported := slices.DeleteFunc(requested, func(loc T) bool {
		return compiled.Match([]string{loc.String()}, "", matcher).Locale == ""
	})
	return TrimExcessCapacity(supported)
}

// TrimExcessCapacity releases large, mostly empty arrays after deduplication
// or filtering. Short and dense lists keep their original allocation.
func TrimExcessCapacity[T localeIdentifier](locales []T) []T {
	if cap(locales) > 64 && len(locales) < cap(locales)/4 {
		return slices.Clone(locales)
	}
	return locales
}
