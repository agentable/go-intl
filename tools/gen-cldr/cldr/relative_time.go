package cldr

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type RelativeTimeFields map[string]map[string]RelativeTimeField

type RelativeTimeField struct {
	Future   map[string]string
	Past     map[string]string
	Relative map[string]string
}

// ValidateRelativeTimeFields checks the inherited fields before rendering runtime data.
func ValidateRelativeTimeFields(data map[string]RelativeTimeFields) error {
	for _, locale := range slices.Sorted(maps.Keys(data)) {
		for _, key := range &relativeTimeFieldKeys {
			field, ok := data[locale][key.unit][key.style]
			if !ok && key.style != "long" {
				// Only an absent style inherits the complete long field.
				continue
			}
			if field.Future["other"] == "" {
				return fmt.Errorf("relative time %s %s %s future: missing other pattern", locale, key.unit, key.style)
			}
			if field.Past["other"] == "" {
				return fmt.Errorf("relative time %s %s %s past: missing other pattern", locale, key.unit, key.style)
			}
		}
	}
	return nil
}

func loadRelativeTimeFields(root string, locales []string, parents localeParents) (map[string]RelativeTimeFields, error) {
	loaded := make(map[string]RelativeTimeFields)
	for _, locale := range locales {
		if locale == undefinedLocale {
			continue
		}
		path := filepath.Join(root, "cldr-dates-full", "main", locale, "dateFields.json")
		raw, ok, err := readOptionalFile(path)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		var doc struct {
			Main map[string]struct {
				Dates struct {
					Fields map[string]map[string]jsontext.Value `json:"fields"`
				} `json:"dates"`
			} `json:"main"`
		}
		if err := json.Unmarshal(raw, &doc); err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		body, ok := doc.Main[locale]
		if !ok {
			return nil, fmt.Errorf("dateFields body missing for %s", locale)
		}
		if body.Dates.Fields == nil {
			return nil, fmt.Errorf("dateFields data missing for %s", locale)
		}
		fields, err := parseRelativeTimeFields(body.Dates.Fields)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		if len(fields) > 0 {
			loaded[locale] = fields
		}
	}
	return inheritedLocaleData(locales, loaded, parents)
}

func parseRelativeTimeFields(raw map[string]map[string]jsontext.Value) (RelativeTimeFields, error) {
	out := make(RelativeTimeFields)
	for _, key := range &relativeTimeFieldKeys {
		rawField, ok := raw[key.cldr]
		if !ok {
			continue
		}
		field, err := parseRelativeTimeField(rawField)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key.cldr, err)
		}
		if out[key.unit] == nil {
			out[key.unit] = make(map[string]RelativeTimeField)
		}
		out[key.unit][key.style] = field
	}
	return out, nil
}

func parseRelativeTimeField(raw map[string]jsontext.Value) (RelativeTimeField, error) {
	future, err := relativeTimePatternMap(raw["relativeTime-type-future"])
	if err != nil {
		return RelativeTimeField{}, fmt.Errorf("future: %w", err)
	}
	past, err := relativeTimePatternMap(raw["relativeTime-type-past"])
	if err != nil {
		return RelativeTimeField{}, fmt.Errorf("past: %w", err)
	}
	field := RelativeTimeField{
		Future:   future,
		Past:     past,
		Relative: make(map[string]string),
	}
	for key, value := range raw {
		relativeKey, ok, err := relativeLiteralKeyFromField(key)
		if err != nil {
			return RelativeTimeField{}, fmt.Errorf("parse %s: %w", key, err)
		}
		if !ok {
			continue
		}
		var literal string
		if err := json.Unmarshal(value, &literal); err != nil {
			return RelativeTimeField{}, err
		}
		if literal == "" {
			return RelativeTimeField{}, fmt.Errorf("%s empty", key)
		}
		field.Relative[relativeKey] = literal
	}
	if len(field.Relative) == 0 {
		field.Relative = nil
	}
	return field, nil
}

func relativeLiteralKeyFromField(field string) (string, bool, error) {
	key, ok := strings.CutPrefix(field, "relative-type-")
	if !ok {
		return "", false, nil
	}
	value, err := strconv.ParseFloat(key, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return "", true, fmt.Errorf("invalid relative literal key %q: expected finite numeric key", key)
	}
	// Match lookupLiteral, which uses fixed-point keys and folds both zeros to "0".
	if key == "-0" || key != strconv.FormatFloat(value, 'f', -1, 64) {
		return "", true, fmt.Errorf("noncanonical relative literal key %q", key)
	}
	return key, true, nil
}

func relativeTimePatternMap(raw jsontext.Value) (map[string]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var patterns map[string]string
	if err := json.Unmarshal(raw, &patterns); err != nil {
		return nil, err
	}
	out := make(map[string]string, len(patterns))
	for key, value := range patterns {
		plural, ok, err := pluralCategoryFromField(key, "relativeTimePattern-count-")
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", key, err)
		}
		if !ok {
			continue
		}
		if value == "" {
			return nil, fmt.Errorf("%s empty", key)
		}
		for literal := range strings.SplitSeq(value, "{0}") {
			if strings.ContainsAny(literal, "{}") {
				return nil, fmt.Errorf("%s invalid pattern %q: unexpected placeholder or brace", key, value)
			}
		}
		out[plural] = value
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

type relativeTimeFieldKey struct {
	cldr  string
	unit  string
	style string
}

var relativeTimeFieldKeys = [...]relativeTimeFieldKey{
	{cldr: "second", unit: "second", style: "long"},
	{cldr: "second-short", unit: "second", style: "short"},
	{cldr: "second-narrow", unit: "second", style: "narrow"},
	{cldr: "minute", unit: "minute", style: "long"},
	{cldr: "minute-short", unit: "minute", style: "short"},
	{cldr: "minute-narrow", unit: "minute", style: "narrow"},
	{cldr: "hour", unit: "hour", style: "long"},
	{cldr: "hour-short", unit: "hour", style: "short"},
	{cldr: "hour-narrow", unit: "hour", style: "narrow"},
	{cldr: "day", unit: "day", style: "long"},
	{cldr: "day-short", unit: "day", style: "short"},
	{cldr: "day-narrow", unit: "day", style: "narrow"},
	{cldr: "week", unit: "week", style: "long"},
	{cldr: "week-short", unit: "week", style: "short"},
	{cldr: "week-narrow", unit: "week", style: "narrow"},
	{cldr: "month", unit: "month", style: "long"},
	{cldr: "month-short", unit: "month", style: "short"},
	{cldr: "month-narrow", unit: "month", style: "narrow"},
	{cldr: "quarter", unit: "quarter", style: "long"},
	{cldr: "quarter-short", unit: "quarter", style: "short"},
	{cldr: "quarter-narrow", unit: "quarter", style: "narrow"},
	{cldr: "year", unit: "year", style: "long"},
	{cldr: "year-short", unit: "year", style: "short"},
	{cldr: "year-narrow", unit: "year", style: "narrow"},
}
