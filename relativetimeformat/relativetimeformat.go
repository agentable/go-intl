package relativetimeformat

import (
	"fmt"

	cldrrelativetime "github.com/agentable/go-intl/internal/cldr/relativetime"
	"github.com/agentable/go-intl/internal/ecma402"
	"github.com/agentable/go-intl/locale"
	"github.com/agentable/go-intl/numberformat"
	"github.com/agentable/go-intl/pluralrules"
)

type RelativeTimeFormat struct {
	resolved ResolvedOptions
	number   *numberformat.NumberFormat
	plural   *pluralrules.PluralRules
	fields   map[Unit]compiledField
}

func New(locales locale.List, opts Options) (*RelativeTimeFormat, error) {
	validationLocale := ecma402.ValidationLocale(locales)
	validationTag := validationLocale.String()
	cfg := defaultConfig()
	applyOptions(&cfg, opts)
	if err := cfg.validateLocaleOptions(validationTag); err != nil {
		return nil, err
	}
	resolvedLocale, cldrLoc, numberingSystem := resolveLocale(locales, validationLocale, cfg)
	if err := ecma402.ValidateStringOptions(owner, validationTag,
		styleOption(cfg.style), numericOption(cfg.numeric)); err != nil {
		return nil, err
	}
	number, err := numberformat.New(locale.List{resolvedLocale}, numberformat.Options{NumberingSystem: &numberingSystem})
	if err != nil {
		return nil, ecma402.InvalidOptionErrorExpected(
			owner,
			"numberingSystem",
			numberingSystem,
			validationTag,
			"a numbering system supported by relative-time number formatting",
			err,
		)
	}
	plural, err := pluralrules.New(locale.List{resolvedLocale}, pluralrules.Options{})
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
	// FieldsFor supplies caller-owned maps. Compilation retains the selected
	// literal maps on this instance.
	fields, err := compileFields(cldrrelativetime.FieldsFor(cldrLoc), Style(cfg.style))
	if err != nil {
		return nil, fmt.Errorf("relative-time data locale %s: %w", resolvedLocale.String(), err)
	}
	numberOptions := number.ResolvedOptions()
	resolved := ResolvedOptions{
		Locale:          resolvedLocale,
		Style:           Style(cfg.style),
		Numeric:         Numeric(cfg.numeric),
		NumberingSystem: numberOptions.NumberingSystem,
	}
	return &RelativeTimeFormat{
		resolved: resolved,
		number:   number,
		plural:   plural,
		fields:   fields,
	}, nil
}
