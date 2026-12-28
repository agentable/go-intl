package codegen

import (
	"maps"
	"strings"
	"testing"

	"github.com/agentable/go-intl/internal/cldr/displaynames"
	"github.com/agentable/go-intl/internal/pattern"
	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
	"github.com/agentable/go-intl/tools/gen-cldr/extract"
)

// TestDisplayNamesRoundTrip compares the pinned source to lookups through the
// generated tables, including names stored only in a bundled parent.
func TestDisplayNamesRoundTrip(t *testing.T) {
	t.Parallel()

	input := loadRoundTripSource(t)
	data := extract.ExtractDisplayNames(input.source.DisplayNames, input.source.Available)

	for locale, d := range data {
		// Each narrower width inherits names missing from its own table.
		names := make(map[string]string)
		for _, width := range []struct {
			style string
			data  map[string]string
		}{
			{"long", d.Languages.Long},
			{"short", d.Languages.Short},
			{"narrow", d.Languages.Narrow},
		} {
			maps.Copy(names, width.data)
			checkStyleMap(t, locale, "language", width.style, "dialect", names)
			checkStyleMap(t, locale, "language", width.style, "standard", names)
		}
		// Region, script, calendar, and date-time-field names, each over its own
		// blob.
		checkStyled(t, locale, "region", "", d.Territories)
		checkStyled(t, locale, "script", "", d.Scripts)
		checkStyled(t, locale, "calendar", "", d.Calendars)
		checkStyled(t, locale, "dateTimeField", "", d.DateTimeFields)
	}

	// The CLDR parent of zh-Hant is und. Even when zh has a translation,
	// missing names in zh-Hant must stay absent.
	for _, tc := range []struct {
		kind              string
		base, traditional map[string]string
	}{
		{"language", data["zh"].Languages.Long, data["zh-Hant"].Languages.Long},
		{"script", data["zh"].Scripts.Long, data["zh-Hant"].Scripts.Long},
	} {
		for code := range tc.base {
			if _, ok := tc.traditional[code]; ok || strings.Contains(code, "-") {
				continue // A compound code may have a valid composed name.
			}
			if got, ok := displaynames.Of("zh-Hant", tc.kind, "long", "dialect", code, false); ok || got != "" {
				t.Errorf("zh-Hant %s %q = %q, %v, want no translation", tc.kind, code, got, ok)
			}
		}
	}

	// Supported-locale narrow index: sorted-tag order, matching the encoder.
	wantTags := sortedLocaleKeys(data)
	gotTags := displaynames.SupportedLocales()
	assertStringSliceEqual(t, "SupportedLocales", gotTags, wantTags)
}

func TestDisplayNamesCompositionRoundTrip(t *testing.T) {
	t.Parallel()
	input := loadRoundTripSource(t)
	data := extract.ExtractDisplayNames(input.source.DisplayNames, input.source.Available)
	for _, tag := range []string{"en", "zh", "zh-Hant", "zh-Hant-HK"} {
		d := data[tag]
		components := pattern.FormatIndexed(d.LocaleSeparator, d.Scripts.Long["Cyrl"], d.Territories.Long["US"])
		want := pattern.FormatIndexed(d.LocalePattern, d.Languages.Long["en"], components)
		got, ok := displaynames.Of(tag, "language", "long", "standard", "en-Cyrl-US", true)
		if !ok || got != want {
			t.Errorf("%s composition = %q, %t, source expects %q", tag, got, ok, want)
		}
	}
}

// checkStyled asserts that every long/short/narrow code in s resolves back
// through displaynames.Of for the given locale and kind. The aliasing the
// accessor applies for calendar and date-time-field codes means a stored alias
// key (e.g. CLDR "gregorian") would not round-trip under its ECMA-402 spelling;
// those keys are exercised through the calendarAlias/dateTimeFieldAlias path in
// the package-level smoke tests instead, so here we skip the small set of alias
// source keys to keep the identity check exact.
func checkStyled(t *testing.T, locale, kind, languageDisplay string, s cldr.StyledNames) {
	t.Helper()
	checkStyleMap(t, locale, kind, "long", languageDisplay, s.Long)
	checkStyleMap(t, locale, kind, "short", languageDisplay, s.Short)
	checkStyleMap(t, locale, kind, "narrow", languageDisplay, s.Narrow)
}

func checkStyleMap(t *testing.T, locale, kind, style, languageDisplay string, m map[string]string) {
	t.Helper()
	for code, want := range m {
		if languageDisplay == "standard" && strings.Contains(code, "-") {
			continue // Compound names use the locale pattern in standard mode.
		}
		if displayNamesAliasMasks(kind, code) {
			continue
		}
		got, ok := displaynames.Of(locale, kind, style, languageDisplay, code, true)
		if !ok || got != want {
			t.Errorf("Of(%q, %q, %q, %q, %q) = %q (ok=%v), want %q",
				locale, kind, style, languageDisplay, code, got, ok, want)
		}
	}
}

// displayNamesAliasMasks reports whether the accessor would rewrite code before
// lookup, which makes a direct identity check against the stored key invalid.
// The accessor maps a small set of ECMA-402 spellings onto CLDR keys, so the
// reverse (a stored CLDR key queried directly) is the alias target, not the
// source; only the alias target keys are affected.
func displayNamesAliasMasks(kind, code string) bool {
	switch kind {
	case "calendar":
		return code == "gregory" || code == "ethioaa"
	case "dateTimeField":
		return code == "dayPeriod"
	}
	return false
}
