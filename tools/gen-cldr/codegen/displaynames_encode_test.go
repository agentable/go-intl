package codegen

import (
	"testing"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
)

func TestEncodeIndexedStyledNames(t *testing.T) {
	t.Parallel()

	keyIndex := keyIndexMap([]string{"aa", "bb", "cc"})
	var e blobEncoder
	encodeIndexedStyledNames(&e, cldr.StyledNames{
		Long:   map[string]string{"aa": "A"},
		Short:  map[string]string{"bb": "B"},
		Narrow: map[string]string{"cc": "C"},
	}, keyIndex)

	want := []byte{
		1, 0, 1, 'A',
		1, 1, 1, 'B',
		1, 2, 1, 'C',
	}
	assertBytesEqual(t, "encodeIndexedStyledNames() bytes", e.bytes(), want)
}
