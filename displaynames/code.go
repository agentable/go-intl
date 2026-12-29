package displaynames

import (
	"slices"
	"strings"

	intl "github.com/agentable/go-intl"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	"github.com/agentable/go-intl/internal/ecma402"
	"github.com/agentable/go-intl/internal/localeid"
)

var (
	dateTimeFieldValues   = ecma402.DateTimeFieldCodes()
	dateTimeFieldExpected = ecma402.ExpectedStringValues(dateTimeFieldValues[:])
)

type codeRule struct {
	canonicalize func(string) (string, bool)
	expected     string
}

func canonicalCode(typ Type, code string) (string, string, bool) {
	rule, ok := codeRuleFor(typ)
	if !ok {
		return "", "a well-formed DisplayNames code", false
	}
	canonical, ok := rule.canonicalize(code)
	if !ok {
		return "", rule.expected, false
	}
	return canonical, "", true
}

func invalidCodeError(typ Type, code, localeName string) error {
	expected := "a well-formed DisplayNames code"
	if rule, ok := codeRuleFor(typ); ok {
		expected = rule.expected
	}
	return intl.NewError(intl.InvalidValue, displayNamesOwner, string(typ), code, localeName, expected, nil)
}

func codeRuleFor(typ Type) (codeRule, bool) {
	switch typ {
	case Language:
		return codeRule{
			canonicalize: canonicalLanguageCode,
			expected:     "a Unicode language identifier",
		}, true
	case Region:
		return codeRule{
			canonicalize: localeid.CanonicalUnicodeRegionSubtag,
			expected:     "a two-letter ASCII or three-digit region code",
		}, true
	case Script:
		return codeRule{
			canonicalize: localeid.CanonicalUnicodeScriptSubtag,
			expected:     "a four-letter ASCII script code",
		}, true
	case Calendar:
		return codeRule{
			canonicalize: canonicalCalendarCode,
			expected:     "a Unicode locale extension type",
		}, true
	case DateTimeField:
		return codeRule{
			canonicalize: canonicalDateTimeFieldCode,
			expected:     dateTimeFieldExpected,
		}, true
	case Currency:
		return codeRule{
			canonicalize: canonicalCurrencyCode,
			expected:     "a three-letter ASCII currency code",
		}, true
	default:
		return codeRule{}, false
	}
}

func canonicalLanguageCode(code string) (string, bool) {
	tag, err := localeid.ParseLanguageID(code, cldrlocale.MaximizeSubtags)
	if err == nil {
		return tag.String(), true
	}
	return "", false
}

func canonicalCalendarCode(code string) (string, bool) {
	if !ecma402.IsWellFormedUnicodeType(code) {
		return "", false
	}
	return strings.ToLower(code), true
}

func canonicalDateTimeFieldCode(code string) (string, bool) {
	if slices.Contains(dateTimeFieldValues[:], code) {
		return code, true
	}
	return "", false
}

func canonicalCurrencyCode(code string) (string, bool) {
	if !ecma402.IsWellFormedCurrencyCode(code) {
		return "", false
	}
	return ecma402.CanonicalCurrencyCode(code), true
}
