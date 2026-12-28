package locale

import (
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	"github.com/agentable/go-intl/internal/localeid"
)

func (l Locale) Maximize() Locale {
	lang, script, region, ok := cldrlocale.MaximizeSubtags(localeid.Parts(l.tag))
	if !ok {
		return l
	}
	return l.withSubtags(lang, script, region)
}

// Minimize prefers a region over a script when both preserve the maximal LSR.
func (l Locale) Minimize() Locale {
	lang, script, region, ok := cldrlocale.MaximizeSubtags(localeid.Parts(l.tag))
	if !ok {
		return l
	}
	for _, candidate := range [][3]string{
		{lang, "", ""},
		{lang, "", region},
		{lang, script, ""},
	} {
		trialLang, trialScript, trialRegion, ok := cldrlocale.MaximizeSubtags(candidate[0], candidate[1], candidate[2])
		if !ok || trialLang != lang || trialScript != script || trialRegion != region {
			continue
		}
		return l.withSubtags(candidate[0], candidate[1], candidate[2])
	}
	return l.withSubtags(lang, script, region)
}

// Inferring a language can activate a variant alias such as zh-guoyu.
func (l Locale) withSubtags(lang, script, region string) Locale {
	tag, err := localeid.ReplaceLanguageID(l.tag, lang, script, region, l.Variants(), cldrlocale.MaximizeSubtags)
	if err != nil {
		return l
	}
	l.tag = tag
	l.freeze()
	return l
}
