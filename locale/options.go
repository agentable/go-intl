package locale

import (
	"slices"
	"strings"

	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	"github.com/agentable/go-intl/internal/localeid"
)

type Options struct {
	Language        *string
	Script          *string
	Region          *string
	Variants        *string
	Calendar        *string
	Collation       *string
	HourCycle       *string
	CaseFirst       *string
	Numeric         *bool
	NumberingSystem *string
	FirstDayOfWeek  *string
}

func applyLanguageOptions(loc *Locale, opts Options) error {
	if opts.Language == nil && opts.Script == nil && opts.Region == nil && opts.Variants == nil {
		return nil
	}
	lang, script, region := localeid.Parts(loc.tag)
	if err := applySubtagOption(&lang, opts.Language, "language", localeLanguageExpected, localeid.CanonicalUnicodeLanguageSubtag); err != nil {
		return err
	}
	if err := applySubtagOption(&script, opts.Script, "script", localeScriptExpected, localeid.CanonicalUnicodeScriptSubtag); err != nil {
		return err
	}
	if err := applySubtagOption(&region, opts.Region, "region", localeRegionExpected, localeid.CanonicalUnicodeRegionSubtag); err != nil {
		return err
	}
	variants := localeid.VariantSubtags(loc.tag)
	if opts.Variants != nil {
		variants = nil
		for value := range strings.SplitSeq(*opts.Variants, "-") {
			canonical, ok := localeid.CanonicalUnicodeVariantSubtag(value)
			if !ok || slices.Contains(variants, canonical) {
				return invalidLocaleOptionExpected("variants", *opts.Variants, "one or more distinct Unicode variant subtags", nil)
			}
			variants = append(variants, canonical)
		}
	}
	tag, err := localeid.ReplaceLanguageID(loc.tag, lang, script, region, variants, cldrlocale.MaximizeSubtags)
	if err != nil {
		return invalidLocaleOptionExpected("languageIdentifier", localeid.Join(lang, script, region), localeLanguageIdentifierExpected, err)
	}
	loc.tag = tag
	return nil
}

func applyOptions(loc *Locale, opts Options) error {
	if opts.Calendar != nil {
		if err := applyUnicodeTypeOption(loc, "ca", "calendar", *opts.Calendar); err != nil {
			return err
		}
	}
	if opts.Collation != nil {
		if err := applyUnicodeTypeOption(loc, "co", "collation", *opts.Collation); err != nil {
			return err
		}
	}
	if opts.FirstDayOfWeek != nil {
		if *opts.FirstDayOfWeek == "" {
			return invalidLocaleOptionExpected("firstDayOfWeek", "", localeFirstDayExpected, nil)
		}
		value, err := normalizeFirstDayOfWeek(*opts.FirstDayOfWeek)
		if err != nil {
			return invalidLocaleOptionExpected("firstDayOfWeek", *opts.FirstDayOfWeek, localeFirstDayExpected, err)
		}
		loc.ext.setKeyword("fw", value)
	}
	if opts.HourCycle != nil {
		if *opts.HourCycle == "" {
			return invalidLocaleOptionExpected("hourCycle", "", localeHourCycleExpected, nil)
		}
		value, err := normalizeHourCycle(*opts.HourCycle)
		if err != nil {
			return invalidLocaleOptionExpected("hourCycle", *opts.HourCycle, localeHourCycleExpected, err)
		}
		loc.ext.setKeyword("hc", value)
	}
	if opts.CaseFirst != nil {
		if *opts.CaseFirst == "" {
			return invalidLocaleOptionExpected("caseFirst", "", localeCaseFirstExpected, nil)
		}
		value, err := normalizeCaseFirst(*opts.CaseFirst)
		if err != nil {
			return invalidLocaleOptionExpected("caseFirst", *opts.CaseFirst, localeCaseFirstExpected, err)
		}
		loc.ext.setKeyword("kf", value)
	}
	if opts.NumberingSystem != nil {
		if err := applyUnicodeTypeOption(loc, "nu", "numberingSystem", *opts.NumberingSystem); err != nil {
			return err
		}
	}
	if opts.Numeric != nil {
		value := "false"
		if *opts.Numeric {
			value = "true"
		}
		loc.ext.setKeyword("kn", value)
	}
	return nil
}

func applyUnicodeTypeOption(loc *Locale, key, name, raw string) error {
	if raw == "" {
		return invalidLocaleOptionExpected(name, raw, localeUnicodeTypeExpected, nil)
	}
	value, err := normalizeUnicodeType(key, raw)
	if err != nil {
		return invalidLocaleOptionExpected(name, raw, localeUnicodeTypeExpected, err)
	}
	loc.ext.setKeyword(key, value)
	return nil
}

func applySubtagOption(dst *string, value *string, name, expected string, canonicalize func(string) (string, bool)) error {
	if value == nil {
		return nil
	}
	canonical, ok := canonicalize(*value)
	if !ok {
		return invalidLocaleOptionExpected(name, *value, expected, nil)
	}
	*dst = canonical
	return nil
}
