package cldr

import (
	"encoding/json/v2"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/agentable/go-intl/internal/ecma402"
	"github.com/agentable/go-intl/internal/localeid"
	cldrpattern "github.com/agentable/go-intl/internal/pattern"
)

type DisplayNames struct {
	Parent          string // Nearest bundled parent, empty at the root.
	Languages       StyledNames
	Territories     StyledNames
	Scripts         StyledNames
	Calendars       StyledNames
	DateTimeFields  StyledNames
	LocalePattern   string
	LocaleSeparator string
	Variants        StyledNames
}

type StyledNames struct {
	Long   map[string]string
	Short  map[string]string
	Narrow map[string]string
}

func (s StyledNames) hasNames() bool {
	return len(s.Long)+len(s.Short)+len(s.Narrow) > 0
}

// Keep aliases in the source data, but count a type as covered only if
// a canonical public code can reach one of its keys.
func (s StyledNames) hasLookupKey(canonical func(string) (string, bool)) bool {
	for _, width := range [...]map[string]string{s.Long, s.Short, s.Narrow} {
		for key := range width {
			if code, ok := canonical(key); ok && code == key {
				return true
			}
		}
	}
	return false
}

func languageNameKey(code string) (string, bool) {
	tag, err := localeid.ParseLanguageID(code, nil)
	return tag.String(), err == nil
}

func calendarNameKey(code string) (string, bool) {
	return localeid.CalendarDisplayNameKey(code), true
}

// ValidateDisplayNames checks that every display type has a name in the
// locale or one of its bundled parents. Individual codes may be missing.
func ValidateDisplayNames(locale string, names map[string]DisplayNames, currencies map[string]Currencies) error {
	var language, region, script, calendar, field, currency bool
	for tag := locale; tag != ""; tag = names[tag].Parent {
		d := names[tag]
		language = language || d.Languages.hasLookupKey(languageNameKey)
		region = region || d.Territories.hasLookupKey(localeid.CanonicalUnicodeRegionSubtag)
		script = script || d.Scripts.hasLookupKey(localeid.CanonicalUnicodeScriptSubtag)
		calendar = calendar || d.Calendars.hasLookupKey(calendarNameKey)
		field = field || d.DateTimeFields.hasNames()
		for code, entry := range currencies[tag] {
			if entry.HasCanonical && ecma402.IsWellFormedCurrencyCode(code) && code == ecma402.CanonicalCurrencyCode(code) {
				currency = true
				break
			}
		}
	}
	for _, kind := range []struct {
		name  string
		found bool
	}{
		{"language", language},
		{"region", region},
		{"script", script},
		{"calendar", calendar},
		{"dateTimeField", field},
		{"currency", currency},
	} {
		if !kind.found {
			return fmt.Errorf("missing %s display names", kind.name)
		}
	}
	return nil
}

func loadDisplayNames(root string, locales []string, calendarKeys map[string]bool, parents localeParents) (map[string]DisplayNames, error) {
	loaded := make(map[string]DisplayNames)
	for _, locale := range locales {
		if locale == undefinedLocale {
			continue
		}
		data, ok, err := readDisplayNamesLocale(root, locale, calendarKeys)
		if err != nil {
			return nil, err
		}
		if ok {
			loaded[locale] = data
		}
	}
	out := make(map[string]DisplayNames, len(locales))
	for _, tag := range locales {
		if tag == undefinedLocale {
			continue
		}
		parent := parents.next(tag)
		for parent != "" {
			if _, ok := loaded[parent]; ok {
				break
			}
			parent = parents.next(parent)
		}
		data, ok := loaded[tag]
		if !ok {
			data, ok = loaded[parent]
		}
		if ok {
			data.Parent = parent
			out[tag] = data
		}
	}
	return out, nil
}

