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
// fallbackCode controls whether language-with-region composition can use the
// region code when no localized region name exists.
//
// Missing names follow the same CLDR parent chain used to compress the tables.
func Of(dataLocale, kind, style, languageDisplay, code string, fallbackCode bool) (string, bool) {
	if kind == "calendar" {
		code = calendarLookupCode(code)
	}
	if kind == "dateTimeField" {
		code = dateTimeFieldLookupCode(code)
	}
	for tag := dataLocale; tag != ""; tag = parentTag(tag) {
		if value, ok := lookupInLocale(tag, kind, style, languageDisplay, code, fallbackCode); ok {
			return value, true
		}
	}
	return "", false
}

// calendarLookupCode maps ECMA-402 calendar identifiers (Unicode BCP 47 `u-ca`
// keys) to CLDR's localeDisplayNames.types.calendar keys.
func calendarLookupCode(code string) string {
	switch code {
	case "gregory":
		return "gregorian"
	case "ethioaa":
		return "ethiopic-amete-alem"
	default:
		return code
	}
}

func dateTimeFieldLookupCode(code string) string {
	if code == "dayPeriod" {
		return "dayperiod"
	}
	return code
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
			if value, ok := resolveLanguageStyledWithFallback(tag, style, code); ok {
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

func resolveLanguageStyledWithFallback(tag, style, code string) (string, bool) {
	for t := tag; t != ""; t = parentTag(t) {
		if rec, ok := languageByLocale.Get(t); ok {
			if value, found := resolveStyled(rec.display, style, code); found {
				return value, true
			}
		}
	}
	return "", false
}

func (rec languageRecord) composeLanguage(tag, style, code string, fallbackCode, dialect bool) (string, bool) {
	var partsBuf [8]string
	parts := splitDashInto(partsBuf[:0], code)
	base, ok := resolveLanguageStyledWithFallback(tag, style, parts[0])
	if !ok {
		if !fallbackCode {
			return "", false
		}
		base = parts[0]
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
	// A dialect row may consume the script and/or region without skipping over
	// an unconsumed script subtag (e.g. sr-Cyrl-ME must not match sr-ME).
	// A standard name deliberately starts from the bare language and composes
	// every component.
	if dialect {
		switch {
		case script != "" && region != "":
			if value, found := resolveLanguageStyledWithFallback(tag, style, parts[0]+"-"+script+"-"+region); found {
				base = value
				script = ""
				region = ""
			} else if value, found := resolveLanguageStyledWithFallback(tag, style, parts[0]+"-"+script); found {
				base = value
				script = ""
			}
		case script != "":
			if value, found := resolveLanguageStyledWithFallback(tag, style, parts[0]+"-"+script); found {
				base = value
				script = ""
			}
		case region != "":
			if value, found := resolveLanguageStyledWithFallback(tag, style, parts[0]+"-"+region); found {
				base = value
				region = ""
			}
		}
	}
	var compBuf [6]string
	components := compBuf[:0]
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

func splitDashInto(dst []string, s string) []string {
	for {
		i := strings.IndexByte(s, '-')
		if i < 0 {
			return append(dst, s)
		}
		dst = append(dst, s[:i])
		s = s[i+1:]
	}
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
	if name := currency.CanonicalName(loc, code); name != "" {
		return name, true
	}
	return "", false
}
