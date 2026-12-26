package codegen

import (
	"testing"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
)

func TestAppendListPattern(t *testing.T) {
	t.Parallel()

	var e blobEncoder
	appendListPattern(&e, cldr.ListPattern{
		Pair:   "a",
		Start:  "bb",
		Middle: "ccc",
		End:    "dddd",
	})

	assertBytesEqual(t, "appendListPattern() bytes", e.bytes(), []byte{1, 'a', 2, 'b', 'b', 3, 'c', 'c', 'c', 4, 'd', 'd', 'd', 'd'})
}
