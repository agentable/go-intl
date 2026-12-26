package numberformat

import cldrnumber "github.com/agentable/go-intl/internal/cldr/number"

type percentPatternSet = signedAffixPatterns

func percentPatterns(loc cldrnumber.Locale, opts ResolvedOptions, symbols cldrnumber.NumberSymbols) *percentPatternSet {
	if opts.Style != PercentStyle {
		return nil
	}
	p := compileSignedAffixPatterns(loc.PercentPattern(opts.NumberingSystem), Part{}, symbols)
	return &p
}
