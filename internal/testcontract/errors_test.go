package testcontract

import (
	"testing"

	intl "github.com/agentable/go-intl"
)

func TestAssertOptionError(t *testing.T) {
	t.Parallel()

	err := intl.NewError(intl.InvalidOption, "datetimeformat", "dateStyle/timeStyle", "year", "en-US", "no explicit component options", nil)
	AssertIntlError(t, err, intl.InvalidOption, "datetimeformat", "dateStyle/timeStyle", "year", "en-US")
	AssertErrorExpected(t, err, "no explicit component options")
	AssertOptionError(t, err, "datetimeformat", intl.InvalidOption, "dateStyle/timeStyle", "year", "en-US")
	AssertOptionExpected(t, err, "no explicit component options")
}
