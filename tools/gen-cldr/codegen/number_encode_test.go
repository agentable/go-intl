package codegen

import (
	"testing"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
)

func TestEncodeNumberSymbols(t *testing.T) {
	t.Parallel()

	var e blobEncoder
	encodeNumberSymbols(&e, map[string]cldr.NumberSymbols{
		"latn": {
			Decimal:                "a",
			Group:                  "b",
			Percent:                "c",
			Plus:                   "d",
			Minus:                  "e",
			NaN:                    "f",
			Infinity:               "g",
			ApproxSign:             "h",
			RangeSign:              "i",
			PerMille:               "j",
			Exponential:            "k",
			SuperscriptingExponent: "l",
			TimeSeparator:          "m",
			CurrencyDecimal:        "n",
			CurrencyGroup:          "o",
		},
	})

	want := []byte{
		1, 4, 'l', 'a', 't', 'n',
		1, 'a', 1, 'b', 1, 'c', 1, 'd', 1, 'e', 1, 'f', 1, 'g', 1, 'h',
		1, 'i', 1, 'j', 1, 'k', 1, 'l', 1, 'm', 1, 'n', 1, 'o',
	}
	assertBytesEqual(t, "encodeNumberSymbols() bytes", e.bytes(), want)
}

func TestEncodeCompactExponentPatterns(t *testing.T) {
	t.Parallel()

	var e blobEncoder
	encodeCompactExponentPatterns(&e, map[int]map[string]string{
		2: {"one": "a"},
		1: {"other": "bb"},
	})

	want := []byte{
		2,
		1, 1, 5, 'o', 't', 'h', 'e', 'r', 2, 'b', 'b',
		2, 1, 3, 'o', 'n', 'e', 1, 'a',
	}
	assertBytesEqual(t, "encodeCompactExponentPatterns() bytes", e.bytes(), want)
}
