package codegen

import (
	"testing"

	"github.com/agentable/go-intl/locale"

	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	"github.com/agentable/go-intl/tools/gen-cldr/extract"
)

// TestLocaleKernelRoundTrip is the production-path round-trip gate for the locale
// kernel domain. It re-derives the locale registry, likely-subtags, script
// directions, numbering, and preference inputs from the real pinned CLDR checkout and asserts that every
// row the encoder wrote is queried back byte-for-byte through the production
// cldrlocale accessors over the committed data.go. It exercises encoder, blob,
// decoder, and accessor as one chain — not internal structures.
//
// The gate is meaningful only when the pinned cldr-json checkout is present
// (after task data / data:fetch); without it the test skips.
func TestLocaleKernelRoundTrip(t *testing.T) {
	t.Parallel()

	input := loadRoundTripSource(t)
	locales := extract.ExtractLocales(input.source.Available)
	likely, err := extract.ExtractLikelySubtags(input.source.LikelySubtags)
	if err != nil {
		t.Fatalf("ExtractLikelySubtags: %v", err)
	}
	numbers := extract.ExtractNumbers(input.source.Numbers, input.source.Available)
	preferences := input.source.Preference

	// Locale registry: index assignment and available tags.
	for i, tag := range locales.Tags {
		loc, ok := cldrlocale.ResolveLocale(tag)
		if !ok {
			t.Errorf("ResolveLocale(%q) = false, want true", tag)
			continue
		}
		if uint16(loc) != uint16(i) {
			t.Errorf("ResolveLocale(%q) = %d, want index %d", tag, loc, i)
		}
	}
	gotTags := cldrlocale.AvailableLocales()
	assertStringSliceEqual(t, "AvailableLocales", gotTags, locales.Tags)

	// Likely-subtags maximize rows.
	for key, triple := range likely.Maximize {
		language, script, region := splitTriple(key)
		lang, scr, reg, ok := cldrlocale.MaximizeSubtags(language, script, region)
		if !ok {
			t.Errorf("MaximizeSubtags(%q) = false, want true", key)
			continue
		}
		if lang != triple.Lang || scr != triple.Script || reg != triple.Region {
			t.Errorf("MaximizeSubtags(%q) = %q, %q, %q; want %q, %q, %q",
				key, lang, scr, reg, triple.Lang, triple.Script, triple.Region)
		}
	}

	// Script directions: UNKNOWN and missing source values never enter the
	// source map, so every encoded row has a production accessor result.
	for script, rtl := range input.source.ScriptDirections {
		got, ok := cldrlocale.TextDirection(script)
		if !ok {
			t.Errorf("TextDirection(%q) = false, want true", script)
			continue
		}
		want := "ltr"
		if rtl {
			want = "rtl"
		}
		if got != want {
			t.Errorf("TextDirection(%q) = %q, want %q", script, got, want)
		}
	}

	// Numbering overrides: every non-latn locale resolves to its system; every
	// other locale defaults to latn.
	for _, tag := range locales.Tags {
		loc, ok := cldrlocale.ResolveLocale(tag)
		if !ok {
			continue
		}
		want := numbers[tag].DefaultNumberingSystem
		if want == "" {
			want = "latn"
		}
		if got := loc.DefaultNumberingSystem(); got != want {
			t.Errorf("%q DefaultNumberingSystem = %q, want %q", tag, got, want)
		}
	}

	// Preference rows.
	for region, values := range preferences.HourCycle {
		got := cldrlocale.HourCyclePreference("", region)
		checkStringSliceEqual(t, "HourCyclePreference("+region+")", got, values)
	}
	for region, values := range preferences.Calendar {
		got := cldrlocale.CalendarPreference(region)
		checkStringSliceEqual(t, "CalendarPreference("+region+")", got, values)
		if !cldrlocale.HasCalendarPreference(region) {
			t.Errorf("HasCalendarPreference(%q) = false, want true", region)
		}
	}
	for region, week := range preferences.Week {
		if got := uint64(cldrlocale.FirstDayOfWeek(region)); got != weekdayOrdinal(week.FirstDay) {
			t.Errorf("FirstDayOfWeek(%q) = %d, want %d", region, got, weekdayOrdinal(week.FirstDay))
		}
		start, end := cldrlocale.Weekend(region)
		if uint64(start) != weekdayOrdinal(week.WeekendStart) || uint64(end) != weekdayOrdinal(week.WeekendEnd) {
			t.Errorf("Weekend(%q) = %d,%d; want %d,%d", region, start, end,
				weekdayOrdinal(week.WeekendStart), weekdayOrdinal(week.WeekendEnd))
		}
		if got := cldrlocale.MinimalDaysInFirstWeek(region); got != week.MinDays {
			t.Errorf("MinimalDaysInFirstWeek(%q) = %d, want %d", region, got, week.MinDays)
		}
		if !cldrlocale.HasWeekPreference(region) {
			t.Errorf("HasWeekPreference(%q) = false, want true", region)
		}
	}
}

