package codegen

import (
	"testing"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
	"github.com/agentable/go-intl/tools/gen-cldr/extract"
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
