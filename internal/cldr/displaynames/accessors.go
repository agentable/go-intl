// Hand-written accessor layer for the displaynames domain. The query semantics
// mirror the ECMA-402 DisplayNames lookup surface. Currency display names reuse
// the internal/cldr currency name accessors, not NumberFormat symbols.

package displaynames

import (
	"strings"

	"github.com/agentable/go-intl/internal/cldr/codec"
	"github.com/agentable/go-intl/internal/cldr/currency"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	"github.com/agentable/go-intl/internal/localeid"
	"github.com/agentable/go-intl/internal/pattern"
)

const (
	// ICU LocaleDisplayNamesImpl::initialize supplies this pattern and the
	// separator below when localeDisplayPattern data is absent.
	defaultLocalePattern   = "{0} ({1})"
	defaultLocaleSeparator = "{0}, {1}"
)

// Of returns the localized display name for a code and whether one exists.
//
// kind: "language" | "region" | "script" | "currency" | "calendar" | "dateTimeField".
// style: "long" | "short" | "narrow".
// languageDisplay: "dialect" | "standard" (only meaningful when kind == "language").
// fallbackCode allows a missing component of a language name to use its code.
//
// Missing names follow the same CLDR parent chain used to compress the tables.
func Of(dataLocale, kind, style, languageDisplay, code string, fallbackCode bool) (string, bool) {
	if kind == "calendar" {
		code = localeid.CalendarDisplayNameKey(code)
	}
	for tag := dataLocale; tag != ""; tag = parentTag(tag) {
		if value, ok := lookupInLocale(tag, kind, style, languageDisplay, code, fallbackCode); ok {
			return value, true
		}
	}
	return "", false
}

// SupportedLocales returns the locale tags with display-name data. It reads only
// the narrow supported blob and never triggers any names blob decode.
func SupportedLocales() []string {
	return supported.Get()
}

func parentTag(tag string) string {
	if parent, ok := parentByLocale()[tag]; ok {
		return parent
	}
	// Only unbundled input tags need truncation to reach a data locale.
	parent, _, found := strings.CutLast(tag, "-")
	if !found {
		return ""
	}
	return parent
}

func lookupInLocale(tag, kind, style, languageDisplay, code string, fallbackCode bool) (string, bool) {
	switch kind {
	case "language":
		rec, ok := languageByLocale.Get(tag)
		if !ok {
			return "", false
		}
		if !strings.Contains(code, "-") {
			return resolveStyled(rec.display, style, code)
		}
		dialect := languageDisplay != "standard"
		if dialect {
			if value, ok := rec.languageName(tag, style, code); ok {
				return value, true
			}
		}
		return rec.composeLanguage(tag, style, code, fallbackCode, dialect)
	case "region":
		return resolveStyledForTag(territoryByLocale, tag, style, code)
	case "script":
		return resolveStyledForTag(scriptByLocale, tag, style, code)
	case "currency":
		return currencyDisplay(tag, code)
	case "calendar":
		return resolveStyledForTag(calendarByLocale, tag, style, code)
	case "dateTimeField":
		return resolveStyledForTag(fieldByLocale, tag, style, code)
	}
	return "", false
}

func resolveStyledForTag(byLocale *codec.LazyTagTable[styledNames], tag, style, code string) (string, bool) {
	s, ok := byLocale.Get(tag)
	if !ok {
		return "", false
	}
	return resolveStyled(s, style, code)
}

func resolveStyledWithFallback(byLocale *codec.LazyTagTable[styledNames], tag, style, code string) (string, bool) {
	for t := tag; t != ""; t = parentTag(t) {
		if value, ok := resolveStyledForTag(byLocale, t, style, code); ok {
			return value, true
		}
	}
	return "", false
}

func (rec languageRecord) languageName(tag, style, code string) (string, bool) {
	for {
		if value, ok := resolveStyled(rec.display, style, code); ok {
			return value, true
		}
		tag = parentTag(tag)
		if tag == "" {
			return "", false
		}
		rec, _ = languageByLocale.Get(tag)
	}
}

