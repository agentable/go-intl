package cldr

import (
	"encoding/json/v2"
	"fmt"
	"path/filepath"
	"strings"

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

func loadDisplayNames(root string, locales []string, calendarKeys map[string]bool) (map[string]DisplayNames, error) {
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
	parents, err := readDisplayNameParents(root)
	if err != nil {
		return nil, err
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

// Only the ordinary CLDR parent map applies to display names. An explicit
// parent of und ends inheritance even if a shorter tag has data.
type displayNameParents map[string]string

func (parents displayNameParents) next(tag string) string {
	parent, ok := parents[tag]
	if !ok {
		return parentLocale(tag)
	}
	if parent == undefinedLocale {
		return ""
	}
	return parent
}

func readDisplayNameParents(root string) (displayNameParents, error) {
	path := filepath.Join(root, "cldr-core", "supplemental", "parentLocales.json")
	raw, err := readRequiredFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Supplemental struct {
			ParentLocales struct {
				ParentLocale displayNameParents `json:"parentLocale"`
			} `json:"parentLocales"`
		} `json:"supplemental"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	parents := doc.Supplemental.ParentLocales.ParentLocale
	if len(parents) == 0 {
		return nil, fmt.Errorf("%s missing parentLocale map", path)
	}
	for child, parent := range parents {
		if child == "" || parent == "" {
			return nil, fmt.Errorf("%s invalid parent locale %q for %q", path, parent, child)
		}
		seen := make(map[string]bool)
		for tag := child; tag != ""; tag = parents.next(tag) {
			if seen[tag] {
				return nil, fmt.Errorf("%s parent locale cycle at %q", path, tag)
			}
			seen[tag] = true
		}
	}
	return parents, nil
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
		Languages:       splitStyleData(languages),
		Territories:     splitStyleData(territories),
		Scripts:         splitStyleData(scripts),
		Calendars:       calendars,
		DateTimeFields:  splitDateTimeFieldStyleData(dateTimeFields),
		LocalePattern:   pattern,
		LocaleSeparator: separator,
		Variants:        splitStyleData(variants),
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
		calendars = splitStyleDataForKeys(data.Types.Calendar, calendarKeys)
	}
	if len(calendars.Long)+len(calendars.Short)+len(calendars.Narrow) == 0 {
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

func splitStyleData(raw rawDisplayNames) StyledNames {
	return splitStyleDataForKeys(raw, nil)
}

func splitStyleDataForKeys(raw rawDisplayNames, keys map[string]bool) StyledNames {
	out := newStyledNames()
	for key, value := range raw {
		if value == nil {
			continue
		}
		name, style, hasAlt := strings.Cut(key, "-alt-")
		if keys != nil && !keys[name] {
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
	for key, value := range raw {
		base, suffix, hasSuffix := strings.Cut(key, "-")
		field := dateTimeFieldLookupCode(base)
		style := displayNameStyleLong
		if hasSuffix {
			if !isDisplayNameAltStyle(suffix) {
				continue
			}
			style = suffix
		}
		putStyledName(out, style, field, value)
	}
	return compactStyledNames(out)
}

func dateTimeFieldLookupCode(code string) string {
	switch code {
	case "week":
		return "weekOfYear"
	case "zone":
		return "timeZoneName"
	default:
		return code
	}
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
