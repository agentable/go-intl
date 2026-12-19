package codegen

import (
	"testing"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
)

func TestAppendCurrencyFraction(t *testing.T) {
	t.Parallel()

	var e blobEncoder
	appendCurrencyFraction(&e, cldr.CurrencyFraction{
		Digits: 2,
	})

	assertBytesEqual(t, "appendCurrencyFraction() bytes", e.bytes(), []byte{2})
}

func TestAppendCurrencyNames(t *testing.T) {
	t.Parallel()

	table := NewStringTable()
	var e blobEncoder
	appendCurrencyNames(&e, cldr.CurrencyNames{
		Display:   map[string]string{"one": "a"},
		Canonical: "bb",
		Symbol:    "ccc",
		Narrow:    "dddd",
	}, table)

	assertBytesEqual(t, "appendCurrencyNames() bytes", e.bytes(), []byte{0x0f, 0x02, 0, 1, 1, 2, 3, 3, 6, 4})
}
