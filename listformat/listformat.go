package listformat

import (
	"strings"
	"sync"

	cldrlist "github.com/agentable/go-intl/internal/cldr/list"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	"github.com/agentable/go-intl/internal/ecma402"
	"github.com/agentable/go-intl/internal/localematcher"
	"github.com/agentable/go-intl/locale"
)

// ListFormat formats language-sensitive lists. It is safe for concurrent use.
type ListFormat struct {
	resolved  ResolvedOptions
	templates *listTemplates
}

type listTemplateCacheKey struct {
	loc   cldrlist.Locale
	kind  Type
	style Style
}

// Bounded by supported CLDR locales × 3 types × 3 styles (immutable CLDR data).
var listTemplateCache sync.Map

func cachedListTemplates(cldrLoc cldrlist.Locale, kind Type, style Style, dataLocale string) (*listTemplates, error) {
	key := listTemplateCacheKey{loc: cldrLoc, kind: kind, style: style}
	if cached, ok := listTemplateCache.Load(key); ok {
		return cached.(*listTemplates), nil
	}
	compiled, err := compileListTemplates(cldrlist.Pattern(cldrLoc, string(kind), string(style)), dataLocale)
	if err != nil {
		return nil, err
	}
	// The cached options may be substrings of a much larger request.
	key.kind = Type(strings.Clone(string(kind)))
	key.style = Style(strings.Clone(string(style)))
	actual, _ := listTemplateCache.LoadOrStore(key, compiled)
	return actual.(*listTemplates), nil
}

var listLocaleMatcher = sync.OnceValue(func() *localematcher.Matcher {
	return localematcher.NewMatcher(cldrlist.SupportedLocales(), cldrlocale.Maximize)
})

// New constructs a ListFormat for a single BCP 47 locale tag (or empty string
// for the default locale).
func New(tag string, opts Options) (*ListFormat, error) {
	locales, err := ecma402.ParseSingleLocale(tag)
	if err != nil {
		return nil, err
	}
	return NewForLocales(locales, opts)
}

// NewForLocales constructs a ListFormat from a prioritized list of locales.
func NewForLocales(locales locale.List, opts Options) (*ListFormat, error) {
	validationLocale := ecma402.ValidationLocale(locales)
	valLoc := validationLocale.String()
	kind := opts.Type
	if kind == "" {
		kind = Conjunction
	}
	style := opts.Style
	if style == "" {
		style = LongStyle
	}
	if err := ecma402.ValidateLocaleMatcher(listFormatOwner, valLoc, opts.LocaleMatcher); err != nil {
		return nil, err
	}
	if err := ecma402.ValidateStringOption(listFormatOwner, valLoc, "type", string(kind), true, listTypeValues[:]); err != nil {
		return nil, err
	}
	if err := ecma402.ValidateStringOption(listFormatOwner, valLoc, "style", string(style), true, listStyleValues[:]); err != nil {
		return nil, err
	}
	resolution := ecma402.ResolveConstructorLocale(ecma402.ConstructorLocaleOptions{
		Locales:       locales,
		Fallback:      validationLocale,
		LocaleMatcher: opts.LocaleMatcher,
		Matcher:       listLocaleMatcher(),
	})
	cldrLoc := ecma402.ResolveDataLocale(resolution, cldrlist.ResolveLocale)
	templates, err := cachedListTemplates(cldrLoc, kind, style, ecma402.ResolveDataLocaleTag(resolution))
	if err != nil {
		return nil, err
	}
	return &ListFormat{
		resolved: ResolvedOptions{
			Locale: resolution.Locale,
			Type:   kind,
			Style:  style,
		},
		templates: templates,
	}, nil
}
