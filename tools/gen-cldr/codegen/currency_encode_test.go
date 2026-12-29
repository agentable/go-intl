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

	var e blobEncoder
	appendCurrencyNames(&e, cldr.CurrencyNames{
		Display:      map[string]string{"one": "a"},
		Canonical:    "bb",
		HasCanonical: true,
		Symbol:       "ccc",
		Narrow:       "dddd",
	})

	assertBytesEqual(t, "appendCurrencyNames() bytes", e.bytes(), []byte{0x0f, 0x02, 1, 'a', 2, 'b', 'b', 3, 'c', 'c', 'c', 4, 'd', 'd', 'd', 'd'})
}

func TestEmptyCurrencyNameOverridesParent(t *testing.T) {
	t.Parallel()

	parent := cldr.Currencies{"USD": {}, "EUR": {Canonical: "Euro", HasCanonical: true}}
	child := cldr.Currencies{"USD": {HasCanonical: true}, "EUR": {HasCanonical: true}}
	delta := stripParentIdenticalCurrencies(child, parent)
	for code := range child {
		var e blobEncoder
		appendCurrencyNames(&e, delta[code])
		assertBytesEqual(t, code, e.bytes(), []byte{0x02, 0})
	}
}
