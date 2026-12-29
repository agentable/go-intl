package locale

import (
	"errors"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/localeid"
)

var errInvalidLocaleOptionValue = errors.New("invalid locale option value")

const (
	localeUnicodeTypeExpected        = "a well-formed Unicode locale type"
	localeLanguageTagExpected        = "a well-formed BCP 47 language tag"
	localeLanguageIdentifierExpected = "a well-formed BCP 47 language identifier"
	localeLanguageExpected           = "a well-formed BCP 47 language subtag"
	localeScriptExpected             = "a well-formed BCP 47 script subtag"
	localeRegionExpected             = "a well-formed BCP 47 region subtag"
	localeHourCycleExpected          = `one of "h11", "h12", "h23", "h24"`
	localeCaseFirstExpected          = `one of "upper", "lower", "false"`
	localeFirstDayExpected           = "a Unicode locale type or weekday number from 0 through 7"
)

func (l Locale) invalidOption(name, value, expected string, err error) error {
	// New keeps the parsed request in canonical until all overrides succeed.
	return intl.NewError(intl.InvalidOption, "locale", name, value, l.canonical, expected, err)
}

func invalidLocaleValue(name, value string, err error) error {
	return intl.NewError(intl.InvalidValue, "locale", name, value, "", expectedLocaleValue(name), err)
}

func expectedLocaleValue(name string) string {
	switch name {
	case "languageTag":
		return localeLanguageTagExpected
	case "calendar", "collation", "numberingSystem":
		return localeUnicodeTypeExpected
	case "hourCycle":
		return localeHourCycleExpected
	case "caseFirst":
		return localeCaseFirstExpected
	case "firstDayOfWeek":
		return localeFirstDayExpected
	case "firstDay":
		return "a weekday number from 1 through 7"
	case "weekend":
		return "an array of weekday numbers from 1 through 7"
	case "weekInfo":
		return "a week record with firstDay and weekend"
	default:
		return "a well-formed locale value"
	}
}

func normalizeUnicodeType(key, value string) (string, error) {
	if value == "" {
		return "", nil
	}
	canonical, ok := localeid.CanonicalUnicodeType(key, value)
	if !ok {
		return "", errInvalidLocaleOptionValue
	}
	return canonical, nil
}

func normalizeHourCycle(value string) (string, error) {
	switch value {
	case "h11", "h12", "h23", "h24":
		return value, nil
	}
	return "", errInvalidLocaleOptionValue
}

func normalizeCaseFirst(value string) (string, error) {
	switch value {
	case "upper", "lower", "false":
		return value, nil
	}
	return "", errInvalidLocaleOptionValue
}

// Unicode weekday types in time.Weekday order. Both 0 and 7 mean Sunday.
var weekdayTypes = [...]string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

func normalizeFirstDayOfWeek(value string) (string, error) {
	if len(value) == 1 && value[0] >= '0' && value[0] <= '7' {
		return weekdayTypes[(value[0]-'0')%7], nil
	}
	return normalizeUnicodeType("fw", value)
}
