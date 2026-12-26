package numberformat

import (
	"testing"

	pubdecimal "github.com/agentable/go-intl/decimal"
)

func mustDecimalValue(t testing.TB, input string) pubdecimal.Value {
	t.Helper()

	value, err := pubdecimal.Parse(input)
	if err != nil {
		t.Fatal(err)
	}
	return value
}
