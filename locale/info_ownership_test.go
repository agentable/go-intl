package locale_test

import (
	"slices"
	"testing"

	"github.com/agentable/go-intl/internal/intltest"
)

func TestCalendarsReturnsOnlyActiveCalendars(t *testing.T) {
	t.Parallel()

	supported := []string{"gregory", "iso8601"}
	for _, tag := range []string{"en-US", "en-US-u-rg-thzzzz", "ar-EG", "ja-JP"} {
		t.Run(tag, func(t *testing.T) {
			t.Parallel()
			for _, calendar := range intltest.Locale(t, tag).Calendars() {
				if !slices.Contains(supported, calendar) {
					t.Fatalf("Calendars(%q) contains unsupported calendar %q; supported=%v", tag, calendar, supported)
				}
			}
		})
	}
}

func TestLocaleInfoReturnIndependentSlices(t *testing.T) {
	t.Parallel()
	loc := intltest.Locale(t, "en-US")
	de := intltest.Locale(t, "de-DE-u-co-phonebk")

	cases := []struct {
		name string
		get  func() []string
	}{
		{"Calendars", loc.Calendars},
		{"Collations", de.Collations},
		{"HourCycles", loc.HourCycles},
		{"NumberingSystems", loc.NumberingSystems},
		{"TimeZones", loc.TimeZones},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			first := tc.get()
			if len(first) == 0 {
				t.Skipf("%s returned empty slice for en-US; mutation invariant trivially holds", tc.name)
			}
			snapshot := slices.Clone(first)
			first[0] = "__mutated__"
			second := tc.get()
			if slices.Equal(second, first) {
				t.Fatalf("%s second call reflects in-place mutation: %v", tc.name, second)
			}
			if !slices.Equal(second, snapshot) {
				t.Fatalf("%s second call diverged from snapshot:\n got=%v\n want=%v", tc.name, second, snapshot)
			}
		})
	}
}
