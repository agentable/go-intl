package intl_test

import (
	"encoding/json/v2"
	"os"
	"slices"
	"strings"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/datetimeformat"
	"github.com/agentable/go-intl/displaynames"
	"github.com/agentable/go-intl/durationformat"
	cldrcurrency "github.com/agentable/go-intl/internal/cldr/currency"
	cldrdate "github.com/agentable/go-intl/internal/cldr/date"
	cldrdisplaynames "github.com/agentable/go-intl/internal/cldr/displaynames"
	cldrlist "github.com/agentable/go-intl/internal/cldr/list"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
	cldrplural "github.com/agentable/go-intl/internal/cldr/plural"
	cldrrelativetime "github.com/agentable/go-intl/internal/cldr/relativetime"
	cldrunit "github.com/agentable/go-intl/internal/cldr/unit"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/internal/testcontract"
	"github.com/agentable/go-intl/internal/tz"
	tzregistry "github.com/agentable/go-intl/internal/tz/registry"
	"github.com/agentable/go-intl/internal/unitid"
	"github.com/agentable/go-intl/listformat"
	"github.com/agentable/go-intl/locale"
	"github.com/agentable/go-intl/numberformat"
	"github.com/agentable/go-intl/pluralrules"
	"github.com/agentable/go-intl/relativetimeformat"
)

func TestSupportedLocalesOfMatchesCapabilityAccessors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		supported []string
		filter    func(locale.List) (locale.List, error)
	}{
		{
			name:      "NumberFormat",
			supported: cldrnumber.SupportedLocales(),
			filter: func(requested locale.List) (locale.List, error) {
				return numberformat.SupportedLocalesOf(requested, intl.Lookup)
			},
		},
		{
			name:      "DateTimeFormat",
			supported: cldrdate.SupportedLocales(),
			filter: func(requested locale.List) (locale.List, error) {
				return datetimeformat.SupportedLocalesOf(requested, intl.Lookup)
			},
		},
		{
			name:      "PluralRules",
			supported: cldrplural.SupportedLocales(),
			filter: func(requested locale.List) (locale.List, error) {
				return pluralrules.SupportedLocalesOf(requested, intl.Lookup)
			},
		},
		{
			name:      "ListFormat",
			supported: cldrlist.SupportedLocales(),
			filter: func(requested locale.List) (locale.List, error) {
				return listformat.SupportedLocalesOf(requested, intl.Lookup)
			},
		},
		{
			name:      "RelativeTimeFormat",
			supported: relativeTimeSupportedLocaleContract(),
			filter: func(requested locale.List) (locale.List, error) {
				return relativetimeformat.SupportedLocalesOf(requested, intl.Lookup)
			},
		},
		{
			name:      "DurationFormat",
			supported: durationSupportedLocaleContract(),
			filter: func(requested locale.List) (locale.List, error) {
				return durationformat.SupportedLocalesOf(requested, intl.Lookup)
			},
		},
		{
			name:      "DisplayNames",
			supported: cldrdisplaynames.SupportedLocales(),
			filter: func(requested locale.List) (locale.List, error) {
				return displaynames.SupportedLocalesOf(requested, intl.Lookup)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			requested := localeListFromSupportedTags(t, tt.supported)
			got, err := tt.filter(requested)
			if err != nil {
				t.Fatalf("SupportedLocalesOf(all supported locales) error = %v", err)
			}
			want := requested.Strings()
			testcontract.AssertLocaleListStrings(t, "SupportedLocalesOf(all supported locales)", got, want)
		})
	}
}

