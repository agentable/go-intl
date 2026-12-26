package relativetimeformat

import (
	"fmt"

	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
	cldrplural "github.com/agentable/go-intl/internal/cldr/plural"
	"github.com/agentable/go-intl/internal/ecma402"
	ecma402nf "github.com/agentable/go-intl/internal/ecma402/numberformat"
	"github.com/agentable/go-intl/internal/numbering"
	pluralop "github.com/agentable/go-intl/internal/plural"
	"github.com/agentable/go-intl/locale"
)

// RelativeTimeFormat formats relative time expressions (e.g. "3 days ago").
// It is safe for concurrent use.
type RelativeTimeFormat struct {
	resolved     ResolvedOptions
	symbols      cldrnumber.NumberSymbols
	digits       numbering.DigitMapper
	grouping     ecma402nf.DigitGrouping
	digitOptions ecma402nf.ResolvedDigitOptions
	cardinalRule func(pluralop.OperandsRecord) pluralop.Category
	fields       *[len(units)]compiledField
}

// New constructs a RelativeTimeFormat for a single BCP 47 locale tag (or empty
// string for the default locale).
func New(tag string, opts Options) (*RelativeTimeFormat, error) {
	locales, err := ecma402.ParseSingleLocale(tag)
	if err != nil {
		return nil, err
	}
	return NewForLocales(locales, opts)
}

// NewForLocales constructs a RelativeTimeFormat from a prioritized list of locales.
func NewForLocales(locales locale.List, opts Options) (*RelativeTimeFormat, error) {
	validationLocale := ecma402.ValidationLocale(locales)
	validationTag := validationLocale.String()
	cfg := configFromOptions(opts)
	if err := cfg.validateLocaleOptions(validationTag); err != nil {
		return nil, err
	}
	resolvedLocale, dataLocale, cldrLoc, numberLoc, numberingSystem := resolveLocale(locales, validationLocale, cfg)
	if err := ecma402.ValidateStringOption(owner, validationTag, "style", string(cfg.style), true, styleValues[:]); err != nil {
		return nil, err
	}
	if err := ecma402.ValidateStringOption(owner, validationTag, "numeric", string(cfg.numeric), true, numericValues[:]); err != nil {
		return nil, err
	}
	cardinalRule, err := cldrplural.Rule(dataLocale, "cardinal")
	if err != nil {
		return nil, ecma402.InvalidOptionErrorExpected(
			owner,
			"locale",
			resolvedLocale.String(),
			validationTag,
			"a locale supported by relative-time plural rules",
			err,
		)
	}
	// Cached compiled fields are immutable and shared across identical (cldrLoc, style) pairs.
	fields, err := cachedCompiledFields(cldrLoc, cfg.style)
	if err != nil {
		return nil, fmt.Errorf("relative-time data locale %s: %w", resolvedLocale.String(), err)
	}
	symbols := numberLoc.NumberSymbols(numberingSystem)
	grouping := ecma402nf.ResolveGrouping(numberLoc, numberLoc.DecimalPattern(numberingSystem), "auto")
	return &RelativeTimeFormat{
		resolved: ResolvedOptions{
			Locale:          resolvedLocale,
			Style:           cfg.style,
			Numeric:         cfg.numeric,
			NumberingSystem: numberingSystem,
		},
		symbols:      symbols,
		digits:       numbering.NewDigitMapper(numberingSystem),
		grouping:     grouping,
		digitOptions: ecma402nf.DefaultDecimalOptions(),
		cardinalRule: cardinalRule,
		fields:       fields,
	}, nil
}
