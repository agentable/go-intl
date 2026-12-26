package displaynames

import (
	"sync"

	cldrdn "github.com/agentable/go-intl/internal/cldr/displaynames"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	"github.com/agentable/go-intl/internal/ecma402"
	"github.com/agentable/go-intl/internal/localematcher"
	"github.com/agentable/go-intl/locale"
)

// DisplayNames translates language, region, script, currency, calendar, and
// date-time field codes into localized names. It is safe for concurrent use.
type DisplayNames struct {
	resolved   ResolvedOptions
	dataLocale string
}

var displayNamesLocaleMatcher = sync.OnceValue(func() *localematcher.Matcher {
	return localematcher.NewMatcher(cldrdn.SupportedLocales(), cldrlocale.Maximize)
})

// New constructs a DisplayNames formatter for a single BCP 47 locale tag
// (or empty string for the default locale) and required code Type.
func New(tag string, typ Type, opts Options) (*DisplayNames, error) {
	locales, err := ecma402.ParseSingleLocale(tag)
	if err != nil {
		return nil, err
	}
	return NewForLocales(locales, typ, opts)
}

// NewForLocales constructs a DisplayNames formatter from a prioritized list
// of locales and required code Type.
func NewForLocales(locales locale.List, typ Type, opts Options) (*DisplayNames, error) {
	validationLocale := ecma402.ValidationLocale(locales)
	valLoc := validationLocale.String()
	style := opts.Style
	if style == "" {
		style = LongStyle
	}
	fallback := opts.Fallback
	if fallback == "" {
		fallback = CodeFallback
	}
	languageDisplay := opts.LanguageDisplay
	if languageDisplay == "" {
		languageDisplay = DialectLanguageDisplay
	}

	if err := ecma402.ValidateLocaleMatcher(displayNamesOwner, valLoc, opts.LocaleMatcher); err != nil {
		return nil, err
	}
	if err := ecma402.ValidateStringOption(displayNamesOwner, valLoc, "style", string(style), true, displayNameStyleValues[:]); err != nil {
		return nil, err
	}
	if err := ecma402.ValidateStringOption(displayNamesOwner, valLoc, "type", string(typ), true, displayNameTypeValues[:]); err != nil {
		return nil, err
	}
	if err := ecma402.ValidateStringOption(displayNamesOwner, valLoc, "fallback", string(fallback), true, displayNameFallbackValues[:]); err != nil {
		return nil, err
	}
	if err := ecma402.ValidateStringOption(displayNamesOwner, valLoc, "languageDisplay", string(languageDisplay), true, displayNameLanguageDisplayValues[:]); err != nil {
		return nil, err
	}

	resolution := ecma402.ResolveConstructorLocale(ecma402.ConstructorLocaleOptions{
		Locales:       locales,
		Fallback:      validationLocale,
		LocaleMatcher: opts.LocaleMatcher,
		Matcher:       displayNamesLocaleMatcher(),
	})
	resolved := ResolvedOptions{
		Locale:   resolution.Locale,
		Style:    style,
		Type:     typ,
		Fallback: fallback,
	}
	if resolved.Type == Language {
		resolved.LanguageDisplay = languageDisplay
	}
	return &DisplayNames{
		resolved:   resolved,
		dataLocale: ecma402.ResolveDataLocaleTag(resolution),
	}, nil
}

// Of returns the localized display name for a code. Invalid code shape returns
// [intl.ErrInvalidValue]. When no name exists and Fallback is CodeFallback (the
// default), the canonicalized code is returned with ok=true; when Fallback is
// NoneFallback, the empty string is returned with ok=false.
func (d *DisplayNames) Of(code string) (string, bool, error) {
	resolved := d.resolved
	allowCodeFallback := resolved.Fallback == CodeFallback

	canonical, _, ok := canonicalCode(resolved.Type, code)
	if !ok {
		return "", false, invalidCodeError(resolved.Type, code, resolved.Locale.String())
	}
	if value, ok := cldrdn.Of(d.dataLocale, string(resolved.Type), string(resolved.Style), string(resolved.LanguageDisplay), canonical, allowCodeFallback); ok {
		return value, true, nil
	}
	if !allowCodeFallback {
		return "", false, nil
	}
	return canonical, true, nil
}
