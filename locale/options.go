package locale

import (
	"strings"

	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	"github.com/agentable/go-intl/internal/localeid"
)

// Options configures optional overrides when constructing a [Locale] via [New].
// Zero-value string fields leave the base tag unchanged; set Numeric to
// new(true) or new(false) to override the Unicode kn extension.
type Options struct {
	Language        string
	Script          string
	Region          string
	Variants        string
	Calendar        string
	Collation       string
	HourCycle       string
	CaseFirst       string
	Numeric         *bool
	NumberingSystem string
	FirstDayOfWeek  string
}

func applyLanguageOptions(loc *Locale, opts Options) error {
	if opts.Language == "" && opts.Script == "" && opts.Region == "" && opts.Variants == "" {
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
	if opts.Variants != "" {
		variants = nil
		seen := make(map[string]bool)
		for value := range strings.SplitSeq(opts.Variants, "-") {
			canonical, ok := localeid.CanonicalUnicodeVariantSubtag(value)
			if !ok || seen[canonical] {
				return invalidLocaleOptionExpected("variants", opts.Variants, "one or more distinct Unicode variant subtags", nil)
			}
			seen[canonical] = true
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
	if opts.Calendar != "" {
		if err := applyUnicodeTypeOption(loc, "ca", "calendar", opts.Calendar); err != nil {
			return err
		}
	}
	if opts.Collation != "" {
		if err := applyUnicodeTypeOption(loc, "co", "collation", opts.Collation); err != nil {
			return err
		}
	}
	if opts.FirstDayOfWeek != "" {
		value, err := normalizeFirstDayOfWeek(opts.FirstDayOfWeek)
		if err != nil {
			return invalidLocaleOptionExpected("firstDayOfWeek", opts.FirstDayOfWeek, localeFirstDayExpected, err)
		}
		loc.ext.setKeyword("fw", value)
	}
	if opts.HourCycle != "" {
		value, err := normalizeHourCycle(opts.HourCycle)
		if err != nil {
			return invalidLocaleOptionExpected("hourCycle", opts.HourCycle, localeHourCycleExpected, err)
		}
		loc.ext.setKeyword("hc", value)
	}
	if opts.CaseFirst != "" {
		value, err := normalizeCaseFirst(opts.CaseFirst)
		if err != nil {
			return invalidLocaleOptionExpected("caseFirst", opts.CaseFirst, localeCaseFirstExpected, err)
		}
		loc.ext.setKeyword("kf", value)
	}
	if opts.NumberingSystem != "" {
		if err := applyUnicodeTypeOption(loc, "nu", "numberingSystem", opts.NumberingSystem); err != nil {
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
	value, err := normalizeUnicodeType(key, raw)
	if err != nil {
		return invalidLocaleOptionExpected(name, raw, localeUnicodeTypeExpected, err)
	}
	loc.ext.setKeyword(key, value)
	return nil
}

func applySubtagOption(dst *string, value, name, expected string, canonicalize func(string) (string, bool)) error {
	if value == "" {
		return nil
	}
	canonical, ok := canonicalize(value)
	if !ok {
		return invalidLocaleOptionExpected(name, value, expected, nil)
	}
	*dst = canonical
	return nil
}
