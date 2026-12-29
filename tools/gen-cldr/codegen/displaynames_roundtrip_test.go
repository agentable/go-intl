package codegen

import (
	"maps"
	"strings"
	"testing"

	dn "github.com/agentable/go-intl/displaynames"
	"github.com/agentable/go-intl/internal/cldr/displaynames"
	"github.com/agentable/go-intl/internal/ecma402"
	"github.com/agentable/go-intl/internal/localeid"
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
		checkStyled(t, locale, "region", d.Territories)
		checkStyled(t, locale, "script", d.Scripts)
		checkStyled(t, locale, "calendar", d.Calendars)
		checkDateTimeFields(t, locale, d.DateTimeFields)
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

// Exercise all public field codes, including the three with different CLDR keys.
func checkDateTimeFields(t *testing.T, locale string, fields cldr.StyledNames) {
	t.Helper()
	for _, width := range []struct {
		style dn.Style
		names map[string]string
	}{
		{dn.LongStyle, fields.Long},
		{dn.ShortStyle, fields.Short},
		{dn.NarrowStyle, fields.Narrow},
	} {
		names, err := dn.New(locale, dn.DateTimeField, dn.Options{Style: width.style, Fallback: dn.NoneFallback})
		if err != nil {
			t.Fatal(err)
		}
		for _, code := range ecma402.DateTimeFieldCodes() {
			want, exists := width.names[code]
			if !exists {
				t.Errorf("missing source field %s/%s/%s", locale, width.style, code)
				continue
			}
			if got, ok, err := names.Of(code); err != nil || !ok || got != want {
				t.Errorf("%s/%s Of(%q) = %q, %t, %v, want %q", locale, width.style, code, got, ok, err, want)
			}
		}
	}
}

func checkStyled(t *testing.T, locale, kind string, s cldr.StyledNames) {
	t.Helper()
	checkStyleMap(t, locale, kind, "long", "", s.Long)
	checkStyleMap(t, locale, kind, "short", "", s.Short)
	checkStyleMap(t, locale, kind, "narrow", "", s.Narrow)
}

func checkStyleMap(t *testing.T, locale, kind, style, languageDisplay string, m map[string]string) {
	t.Helper()
	for code, want := range m {
		if languageDisplay == "standard" && strings.Contains(code, "-") {
			continue // Compound names use the locale pattern in standard mode.
		}
		// Calendar aliases are looked up under their CLDR keys.
		if kind == "calendar" && localeid.CalendarDisplayNameKey(code) != code {
			continue
		}
		got, ok := displaynames.Of(locale, kind, style, languageDisplay, code, true)
		if !ok || got != want {
			t.Errorf("Of(%q, %q, %q, %q, %q) = %q (ok=%v), want %q",
				locale, kind, style, languageDisplay, code, got, ok, want)
		}
	}
}
