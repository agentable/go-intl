package localematcher

import (
	"slices"

	"github.com/agentable/go-intl/internal/localeid"
)

type LocaleDataLookup interface {
	For(locale, key string) []string
}

// LocaleExtensionLookup is an optional zero-allocation fast interface for
// LocaleDataLookup implementations so ResolveLocale does not clone full
// candidate slices on every constructor call.
type LocaleExtensionLookup interface {
	DefaultExtension(locale, key string) string
	SupportsExtension(locale, key, value string) bool
}

// Option is a resolved option value that can override a Unicode extension key.
type Option struct {
	Key   string
	Value string
}

type ResolveOptions struct {
	Algorithm             Algorithm
	Matcher               *Matcher
	Requested             []string
	Supported             []string
	DefaultLocale         string
	RelevantExtensionKeys []string
	OptionValues          []Option
	LocaleData            LocaleDataLookup
	Maximizer             Maximizer
}

type ResolvedLocale struct {
	Locale     string
	DataLocale string
	Extension  string
	Extensions map[string]string
	extInline  [3]Option
	extCount   int
}

// ExtensionValue returns the resolved value for key without requiring an
// allocated Extensions map.
func (r *ResolvedLocale) ExtensionValue(key string) string {
	for i := range r.extCount {
		if r.extInline[i].Key == key {
			return r.extInline[i].Value
		}
	}
	if r.Extensions != nil {
		return r.Extensions[key]
	}
	return ""
}

// ResolveLocale resolves locale and extensions, populating the Extensions map.
func ResolveLocale(opts ResolveOptions) ResolvedLocale {
	m := opts.Matcher
	if m == nil {
		m = NewMatcher(opts.Supported, opts.Maximizer)
	}
	return resolveLocale(m, opts.Algorithm, opts.DefaultLocale, opts.Requested, opts.RelevantExtensionKeys, opts.OptionValues, opts.LocaleData, true)
}

// ResolveLocaleCompact resolves locale and extensions into inline slots without
// allocating the Extensions map when <= 3 extension keys are requested.
// Taking slices as separate parameters lets Go's escape analysis keep caller
// stack arrays off the heap.
func ResolveLocaleCompact(
	m *Matcher,
	alg Algorithm,
	defaultLocale string,
	requested []string,
	relevantExtensionKeys []string,
	optionValues []Option,
	localeData LocaleDataLookup,
) ResolvedLocale {
	return resolveLocale(m, alg, defaultLocale, requested, relevantExtensionKeys, optionValues, localeData, false)
}

func resolveLocale(
	m *Matcher,
	alg Algorithm,
	defaultLocale string,
	requested []string,
	relevantExtensionKeys []string,
	optionValues []Option,
	localeData LocaleDataLookup,
	populateMap bool,
) ResolvedLocale {
	matched := m.Match(requested, defaultLocale, alg)
	foundLocale := matched.Locale
	result := ResolvedLocale{Locale: foundLocale, DataLocale: matched.DataLocale, Extension: matched.Extension}
	if len(relevantExtensionKeys) == 0 {
		return result
	}
	var requestedExt localeid.UnicodeExtension
	if matched.Extension != "" {
		// A malformed extension supplies no requested keywords.
		requestedExt, _ = localeid.ParseUnicodeExtension(matched.Extension)
	}
	if populateMap || len(relevantExtensionKeys) > len(result.extInline) {
		result.Extensions = make(map[string]string, len(relevantExtensionKeys))
	}
	fastLookup, hasFastLookup := localeData.(LocaleExtensionLookup)
	var supportedBuf [3]localeid.UnicodeKeyword
	supportedKeywords := supportedBuf[:0]
	for _, key := range relevantExtensionKeys {
		var value string
		var keyLocaleData []string
		if hasFastLookup {
			value = fastLookup.DefaultExtension(matched.DataLocale, key)
		} else if localeData != nil {
			keyLocaleData = localeData.For(matched.DataLocale, key)
			if len(keyLocaleData) > 0 {
				value = keyLocaleData[0]
			}
		}
		requestedValue := requestedExt.ValueForKey(key)
		supportedKeywordValue := ""
		if requestedValue != "" && extensionValueSupported(hasFastLookup, fastLookup, keyLocaleData, matched.DataLocale, key, requestedValue) {
			value = requestedValue
			supportedKeywordValue = requestedValue
		}
		for _, option := range optionValues {
			if option.Key != key {
				continue
			}
			if option.Value != "" {
				optionValue, ok := localeid.CanonicalUnicodeType(key, option.Value)
				if ok && optionValue != value && extensionValueSupported(hasFastLookup, fastLookup, keyLocaleData, matched.DataLocale, key, optionValue) {
					value = optionValue
					supportedKeywordValue = ""
				}
			}
			break
		}
		if supportedKeywordValue != "" {
			supportedKeywords = append(supportedKeywords, localeid.UnicodeKeyword{Key: key, Value: supportedKeywordValue})
		}
		if result.Extensions != nil {
			result.Extensions[key] = value
		} else {
			result.extInline[result.extCount] = Option{Key: key, Value: value}
			result.extCount++
		}
	}
	if len(supportedKeywords) > 0 {
		result.Locale = localeid.InsertUnicodeExtension(foundLocale, nil, supportedKeywords)
	}
	return result
}

func extensionValueSupported(hasFast bool, fast LocaleExtensionLookup, fallback []string, dataLocale, key, candidate string) bool {
	if candidate == "" {
		return false
	}
	if hasFast {
		return fast.SupportsExtension(dataLocale, key, candidate)
	}
	return slices.Contains(fallback, candidate)
}