func readDisplayNamesLocale(root, locale string, calendarKeys map[string]bool) (DisplayNames, bool, error) {
	languages, hasLanguages, err := readLocaleNamesFile(root, locale, "languages.json", "languages")
	if err != nil {
		return DisplayNames{}, false, err
	}
	territories, _, err := readLocaleNamesFile(root, locale, "territories.json", "territories")
	if err != nil {
		return DisplayNames{}, false, err
	}
	scripts, _, err := readLocaleNamesFile(root, locale, "scripts.json", "scripts")
	if err != nil {
		return DisplayNames{}, false, err
	}
	calendars, pattern, separator, err := readLocaleDisplayNamesFile(root, locale, calendarKeys)
	if err != nil {
		return DisplayNames{}, false, err
	}
	variants, _, err := readLocaleNamesFile(root, locale, "variants.json", "variants")
	if err != nil {
		return DisplayNames{}, false, err
	}
	dateTimeFields, err := readDateTimeFieldNames(root, locale)
	if err != nil {
		return DisplayNames{}, false, err
	}
	if !hasLanguages {
		return DisplayNames{}, false, nil
	}
	data := DisplayNames{
		Languages:       splitStyleData(languages, isDisplayLanguage),
		Territories:     splitStyleData(territories, localeid.IsUnicodeRegionSubtag),
		Scripts:         splitStyleData(scripts, localeid.IsUnicodeScriptSubtag),
		Calendars:       calendars,
		DateTimeFields:  splitDateTimeFieldStyleData(dateTimeFields),
		LocalePattern:   pattern,
		LocaleSeparator: separator,
		Variants:        splitStyleData(variants, nil),
	}
	return data, true, nil
}

// A present empty name stops fallback. A null or missing name does not.
type rawDisplayNames map[string]*string

func readLocaleNamesFile(root, locale, file, field string) (rawDisplayNames, bool, error) {
	path := filepath.Join(root, "cldr-localenames-full", "main", locale, file)
	raw, ok, err := readOptionalFile(path)
	if err != nil {
		return nil, false, err
	}
	if !ok {
		return nil, false, nil
	}
	var doc struct {
		Main map[string]struct {
			LocaleDisplayNames map[string]rawDisplayNames `json:"localeDisplayNames"`
		} `json:"main"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, false, fmt.Errorf("parse %s: %w", path, err)
	}
	if doc.Main == nil {
		return nil, false, fmt.Errorf("%s body missing for %s", file, locale)
	}
	body, ok := doc.Main[locale]
	if !ok {
		return nil, false, fmt.Errorf("%s body missing for %s", file, locale)
	}
	if body.LocaleDisplayNames == nil {
		return nil, false, fmt.Errorf("%s localeDisplayNames missing for %s", file, locale)
	}
	values := body.LocaleDisplayNames[field]
	if len(values) == 0 {
		return nil, false, fmt.Errorf("%s %s data missing for %s", file, field, locale)
	}
	return values, true, nil
}

func readLocaleDisplayNamesFile(root, locale string, calendarKeys map[string]bool) (calendars StyledNames, pattern, separator string, err error) {
	path := filepath.Join(root, "cldr-localenames-full", "main", locale, "localeDisplayNames.json")
	raw, ok, err := readOptionalFile(path)
	if err != nil {
		return StyledNames{}, "", "", err
	}
	if !ok {
		return StyledNames{}, "", "", nil
	}
	var doc struct {
		Main map[string]struct {
			LocaleDisplayNames *struct {
				LocaleDisplayPattern *struct {
					LocalePattern   string `json:"localePattern"`
					LocaleSeparator string `json:"localeSeparator"`
				} `json:"localeDisplayPattern"`
				Types *struct {
					Calendar rawDisplayNames `json:"calendar"`
				} `json:"types"`
			} `json:"localeDisplayNames"`
		} `json:"main"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return StyledNames{}, "", "", fmt.Errorf("parse %s: %w", path, err)
	}
	if doc.Main == nil {
		return StyledNames{}, "", "", fmt.Errorf("localeDisplayNames body missing for %s", locale)
	}
	body, ok := doc.Main[locale]
	if !ok {
		return StyledNames{}, "", "", fmt.Errorf("localeDisplayNames body missing for %s", locale)
	}
	data := body.LocaleDisplayNames
	if data == nil {
		return StyledNames{}, "", "", fmt.Errorf("localeDisplayNames data missing for %s", locale)
	}
	if data.LocaleDisplayPattern == nil || data.LocaleDisplayPattern.LocalePattern == "" {
		return StyledNames{}, "", "", fmt.Errorf("locale display pattern missing for %s", locale)
	}
	if data.Types != nil {
		// CLDR also supplies scoped labels such as "core" alongside calendar IDs.
		calendars = splitStyleData(data.Types.Calendar, func(code string) bool { return calendarKeys[code] })
	}
	if !calendars.hasNames() {
		return StyledNames{}, "", "", fmt.Errorf("calendar display-name data missing for %s", locale)
	}
	for _, field := range [...]struct{ name, value string }{
		{"localePattern", data.LocaleDisplayPattern.LocalePattern},
		{"localeSeparator", data.LocaleDisplayPattern.LocaleSeparator},
	} {
		if field.value == "" {
			continue
		}
		if err := validateDisplayNamesPattern(field.value); err != nil {
			return StyledNames{}, "", "", fmt.Errorf("parse %s locale %s %s: %w", path, locale, field.name, err)
		}
	}
	return calendars, data.LocaleDisplayPattern.LocalePattern, data.LocaleDisplayPattern.LocaleSeparator, nil
}

