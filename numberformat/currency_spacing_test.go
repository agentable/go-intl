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

func TestCurrencySpacingAppendMatchesParts(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ tag, want string }{
		{"en-US", "(USD\u00a01,234.00)"},
		{"en-u-nu-fullwide", "(USD\u00a0１,２３４.００)"},
		{"en-u-nu-hanidec", "(USD一,二三四.〇〇)"},
		{"en-u-nu-mymrepka", "(USD\u00a0\U000116DB,\U000116DC\U000116DD\U000116DE.\U000116DA\U000116DA)"},
		{"en-u-nu-mymrpao", "(USD\u00a0\U000116D1,\U000116D2\U000116D3\U000116D4.\U000116D0\U000116D0)"},
		{"fr-FR", "(1\u202f234,00\u00a0USD)"},
	} {
		f, err := numberformat.New(tc.tag, numberformat.Options{
			Style:           numberformat.CurrencyStyle,
			Currency:        "USD",
			CurrencyDisplay: numberformat.CurrencyDisplayCode,
			CurrencySign:    numberformat.AccountingCurrencySign,
		})
		if err != nil {
			t.Fatal(err)
		}
		if got := f.FormatInt(-1234); got != tc.want {
			t.Errorf("%s FormatInt(-1234) = %q, want %q", tc.tag, got, tc.want)
		}
		const prefix = "total="
		dst := make([]byte, len(prefix), 128)
		copy(dst, prefix)
		for _, value := range []decimal.Value{
			decimal.Int(-1234), decimal.Float(math.Inf(1)), decimal.Float(math.NaN()),
			decimal.Float(math.Copysign(0, -1)), decimal.Float(12.34), decimal.Uint(1000),
		} {
			var text strings.Builder
			for _, part := range f.FormatToParts(value) {
				text.WriteString(part.Value)
			}
			if got := f.AppendFormat(dst, value); string(got) != prefix+text.String() {
				t.Errorf("%s AppendFormat(%v) = %q, want %q", tc.tag, value, got, prefix+text.String())
			}
		}
	}
}

func TestExponentCurrencySpacing(t *testing.T) {
	t.Parallel()
	for _, tag := range []string{"en", "fr", "ar-EG", "en-u-nu-hanidec"} {
		for _, notation := range []numberformat.Notation{numberformat.ScientificNotation, numberformat.EngineeringNotation} {
			f, err := numberformat.New(tag, numberformat.Options{
				Style: numberformat.CurrencyStyle, Currency: "USD", CurrencyDisplay: numberformat.CurrencyDisplayCode,
				CurrencySign: numberformat.AccountingCurrencySign, Notation: notation,
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, v := range []decimal.Value{decimal.Float(-0.01234), decimal.Int(1234)} {
				var parts strings.Builder
				for _, part := range f.FormatToParts(v) {
					parts.WriteString(part.Value)
				}
				want := parts.String()
				var buf [64]byte
				if got := f.AppendFormat(append(buf[:0], '>'), v); string(got) != ">"+want || f.Format(v) != want {
					t.Errorf("%s %s %v: append = %q, format = %q, parts = %q", tag, notation, v, got, f.Format(v), want)
				}
			}
		}
	}
}