func TestLocaleNumberingOverrideLocales(t *testing.T) {
	t.Parallel()

	numbers := extract.Numbers{
		"ar":  {DefaultNumberingSystem: "arabext"},
		"en":  {DefaultNumberingSystem: "latn"},
		"fr":  {DefaultNumberingSystem: "arab"},
		"und": {},
	}
	got := localeNumberingOverrideLocales(numbers)
	want := []string{"ar", "fr"}
	assertStringSliceEqual(t, "localeNumberingOverrideLocales()", got, want)
}

func TestEncodeLocaleKernelReturnsErrorsForMissingNumberingLocale(t *testing.T) {
	t.Parallel()

	input := RuntimeInput{
		Locales: extract.Locales{Tags: []string{"und", "en"}},
		Numbers: extract.Numbers{
			"fr": {DefaultNumberingSystem: "arab"},
		},
	}
	_, err := encodeLocaleKernel(input)
	assertErrorContains(t, "encodeLocaleKernel()", err, `locale "fr" missing from kernel locale registry`)
}

func TestPackLikelySubtags(t *testing.T) {
	t.Parallel()

	langDict, scriptDict, regionDict, bareTable, compoundTable, err := encodeLikelySubtagsPacked(map[string]extract.SubtagTriple{
		"en":      {Lang: "en", Script: "Latn", Region: "US"},
		"zh-Hant": {Lang: "zh", Script: "Hant", Region: "TW"},
	})
	if err != nil {
		t.Fatalf("encodeLikelySubtagsPacked() error = %v", err)
	}
	if len(langDict) == 0 || len(scriptDict) == 0 || len(regionDict) == 0 || len(bareTable) == 0 || len(compoundTable) == 0 {
		t.Fatalf("encodeLikelySubtagsPacked() empty table: lang=%d script=%d region=%d bare=%d compound=%d",
			len(langDict), len(scriptDict), len(regionDict), len(bareTable), len(compoundTable))
	}
}

func splitTriple(key string) (language, script, region string) {
	parts := splitDash(key)
	if len(parts) > 0 {
		language = parts[0]
	}
	if len(parts) > 1 {
		if len(parts[1]) == 4 {
			script = parts[1]
		} else {
			region = parts[1]
		}
	}
	if len(parts) > 2 {
		region = parts[2]
	}
	return language, script, region
}

func splitDash(s string) []string {
	var out []string
	start := 0
	for i := range len(s) {
		if s[i] == '-' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	out = append(out, s[start:])
	return out
}

func TestLocaleMinimizeSupportedProfile(t *testing.T) {
	t.Parallel()
	input := loadRoundTripSource(t)
	for _, tag := range input.profile {
		loc, err := locale.Parse(tag)
		if err != nil {
			t.Errorf("Parse(%q): %v", tag, err)
			continue
		}
		min := loc.Minimize()
		if got, want := min.Maximize().BaseName(), loc.Maximize().BaseName(); got != want {
			t.Errorf("%s minimizes to %s: maximal LSR = %s, want %s", tag, min, got, want)
		}
		if got := min.Minimize(); !got.Equal(min) {
			t.Errorf("%s: minimize(%s) = %s", tag, min, got)
		}
	}
}