func TestSupportedLocalesConstructFormatters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		supported []string
		construct func(locale.List) error
	}{
		{
			name:      "NumberFormat",
			supported: cldrnumber.SupportedLocales(),
			construct: func(locales locale.List) error {
				_, err := numberformat.NewForLocales(locales, numberformat.Options{})
				return err
			},
		},
		{
			name:      "DateTimeFormat",
			supported: cldrdate.SupportedLocales(),
			construct: func(locales locale.List) error {
				_, err := datetimeformat.NewForLocales(locales, datetimeformat.Options{})
				return err
			},
		},
		{
			name:      "PluralRules",
			supported: cldrplural.SupportedLocales(),
			construct: func(locales locale.List) error {
				_, err := pluralrules.NewForLocales(locales, pluralrules.Options{})
				return err
			},
		},
		{
			name:      "ListFormat",
			supported: cldrlist.SupportedLocales(),
			construct: func(locales locale.List) error {
				_, err := listformat.NewForLocales(locales, listformat.Options{})
				return err
			},
		},
		{
			name:      "RelativeTimeFormat",
			supported: relativeTimeSupportedLocaleContract(),
			construct: func(locales locale.List) error {
				_, err := relativetimeformat.NewForLocales(locales, relativetimeformat.Options{})
				return err
			},
		},
		{
			name:      "DurationFormat",
			supported: durationSupportedLocaleContract(),
			construct: func(locales locale.List) error {
				_, err := durationformat.NewForLocales(locales, durationformat.Options{})
				return err
			},
		},
		{
			name:      "DisplayNames",
			supported: cldrdisplaynames.SupportedLocales(),
			construct: func(locales locale.List) error {
				_, err := displaynames.NewForLocales(locales, displaynames.Language, displaynames.Options{})
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			for _, tag := range tt.supported {
				t.Run(tag, func(t *testing.T) {
					t.Parallel()

					locales := locale.List{intltest.Locale(t, tag)}
					if err := tt.construct(locales); err != nil {
						t.Fatalf("%s.NewForLocales(%q) error = %v", tt.name, tag, err)
					}
				})
			}
		})
	}
}

func TestSupportedValuesMatchInternalAccessors(t *testing.T) {
	t.Parallel()

	tests := supportedValueTests()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.values()
			if !slices.Equal(got, tt.want()) {
				t.Fatalf("%s supported values = %v, want %v", tt.name, got, tt.want())
			}
		})
	}
}

func TestSupportedValuesReturnFreshSlices(t *testing.T) {
	t.Parallel()

	for _, tt := range supportedValueTests() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			testcontract.AssertOptionalStringSliceReturnsCopy(t, tt.name, tt.values)
		})
	}
}

func TestSupportedValuesAreSortedUnique(t *testing.T) {
	t.Parallel()

	for _, tt := range supportedValueTests() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			values := tt.values()
			testcontract.AssertStringSliceSortedUnique(t, tt.name, values)
		})
	}
}

func TestSupportedTimeZonesHaveCanonicalLoadableLocations(t *testing.T) {
	t.Parallel()

	for _, name := range datetimeformat.SupportedTimeZones() {
		t.Run(strings.ReplaceAll(name, "/", "_"), func(t *testing.T) {
			t.Parallel()

			if canonical := tz.CanonicalLink(name); canonical != name {
				t.Fatalf("SupportedTimeZones contains non-canonical zone %q; canonical link is %q", name, canonical)
			}
			if _, err := tz.Resolve(name); err != nil {
				t.Fatalf("SupportedTimeZones contains unloadable zone %q: %v", name, err)
			}
		})
	}
}

func TestSupportedValuesAreBackedByConstructors(t *testing.T) {
	t.Parallel()

	en := locale.List{intltest.Locale(t, "en-US")}

	for _, calendar := range datetimeformat.SupportedCalendars() {
		t.Run("calendar/"+calendar, func(t *testing.T) {
			t.Parallel()

			_, err := datetimeformat.NewForLocales(en, datetimeformat.Options{Calendar: calendar})
			if err != nil {
				t.Fatalf("DateTimeFormat calendar %q error = %v", calendar, err)
			}
		})
	}

	for _, currency := range numberformat.SupportedCurrencies() {
		t.Run("currency/"+currency, func(t *testing.T) {
			t.Parallel()

			_, err := numberformat.NewForLocales(en, numberformat.Options{
				Style:    numberformat.CurrencyStyle,
				Currency: currency,
			})
			if err != nil {
				t.Fatalf("NumberFormat currency %q error = %v", currency, err)
			}
		})
	}

	for _, numberingSystem := range numberformat.SupportedNumberingSystems() {
		t.Run("numberingSystem/"+numberingSystem, func(t *testing.T) {
			t.Parallel()

			_, err := numberformat.NewForLocales(en, numberformat.Options{NumberingSystem: numberingSystem})
			if err != nil {
				t.Fatalf("NumberFormat numberingSystem %q error = %v", numberingSystem, err)
			}
		})
	}

	for _, timeZone := range datetimeformat.SupportedTimeZones() {
		t.Run("timeZone/"+strings.ReplaceAll(timeZone, "/", "_"), func(t *testing.T) {
			t.Parallel()

			_, err := datetimeformat.NewForLocales(en, datetimeformat.Options{TimeZone: timeZone})
			if err != nil {
				t.Fatalf("DateTimeFormat timeZone %q error = %v", timeZone, err)
			}
		})
	}

	for _, unit := range numberformat.SupportedUnits() {
		t.Run("unit/"+unit, func(t *testing.T) {
			t.Parallel()

			_, err := numberformat.NewForLocales(en, numberformat.Options{
				Style: numberformat.UnitStyle,
				Unit:  unit,
			})
			if err != nil {
				t.Fatalf("NumberFormat unit %q error = %v", unit, err)
			}
		})
	}
}