func validateDisplayNamesPattern(text string) error {
	parts, err := cldrpattern.Partition(text)
	if err != nil {
		return err
	}
	var found [2]bool
	for _, part := range parts {
		if part.Type == cldrpattern.Literal && part.Value != "" {
			if strings.ContainsRune(part.Value, '}') {
				return fmt.Errorf("unmatched brace in %q", text)
			}
			continue
		}
		switch part.Type {
		case "0":
			found[0] = true
		case "1":
			found[1] = true
		default:
			return fmt.Errorf("unknown placeholder {%s} in %q", part.Type, text)
		}
	}
	if !found[0] || !found[1] {
		return fmt.Errorf("expected {0} and {1} in %q", text)
	}
	return nil
}

func readDateTimeFieldNames(root, locale string) (map[string]string, error) {
	path := filepath.Join(root, "cldr-dates-full", "main", locale, "dateFields.json")
	raw, ok, err := readOptionalFile(path)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, nil
	}
	var doc struct {
		Main map[string]struct {
			Dates struct {
				Fields map[string]struct {
					DisplayName *string `json:"displayName"`
				} `json:"fields"`
			} `json:"dates"`
		} `json:"main"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if doc.Main == nil {
		return nil, fmt.Errorf("dateFields body missing for %s", locale)
	}
	body, ok := doc.Main[locale]
	if !ok {
		return nil, fmt.Errorf("dateFields body missing for %s", locale)
	}
	if len(body.Dates.Fields) == 0 {
		return nil, fmt.Errorf("dateFields data missing for %s", locale)
	}
	out := make(map[string]string, len(body.Dates.Fields))
	for key, value := range body.Dates.Fields {
		if value.DisplayName != nil {
			out[key] = *value.DisplayName
		}
	}
	return out, nil
}

// Keep aliases and dialects, but discard menu labels such as ku-menu-core.
func isDisplayLanguage(code string) bool {
	_, ok := languageNameKey(code)
	return ok
}

func splitStyleData(raw rawDisplayNames, accept func(string) bool) StyledNames {
	out := newStyledNames()
	for key, value := range raw {
		if value == nil {
			continue
		}
		name, style, hasAlt := strings.Cut(key, "-alt-")
		if accept != nil && !accept(name) {
			continue
		}
		if !hasAlt {
			style = displayNameStyleLong
		} else if !isDisplayNameAltStyle(style) {
			continue
		}
		putStyledName(out, style, name, *value)
	}
	return compactStyledNames(out)
}

func splitDateTimeFieldStyleData(raw map[string]string) StyledNames {
	out := newStyledNames()
	for _, code := range ecma402.DateTimeFieldCodes() {
		key := code
		switch code {
		case "weekOfYear":
			key = "week"
		case "timeZoneName":
			key = "zone"
		case "dayPeriod":
			key = "dayperiod"
		}
		if name, ok := raw[key]; ok {
			out.Long[code] = name
		}
		if name, ok := raw[key+"-short"]; ok {
			out.Short[code] = name
		}
		if name, ok := raw[key+"-narrow"]; ok {
			out.Narrow[code] = name
		}
	}
	return compactStyledNames(out)
}

const (
	displayNameStyleLong   = "long"
	displayNameStyleShort  = "short"
	displayNameStyleNarrow = "narrow"
)

func isDisplayNameAltStyle(style string) bool {
	return style == displayNameStyleShort || style == displayNameStyleNarrow
}

func putStyledName(out StyledNames, style, key, value string) {
	switch style {
	case displayNameStyleLong:
		out.Long[key] = value
	case displayNameStyleShort:
		out.Short[key] = value
	case displayNameStyleNarrow:
		out.Narrow[key] = value
	}
}

func newStyledNames() StyledNames {
	return StyledNames{
		Long:   make(map[string]string),
		Short:  make(map[string]string),
		Narrow: make(map[string]string),
	}
}

func compactStyledNames(out StyledNames) StyledNames {
	if len(out.Long) == 0 {
		out.Long = nil
	}
	if len(out.Short) == 0 {
		out.Short = nil
	}
	if len(out.Narrow) == 0 {
		out.Narrow = nil
	}
	return out
}
