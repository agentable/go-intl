package codegen

import (
	"testing"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
)

func TestAppendRelativeTimeField(t *testing.T) {
	t.Parallel()

	var e blobEncoder
	appendRelativeTimeField(&e, cldr.RelativeTimeField{
		Future:   map[string]string{"one": "a"},
		Past:     map[string]string{"other": "bb"},
		Relative: map[string]string{"0": "ccc"},
	})

	want := []byte{
		1, 3, 'o', 'n', 'e', 1, 'a',
		1, 5, 'o', 't', 'h', 'e', 'r', 2, 'b', 'b',
		1, 1, '0', 3, 'c', 'c', 'c',
	}
	assertBytesEqual(t, "appendRelativeTimeField() bytes", e.bytes(), want)
}
