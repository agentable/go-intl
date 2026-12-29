package displaynames_test

import (
	"testing"

	"github.com/agentable/go-intl/displaynames"
)

func TestPinnedCurrencyNames(t *testing.T) {
	t.Parallel()
	for _, tag := range []string{"en", "fr"} {
		dn, err := displaynames.New(tag, displaynames.Currency, displaynames.Options{})
		if err != nil {
			t.Fatal(err)
		}
		for _, code := range []string{"USD", "JPY", "AED", "SAR", "BDT"} {
			name, ok, err := dn.Of(code)
			if err != nil || !ok || name == code {
				t.Errorf("%s %s name=%q ok=%t err=%v", tag, code, name, ok, err)
			}
		}
	}
}

func TestStandaloneCurrencyNames(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		tag, code, name string
	}{
		{"ca", "CNX", ""},
		{"ga", "BGM", ""},
		{"ca", "CNY", "iuan"},
		{"en", "CNX", "Chinese People’s Bank Dollar"},
	} {
		for _, fallback := range []displaynames.Fallback{displaynames.NoneFallback, displaynames.CodeFallback} {
			dn, err := displaynames.New(tc.tag, displaynames.Currency, displaynames.Options{Fallback: fallback})
			if err != nil {
				t.Fatal(err)
			}
			want := tc.name
			if want == "" && fallback == displaynames.CodeFallback {
				want = tc.code
			}
			if got, ok, err := dn.Of(tc.code); err != nil || ok != (want != "") || got != want {
				t.Errorf("%s %s %s = %q, %v, %v, want %q, %v, nil", tc.tag, tc.code, fallback, got, ok, err, want, want != "")
			}
		}
	}
}
