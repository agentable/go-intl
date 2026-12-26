package durationformat

import (
	"sync"

	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
	cldrplural "github.com/agentable/go-intl/internal/cldr/plural"
	"github.com/agentable/go-intl/internal/ecma402"
	ecma402nf "github.com/agentable/go-intl/internal/ecma402/numberformat"
	"github.com/agentable/go-intl/internal/localematcher"
	"github.com/agentable/go-intl/internal/numbering"
	pluralop "github.com/agentable/go-intl/internal/plural"
	"github.com/agentable/go-intl/listformat"
	"github.com/agentable/go-intl/locale"
)

type DurationFormat struct {
	resolved      ResolvedOptions
	unitLoc       cldrlocale.Locale
	symbols       cldrnumber.NumberSymbols
	digits        numbering.DigitMapper
	grouping      ecma402nf.DigitGrouping
	cardinalRule  func(pluralop.OperandsRecord) pluralop.Category
	unitOptions   [unitCount]resolvedUnitConfig
	listFormatter *listformat.ListFormat
	unitOnce      [unitCount]sync.Once
	unitSpecs     [unitCount]durationUnitFormatter
	separator     string
}

var durationLocaleMatcher = sync.OnceValue(func() *localematcher.Matcher {
	return localematcher.NewMatcher(supportedLocales(), cldrlocale.Maximize)
})

// New constructs a DurationFormat for a single BCP 47 locale tag (or empty
// string for the default locale).
func New(tag string, opts Options) (*DurationFormat, error) {
	locales, err := ecma402.ParseSingleLocale(tag)
	if err != nil {
		return nil, err
	}
	return NewForLocales(locales, opts)
}

// NewForLocales constructs a DurationFormat from a parsed locale priority list.
func NewForLocales(locales locale.List, opts Options) (*DurationFormat, error) {
	validationLocale := ecma402.ValidationLocale(locales)
	validationLocaleName := validationLocale.String()
	cfg := defaultConfig()
	applyOptions(&cfg, opts)
	if err := cfg.validateLocaleOptions(validationLocaleName); err != nil {
		return nil, err
	}
	resolvedLocale, dataLocale, cldrLoc, unitLoc, numberingSystem := resolveLocale(locales, validationLocale, cfg)
	if err := ecma402.ValidateStringOption(durationFormatOwner, validationLocaleName, "style", cfg.style, true, durationStyleValues[:]); err != nil {
		return nil, err
	}
	unitOptions, err := resolveUnitOptions(cfg, validationLocaleName)
	if err != nil {
		return nil, err
	}
	if err := ecma402.ValidateIntegerOption(durationFormatOwner, validationLocaleName, "fractionalDigits", cfg.fractionalDigits, 0, 9, cfg.hasFractionalDigits); err != nil {
		return nil, err
	}
	cardinalRule, err := cldrplural.Rule(dataLocale, "cardinal")
	if err != nil {
		return nil, err
	}
	resolved := newResolvedOptions(resolvedLocale, numberingSystem, cfg, unitOptions)
	symbols := cldrLoc.NumberSymbols(numberingSystem)
	grouping := ecma402nf.ResolveGrouping(cldrLoc, cldrLoc.DecimalPattern(numberingSystem), "auto")
	format := &DurationFormat{
		resolved:     resolved,
		unitLoc:      unitLoc,
		symbols:      symbols,
		digits:       numbering.NewDigitMapper(numberingSystem),
		grouping:     grouping,
		cardinalRule: cardinalRule,
		unitOptions:  unitOptions,
		separator:    symbols.TimeSeparator,
	}
	if err := format.buildFormatters(); err != nil {
		return nil, err
	}
	return format, nil
}

func resolveLocale(locales locale.List, fallback locale.Locale, cfg config) (locale.Locale, string, cldrnumber.Locale, cldrlocale.Locale, string) {
	var optBuf [1]ecma402.UnicodeExtensionOption
	resolution := ecma402.ResolveConstructorLocale(ecma402.ConstructorLocaleOptions{
		Locales:               locales,
		Fallback:              fallback,
		LocaleMatcher:         cfg.localeMatcher,
		Matcher:               durationLocaleMatcher(),
		RelevantExtensionKeys: ecma402.NumberingSystemExtensionKeys(),
		OptionValues:          ecma402.NumberingSystemExtensionOptions(&optBuf, cfg.numberingSystem),
		LocaleData:            cldrnumber.NumberLocaleData{},
	})
	cldrLoc := ecma402.ResolveDataLocale(resolution, cldrnumber.ResolveLocale)
	unitLoc := ecma402.ResolveDataLocale(resolution, cldrlocale.ResolveLocale)
	numberingSystem := resolution.Extension(ecma402.UnicodeExtensionKeyNumberingSystem)
	if numberingSystem == "" {
		numberingSystem = cldrLoc.DefaultNumberingSystem()
	}
	return resolution.Locale, ecma402.ResolveDataLocaleTag(resolution), cldrLoc, unitLoc, numberingSystem
}