type supportedValueTest struct {
	name   string
	values func() []string
	want   func() []string
}

func supportedValueTests() []supportedValueTest {
	return []supportedValueTest{
		{name: "calendar", values: datetimeformat.SupportedCalendars, want: cldrdate.SupportedCalendars},
		{name: "currency", values: numberformat.SupportedCurrencies, want: cldrcurrency.SupportedCodes},
		{name: "numberingSystem", values: numberformat.SupportedNumberingSystems, want: cldrnumber.SupportedNumberingSystems},
		{name: "timeZone", values: datetimeformat.SupportedTimeZones, want: tzregistry.SupportedTimeZones},
		{name: "unit", values: numberformat.SupportedUnits, want: unitid.SanctionedSimpleUnitIdentifiers},
	}
}

func TestNodeSupportedValuesWitnessIsReferenceOnly(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("testdata/native/node-v26/supported-values.json")
	if err != nil {
		t.Fatal(err)
	}
	var witness struct {
		Source   string              `json:"source"`
		Versions map[string]string   `json:"versions"`
		Values   map[string][]string `json:"values"`
	}
	if err := json.Unmarshal(data, &witness); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(witness.Source, "node:v26.") {
		t.Fatalf("native supported-values source = %q, want node v26 witness", witness.Source)
	}
	for _, key := range []string{"node", "v8", "icu", "cldr", "tz"} {
		if witness.Versions[key] == "" {
			t.Fatalf("native supported-values witness missing %q version", key)
		}
	}
	if !slices.Contains(witness.Values["calendar"], "buddhist") {
		t.Fatal("native supported-values witness must record Node's broader calendar support")
	}
	if slices.Contains(datetimeformat.SupportedCalendars(), "buddhist") {
		t.Fatal("go-intl must not mirror Node calendar values until DateTimeFormat can format them truthfully")
	}
}

func TestLocaleInfoCalendarsMatchSupportedCalendars(t *testing.T) {
	t.Parallel()

	supported := cldrdate.SupportedCalendars()
	for _, tag := range []string{"en", "en-US", "ar-SA", "ja-JP", "th-TH"} {
		loc := intltest.Locale(t, tag)
		for _, cal := range loc.Calendars() {
			if !slices.Contains(supported, cal) {
				t.Fatalf("locale.Parse(%q).Calendars() returned %q, not in cldrdate.SupportedCalendars() %v", tag, cal, supported)
			}
		}
	}
}

func localeListFromSupportedTags(t *testing.T, tags []string) locale.List {
	t.Helper()

	locales, err := locale.ParseList(tags...)
	if err != nil {
		t.Fatalf("parse supported locale tags: %v", err)
	}
	return locales
}

func relativeTimeSupportedLocaleContract() []string {
	return cldrlocale.IntersectSupportedLocales(
		cldrrelativetime.SupportedLocales(),
		cldrnumber.SupportedLocales(),
		cldrplural.SupportedLocales(),
	)
}

func durationSupportedLocaleContract() []string {
	return cldrlocale.IntersectSupportedLocales(
		cldrnumber.SupportedLocales(),
		cldrlist.SupportedLocales(),
		cldrplural.SupportedLocales(),
		cldrunit.SupportedLocales(),
	)
}
