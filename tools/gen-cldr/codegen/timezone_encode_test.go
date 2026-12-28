package codegen

import (
	"maps"
	"testing"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
	"github.com/agentable/go-intl/tools/gen-cldr/extract"
	"github.com/agentable/go-intl/tools/gen-cldr/tzdb"
)

func TestAppendMetazoneNames(t *testing.T) {
	t.Parallel()

	var e blobEncoder
	appendMetazoneNames(&e, cldr.MetazoneNames{
		LongGeneric:   "a",
		LongStandard:  "bb",
		LongDaylight:  "ccc",
		ShortGeneric:  "dddd",
		ShortStandard: "eeeee",
		ShortDaylight: "ffffff",
	})

	assertBytesEqual(t, "appendMetazoneNames() bytes", e.bytes(), []byte{
		0x3f,
		1, 'a',
		2, 'b', 'b',
		3, 'c', 'c', 'c',
		4, 'd', 'd', 'd', 'd',
		5, 'e', 'e', 'e', 'e', 'e',
		6, 'f', 'f', 'f', 'f', 'f', 'f',
	})
}

func TestMetazoneNameLocalesOwnsNameLocaleUnion(t *testing.T) {
	t.Parallel()

	data := extract.Metazones{
		Names: map[string]map[string]cldr.MetazoneNames{
			"fr": nil,
			"en": nil,
		},
		ZoneNames: map[string]map[string]cldr.MetazoneNames{
			"de": nil,
			"en": nil,
		},
		ExemplarCities: map[string]map[string]string{
			"ja": nil,
			"fr": nil,
		},
	}

	got := metazoneNameLocales(data)
	want := []string{"de", "en", "fr", "ja"}
	assertStringSliceEqual(t, "metazoneNameLocales()", got, want)
}

func TestTimeZoneLocations(t *testing.T) {
	t.Parallel()

	input := RuntimeInput{
		Metazones: extract.Metazones{
			Formats: map[string]cldr.TimeZoneFormats{"en": {}},
			ExemplarCities: map[string]map[string]string{
				"en": {"Europe/London": "London", "Antarctica/Troll": "Troll", "Europe/Tirane": "Tirana", "Shared": "Shared city"},
			},
		},
		TimeZoneRegions: []tzdb.Region{
			{Code: "GB", Zones: []string{"Europe/London"}},
			{Code: "IN", Zones: []string{"Asia/Kolkata"}},
			{Code: "AL", Zones: []string{"Europe/Tirane"}},
			{Code: "AQ", Zones: []string{"Antarctica/Troll", "Antarctica/Casey"}},
			{Code: "AA", Zones: []string{"Shared"}},
			{Code: "BB", Zones: []string{"Shared"}},
		},
		TimeZoneDisplayKeys: map[string]string{"Asia/Kolkata": "Asia/Calcutta"},
		DisplayNames: extract.DisplayNames{
			"en": {Territories: cldr.StyledNames{Long: map[string]string{
				"GB": "United Kingdom", "AQ": "Antarctica", "IN": "India", "AA": "A", "BB": "B",
			}}},
		},
	}
	want := map[string]string{
		"Europe/London": "United Kingdom", "Asia/Calcutta": "India", "Antarctica/Troll": "Troll",
		"Europe/Tirane": "Tirana", "Shared": "Shared city",
	}
	if got := timeZoneLocations(input)["en"]; !maps.Equal(got, want) {
		t.Errorf("location names = %v, want %v", got, want)
	}
	if got := input.Metazones.ExemplarCities["en"]["Europe/London"]; got != "London" {
		t.Errorf("source exemplar city changed to %q", got)
	}
}
