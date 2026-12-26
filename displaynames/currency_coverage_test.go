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