func (rec languageRecord) composeLanguage(tag, style, code string, fallbackCode, dialect bool) (string, bool) {
	var partsBuf [8]string
	parts := partsBuf[:0]
	if n := 1 + strings.Count(code, "-"); n > cap(parts) {
		parts = make([]string, 0, n)
	}
	for part := range strings.SplitSeq(code, "-") {
		parts = append(parts, part)
	}
	index := 1
	script := ""
	if index < len(parts) && localeid.IsUnicodeScriptSubtag(parts[index]) {
		script = parts[index]
		index++
	}
	region := ""
	if index < len(parts) && localeid.IsUnicodeRegionSubtag(parts[index]) {
		region = parts[index]
		index++
	}
	// A dialect name can exist without a translation for the bare language.
	// Match only prefixes so sr-Cyrl-ME never consumes sr-ME.
	var base string
	var found bool
	if dialect {
		if script != "" && region != "" {
			base, found = rec.languageName(tag, style, parts[0]+"-"+script+"-"+region)
			if found {
				script, region = "", ""
			}
		}
		switch {
		case script != "":
			base, found = rec.languageName(tag, style, parts[0]+"-"+script)
			if found {
				script = ""
			}
		case region != "":
			base, found = rec.languageName(tag, style, parts[0]+"-"+region)
			if found {
				region = ""
			}
		}
	}
	if !found {
		base, found = rec.languageName(tag, style, parts[0])
	}
	if !found {
		if !fallbackCode {
			return "", false
		}
		base = parts[0]
	}
	// The language is already saved. Each remaining subtag contributes at
	// most one name, so writes always trail the unread variants.
	components := parts[:0]
	appendName := func(value string, found bool, code string) bool {
		if !found {
			if !fallbackCode {
				return false
			}
			value = code
		}
		components = append(components, value)
		return true
	}
	if script != "" {
		value, found := resolveStyledWithFallback(scriptByLocale, tag, style, script)
		if !appendName(value, found, script) {
			return "", false
		}
	}
	if region != "" {
		value, found := resolveStyledWithFallback(territoryByLocale, tag, style, region)
		if !appendName(value, found, region) {
			return "", false
		}
	}
	for _, variant := range parts[index:] {
		value, found := resolveStyledWithFallback(variantByLocale, tag, style, strings.ToUpper(variant))
		if !appendName(value, found, variant) {
			return "", false
		}
	}
	if len(components) == 0 {
		return base, true
	}
	joined := joinQualifiers(components, rec.localeSeparator)
	return applyLocalePattern(rec.localePattern, base, joined), true
}

func joinQualifiers(parts []string, separator string) string {
	if separator == "" {
		separator = defaultLocaleSeparator
	}
	// Ordinary patterns only insert a literal between each pair of names.
	middle, prefix := strings.CutPrefix(separator, "{0}")
	middle, suffix := strings.CutSuffix(middle, "{1}")
	if prefix && suffix && !strings.ContainsAny(middle, "{}") {
		return strings.Join(parts, middle)
	}
	joined := parts[0]
	for _, part := range parts[1:] {
		joined = pattern.FormatIndexed(separator, joined, part)
	}
	return joined
}

func applyLocalePattern(text, language, region string) string {
	if text == "" {
		text = defaultLocalePattern
	}
	if strings.ContainsRune(text, '（') {
		if strings.ContainsAny(region, "（）") {
			region = strings.ReplaceAll(strings.ReplaceAll(region, "（", "［"), "）", "］")
		}
	} else if strings.ContainsAny(region, "()") {
		region = strings.ReplaceAll(strings.ReplaceAll(region, "(", "["), ")", "]")
	}
	return pattern.FormatIndexed(text, language, region)
}

func resolveStyled(s styledNames, style, code string) (string, bool) {
	switch style {
	case "narrow":
		if v, ok := s.narrow[code]; ok {
			return v, true
		}
		if v, ok := s.short[code]; ok {
			return v, true
		}
	case "short":
		if v, ok := s.short[code]; ok {
			return v, true
		}
	}
	if v, ok := s.long[code]; ok {
		return v, true
	}
	return "", false
}

func currencyDisplay(dataLocale, code string) (string, bool) {
	loc, ok := cldrlocale.ResolveLocale(dataLocale)
	if !ok {
		return "", false
	}
	return currency.CanonicalName(loc, code)
}
