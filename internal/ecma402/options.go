package ecma402

import (
	"slices"
	"strconv"
	"strings"

	intl "github.com/agentable/go-intl"
)

// InvalidOptionErrorExpected constructs a structured invalid-option [*intl.Error].
func InvalidOptionErrorExpected(owner, name, value, loc, expected string, err error) error {
	return intl.NewError(intl.InvalidOption, owner, name, value, loc, expected, err)
}

// UnsupportedOptionErrorExpected constructs a structured unsupported-option [*intl.Error].
func UnsupportedOptionErrorExpected(owner, name, value, loc, expected string, err error) error {
	return intl.NewError(intl.UnsupportedOption, owner, name, value, loc, expected, err)
}

// InvalidValueErrorExpected constructs a structured invalid-value [*intl.Error].
func InvalidValueErrorExpected(owner, name, value, loc, expected string, err error) error {
	return intl.NewError(intl.InvalidValue, owner, name, value, loc, expected, err)
}

// ValidateStringOption validates one optional string option against a static
// allowed values slice without allocating on the happy path. When present is
// false and value is empty, the option is treated as omitted.
func ValidateStringOption(owner, loc, name, value string, present bool, allowed []string) error {
	if !present && value == "" {
		return nil
	}
	if slices.Contains(allowed, value) {
		return nil
	}
	return InvalidOptionErrorExpected(owner, name, value, loc, ExpectedStringValues(allowed), nil)
}

// ValidateIntegerOption validates one optional integer option against [minVal, maxVal].
func ValidateIntegerOption(owner, loc, name string, value, minVal, maxVal int, set bool) error {
	if !set || (value >= minVal && value <= maxVal) {
		return nil
	}
	return InvalidOptionErrorExpected(owner, name, strconv.Itoa(value), loc, ExpectedIntegerRange(minVal, maxVal), nil)
}

// ExpectedStringValues returns user-facing guidance for allowed string values.
func ExpectedStringValues(values []string) string {
	switch len(values) {
	case 0:
		return ""
	case 1:
		return strconv.Quote(values[0])
	default:
		var b strings.Builder
		b.WriteString("one of ")
		for i, value := range values {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(strconv.Quote(value))
		}
		return b.String()
	}
}

// ExpectedIntegerRange returns user-facing guidance for an integer range.
func ExpectedIntegerRange(minVal, maxVal int) string {
	return "an integer from " + strconv.Itoa(minVal) + " through " + strconv.Itoa(maxVal)
}
