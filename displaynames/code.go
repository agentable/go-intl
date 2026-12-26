package displaynames

import (
	"slices"

	intl "github.com/agentable/go-intl"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	"github.com/agentable/go-intl/internal/ecma402"
	"github.com/agentable/go-intl/internal/localeid"
)

var (
	dateTimeFieldValues = [...]string{
		"era",
		"year",
		"quarter",
		"month",
		"weekOfYear",
		"weekday",
		"day",
		"dayPeriod",
		"hour",
		"minute",
		"second",
		"timeZoneName",
	}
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
			canonicalize: canonicalRegionCode,
			expected:     "a two-letter ASCII or three-digit region code",
		}, true
	case Script:
		return codeRule{
			canonicalize: canonicalScriptCode,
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

func canonicalRegionCode(code string) (string, bool) {
	if !localeid.IsUnicodeRegionSubtag(code) {
		return "", false
	}
	return asciiUpper(code), true
}

func canonicalScriptCode(code string) (string, bool) {
	if !localeid.IsUnicodeScriptSubtag(code) {
		return "", false
	}
	return asciiTitle(code), true
}

func canonicalCalendarCode(code string) (string, bool) {
	if !ecma402.IsWellFormedUnicodeType(code) {
		return "", false
	}
	return asciiLower(code), true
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

func asciiLower(s string) string {
	for i := range len(s) {
		if s[i] >= 'A' && s[i] <= 'Z' {
			buf := []byte(s)
			for j := i; j < len(buf); j++ {
				if buf[j] >= 'A' && buf[j] <= 'Z' {
					buf[j] += 'a' - 'A'
				}
			}
			return string(buf)
		}
	}
	return s
}

func asciiUpper(s string) string {
	for i := range len(s) {
		if s[i] >= 'a' && s[i] <= 'z' {
			buf := []byte(s)
			for j := i; j < len(buf); j++ {
				if buf[j] >= 'a' && buf[j] <= 'z' {
					buf[j] -= 'a' - 'A'
				}
			}
			return string(buf)
		}
	}
	return s
}

func asciiTitle(s string) string {
	if len(s) == 0 {
		return s
	}
	need := s[0] >= 'a' && s[0] <= 'z'
	if !need {
		for i := 1; i < len(s); i++ {
			if s[i] >= 'A' && s[i] <= 'Z' {
				need = true
				break
			}
		}
	}
	if !need {
		return s
	}
	buf := []byte(s)
	if buf[0] >= 'a' && buf[0] <= 'z' {
		buf[0] -= 'a' - 'A'
	}
	for i := 1; i < len(buf); i++ {
		if buf[i] >= 'A' && buf[i] <= 'Z' {
			buf[i] += 'a' - 'A'
		}
	}
	return string(buf)
}
