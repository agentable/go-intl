package numberformat_test

import (
	"math"
	"strings"
	"testing"

	"github.com/agentable/go-intl/decimal"
	"github.com/agentable/go-intl/numberformat"
)

func TestCurrencySpacingReusesConstructor(t *testing.T) {
	t.Parallel()

	f, err := numberformat.New("en-US", numberformat.Options{
		Style:           numberformat.CurrencyStyle,
		Currency:        "ZWD",
		CurrencyDisplay: numberformat.CurrencyDisplayCode,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		value decimal.Value
		want  string
	}{
		{decimal.Int(10000), "ZWD\u00a010,000"},
		{decimal.Float(math.Inf(1)), "ZWD∞"},
		{decimal.Float(math.NaN()), "ZWDNaN"},
		{decimal.Int(10000), "ZWD\u00a010,000"},
	} {
		if got := f.Format(tc.value); got != tc.want {
			t.Errorf("Format() = %q, want %q", got, tc.want)
		}
		var parts strings.Builder
		for _, part := range f.FormatToParts(tc.value) {
			parts.WriteString(part.Value)
		}
		if got := parts.String(); got != tc.want {
			t.Errorf("joined FormatToParts() = %q, want %q", got, tc.want)
		}
	}
}
