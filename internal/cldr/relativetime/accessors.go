// Hand-written accessor layer for the relativetime domain.

package relativetime

import (
	"maps"

	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
)

// ResolveLocale resolves a tag to its kernel locale handle.
func ResolveLocale(tag string) (Locale, bool) {
	return cldrlocale.ResolveLocale(tag)
}

// FieldsFor returns a caller-owned copy of the relative-time field data for the
// locale, or nil when the locale carries none.
func FieldsFor(loc Locale) RelativeTimeFields {
	fields, ok := fieldsByLocale.Get(loc)
	if !ok {
		return nil
	}
	return cloneFields(fields)
}

// FieldFor returns the read-only RelativeTimeField for (loc, unit, style),
// falling back to "long" when the requested style is absent. Callers must not
// mutate the returned maps.
func FieldFor(loc Locale, unit, style string) (RelativeTimeField, bool) {
	fields, ok := fieldsByLocale.Get(loc)
	if !ok {
		return RelativeTimeField{}, false
	}
	styles := fields[unit]
	if field, ok := styles[style]; ok {
		return field, true
	}
	field, ok := styles["long"]
	return field, ok
}

func cloneFields(fields RelativeTimeFields) RelativeTimeFields {
	if fields == nil {
		return nil
	}
	out := make(RelativeTimeFields, len(fields))
	for unit, styles := range fields {
		out[unit] = cloneStyleFields(styles)
	}
	return out
}

func cloneStyleFields(styles map[string]RelativeTimeField) map[string]RelativeTimeField {
	if styles == nil {
		return nil
	}
	out := make(map[string]RelativeTimeField, len(styles))
	for style, field := range styles {
		out[style] = cloneField(field)
	}
	return out
}

func cloneField(field RelativeTimeField) RelativeTimeField {
	return RelativeTimeField{
		Future:   maps.Clone(field.Future),
		Past:     maps.Clone(field.Past),
		Relative: maps.Clone(field.Relative),
	}
}

// SupportedLocales returns the relative-time-supported locale tags in
// sorted-locale order.
func SupportedLocales() []string {
	return supported.Get()
}
