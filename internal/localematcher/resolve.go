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

func ResolveLocale(opts ResolveOptions) ResolvedLocale {
	return resolveLocale(opts, true)
}

// ResolveLocaleCompact resolves locale and extensions into inline slots without
// allocating the Extensions map when <= 3 extension keys are requested.
func ResolveLocaleCompact(opts ResolveOptions) ResolvedLocale {
	return resolveLocale(opts, false)
}

func resolveLocale(opts ResolveOptions, populateMap bool) ResolvedLocale {
	var matched Result
	if opts.Matcher != nil {
		matched = opts.Matcher.Match(opts.Requested, opts.DefaultLocale, opts.Algorithm)
	} else {
		matched = MatchWithMaximizer(opts.Requested, opts.Supported, opts.DefaultLocale, opts.Algorithm, opts.Maximizer)
	}
	foundLocale := matched.Locale
	result := ResolvedLocale{Locale: foundLocale, DataLocale: matched.DataLocale, Extension: matched.Extension}
	if len(opts.RelevantExtensionKeys) == 0 {
		return result
	}
	var requested localeid.UnicodeExtension
	if matched.Extension != "" {
		// A malformed extension supplies no requested keywords.
		requested, _ = localeid.ParseUnicodeExtension(matched.Extension)
	}
	if populateMap || len(opts.RelevantExtensionKeys) > len(result.extInline) {
		result.Extensions = make(map[string]string, len(opts.RelevantExtensionKeys))
	}
	fastLookup, hasFastLookup := opts.LocaleData.(LocaleExtensionLookup)
	var supportedBuf [3]localeid.UnicodeKeyword
	supportedKeywords := supportedBuf[:0]
	for _, key := range opts.RelevantExtensionKeys {
		var value string
		var keyLocaleData []string
		if hasFastLookup {
			value = fastLookup.DefaultExtension(matched.DataLocale, key)
		} else if opts.LocaleData != nil {
			keyLocaleData = opts.LocaleData.For(matched.DataLocale, key)
			if len(keyLocaleData) > 0 {
				value = keyLocaleData[0]
			}
		}
		supports := func(candidate string) bool {
			if candidate == "" {
				return false
			}
			if hasFastLookup {
				return fastLookup.SupportsExtension(matched.DataLocale, key, candidate)
			}
			return slices.Contains(keyLocaleData, candidate)
		}
		requestedValue := requested.ValueForKey(key)
		supportedKeywordValue := ""
		if requestedValue != "" && supports(requestedValue) {
			value = requestedValue
			supportedKeywordValue = requestedValue
		}
		for _, option := range opts.OptionValues {
			if option.Key != key {
				continue
			}
			if option.Value != "" {
				optionValue, ok := localeid.CanonicalUnicodeType(key, option.Value)
				if ok && optionValue != value && supports(optionValue) {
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
		result.Locale = InsertUnicodeExtensionAndCanonicalize(foundLocale, supportedKeywords)
	}
	return result
}
