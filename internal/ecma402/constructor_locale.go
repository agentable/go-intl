package ecma402

import (
	"cmp"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/localematcher"
	"github.com/agentable/go-intl/locale"
)

// UnicodeExtensionKey is a relevant Unicode extension key used by ECMA-402
// constructor locale resolution.
type UnicodeExtensionKey string

const (
	UnicodeExtensionKeyCollation       UnicodeExtensionKey = "co"
	UnicodeExtensionKeyCalendar        UnicodeExtensionKey = "ca"
	UnicodeExtensionKeyHourCycle       UnicodeExtensionKey = "hc"
	UnicodeExtensionKeyNumberingSystem UnicodeExtensionKey = "nu"
	UnicodeExtensionKeyNumeric         UnicodeExtensionKey = "kn"
	UnicodeExtensionKeyCaseFirst       UnicodeExtensionKey = "kf"
)

var numberingSystemKeys = [...]UnicodeExtensionKey{UnicodeExtensionKeyNumberingSystem}

// NumberingSystemExtensionKeys returns the constructor locale keys for services
// whose only relevant Unicode extension key is "nu".
func NumberingSystemExtensionKeys() []UnicodeExtensionKey {
	return numberingSystemKeys[:]
}

// UnicodeExtensionOption is a constructor option value that overrides a
// relevant Unicode extension key during ECMA-402 locale resolution.
type UnicodeExtensionOption struct {
	Key   UnicodeExtensionKey
	Value string
}

// NumberingSystemExtensionOptions populates buf with a formatter-owned
// numberingSystem override without heap allocation.
func NumberingSystemExtensionOptions(buf *[1]UnicodeExtensionOption, value string) []UnicodeExtensionOption {
	if value == "" {
		return nil
	}
	buf[0] = UnicodeExtensionOption{Key: UnicodeExtensionKeyNumberingSystem, Value: value}
	return buf[:]
}

// ConstructorLocaleOptions carries the shared ECMA-402 locale negotiation inputs
// every Intl service constructor prepares before formatter-specific data lookup.
type ConstructorLocaleOptions struct {
	Locales               locale.List
	Fallback              locale.Locale
	LocaleMatcher         intl.LocaleMatcher
	Matcher               *localematcher.Matcher
	RelevantExtensionKeys []UnicodeExtensionKey
	OptionValues          []UnicodeExtensionOption
	LocaleData            localematcher.LocaleDataLookup
}

// ConstructorLocaleResolution is the shared constructor locale result.
type ConstructorLocaleResolution struct {
	Locale     locale.Locale
	DataLocale string
	extInline  [3]UnicodeExtensionOption
	extCount   int
	extraExt   map[UnicodeExtensionKey]string
}

// Extension returns the resolved Unicode extension value for key without heap
// map lookups for the common <=3 extension keys.
func (r ConstructorLocaleResolution) Extension(key UnicodeExtensionKey) string {
	for i := range r.extCount {
		if r.extInline[i].Key == key {
			return r.extInline[i].Value
		}
	}
	if r.extraExt != nil {
		return r.extraExt[key]
	}
	return ""
}

// ResolveConstructorLocale applies the ECMA-402 ResolveLocale path used by Intl
// service constructors after each formatter has validated its typed options.
func ResolveConstructorLocale(opts ConstructorLocaleOptions) ConstructorLocaleResolution {
	algorithm, _ := LocaleMatcherAlgorithm(opts.LocaleMatcher)
	matched := MatchLocales(opts.Matcher, opts.Locales, DefaultLocale(), algorithm)
	var keyBuf [3]string
	var keys []string
	if len(opts.RelevantExtensionKeys) <= len(keyBuf) {
		for i, key := range opts.RelevantExtensionKeys {
			keyBuf[i] = string(key)
		}
		keys = keyBuf[:len(opts.RelevantExtensionKeys)]
	} else {
		keys = make([]string, len(opts.RelevantExtensionKeys))
		for i, key := range opts.RelevantExtensionKeys {
			keys[i] = string(key)
		}
	}
	var optBuf [3]localematcher.Option
	var optionValues []localematcher.Option
	if len(opts.OptionValues) <= len(optBuf) {
		for i, option := range opts.OptionValues {
			optBuf[i] = localematcher.Option{Key: string(option.Key), Value: option.Value}
		}
		optionValues = optBuf[:len(opts.OptionValues)]
	} else {
		optionValues = make([]localematcher.Option, len(opts.OptionValues))
		for i, option := range opts.OptionValues {
			optionValues[i] = localematcher.Option{Key: string(option.Key), Value: option.Value}
		}
	}
	result := localematcher.ResolveLocaleCompact(matched, keys, optionValues, opts.LocaleData)
	resolvedLocale, reused := reuseResolvedLocale(result.Locale, opts.Locales, opts.Fallback)
	if !reused {
		parsed, err := locale.Parse(result.Locale)
		if err != nil {
			resolvedLocale = opts.Fallback
		} else {
			resolvedLocale = parsed
		}
	}
	out := ConstructorLocaleResolution{
		Locale:     resolvedLocale,
		DataLocale: result.DataLocale,
	}
	// Read retained keywords from the resolved tag. A substring of the request
	// could keep an arbitrarily long private-use suffix alive.
	extension := func(key UnicodeExtensionKey) string {
		value := result.ExtensionValue(string(key))
		if matched.Extension == "" {
			return value
		}
		switch key {
		case UnicodeExtensionKeyCalendar:
			return cmp.Or(resolvedLocale.Calendar(), value)
		case UnicodeExtensionKeyHourCycle:
			return cmp.Or(resolvedLocale.HourCycle(), value)
		case UnicodeExtensionKeyNumberingSystem:
			return cmp.Or(resolvedLocale.NumberingSystem(), value)
		default:
			return value
		}
	}
	if len(opts.RelevantExtensionKeys) <= len(out.extInline) {
		for i, key := range opts.RelevantExtensionKeys {
			out.extInline[i] = UnicodeExtensionOption{Key: key, Value: extension(key)}
		}
		out.extCount = len(opts.RelevantExtensionKeys)
	} else {
		out.extraExt = make(map[UnicodeExtensionKey]string, len(opts.RelevantExtensionKeys))
		for _, key := range opts.RelevantExtensionKeys {
			out.extraExt[key] = extension(key)
		}
	}
	return out
}

func reuseResolvedLocale(resolved string, requested locale.List, fallback locale.Locale) (locale.Locale, bool) {
	if resolved == "" {
		return locale.Locale{}, false
	}
	// Reuse the first two choices without scanning a long list when
	// extension filtering changed the matched tag.
	for _, loc := range requested[:min(len(requested), 2)] {
		if loc.String() == resolved {
			return loc, true
		}
	}
	if fallback.String() == resolved {
		return fallback, true
	}
	return locale.Locale{}, false
}

// ResolveDataLocale resolves a formatter-owned data locale from a constructor
// locale result, falling back to the implementation default locale.
func ResolveDataLocale[T any](resolution ConstructorLocaleResolution, resolve func(string) (T, bool)) T {
	loc, ok := resolve(ResolveDataLocaleTag(resolution))
	if ok {
		return loc
	}
	loc, _ = resolve(DefaultLocale())
	return loc
}

// ResolveDataLocaleTag returns the constructor data-locale tag, falling back to
// the implementation default locale when locale matching produced none.
func ResolveDataLocaleTag(resolution ConstructorLocaleResolution) string {
	if resolution.DataLocale != "" {
		return resolution.DataLocale
	}
	return DefaultLocale()
}
