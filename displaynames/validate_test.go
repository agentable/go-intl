package displaynames

import (
	"errors"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/internal/testcontract"
	"github.com/agentable/go-intl/locale"
)

func TestDisplayNames_OfRejectsInvalidShape(t *testing.T) {
	t.Parallel()
	en := intltest.Locale(t, "en")
	tests := []struct {
		name string
		typ  Type
		code string
		want string
	}{
		{"region-too-long", Region, "USA", "a two-letter ASCII or three-digit region code"},
		{"region-with-digit", Region, "U1", "a two-letter ASCII or three-digit region code"},
		{"region-empty", Region, "", "a two-letter ASCII or three-digit region code"},
		{"script-three-letter", Script, "lat", "a four-letter ASCII script code"},
		{"script-five-letter", Script, "latnn", "a four-letter ASCII script code"},
		{"script-with-digit", Script, "lat1", "a four-letter ASCII script code"},
		{"currency-two-letter", Currency, "US", "a three-letter ASCII currency code"},
		{"currency-with-digit", Currency, "US1", "a three-letter ASCII currency code"},
		{"calendar-too-short", Calendar, "gr", "a Unicode locale extension type"},
		{"calendar-underscore", Calendar, "invalid_calendar", "a Unicode locale extension type"},
		{"dateTimeField-unknown", DateTimeField, "century", dateTimeFieldExpected},
		{"language-empty", Language, "", "a Unicode language identifier"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dn, err := NewForLocales(locale.List{en}, tc.typ, Options{})
			if err != nil {
				t.Fatalf("NewForLocales: %v", err)
			}
			got, ok, err := dn.Of(tc.code)
			if !errors.Is(err, intl.ErrInvalidValue) {
				t.Fatalf("Of(%q) error = %v, want intl.ErrInvalidValue", tc.code, err)
			}
			if ok || got != "" {
				t.Fatalf("Of(%q) = (%q, %v), want (\"\", false)", tc.code, got, ok)
			}
			testcontract.AssertIntlError(t, err, intl.InvalidValue, "displaynames", string(tc.typ), tc.code, en.String())
			testcontract.AssertErrorExpected(t, err, tc.want)
		})
	}
}

func TestDisplayNames_OfInvalidCodeDoesNotMatchInvalidOption(t *testing.T) {
	t.Parallel()

	en := intltest.Locale(t, "en")
	dn, err := NewForLocales(locale.List{en}, Language, Options{})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = dn.Of("bad_code")
	if !errors.Is(err, intl.ErrInvalidValue) {
		t.Fatalf("Of(invalid code) error = %v, want intl.ErrInvalidValue", err)
	}
	if errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("Of(invalid code) error = %v, must not match intl.ErrInvalidOption", err)
	}
	testcontract.AssertIntlError(t, err, intl.InvalidValue, "displaynames", string(Language), "bad_code", en.String())
}

func TestDisplayNames_LanguageDisplayValidatedForNonLanguageTypes(t *testing.T) {
	t.Parallel()

	en := intltest.Locale(t, "en")
	for _, typ := range []Type{
		Region,
		Script,
		Currency,
		Calendar,
		DateTimeField,
	} {
		t.Run(string(typ), func(t *testing.T) {
			t.Parallel()

			_, err := NewForLocales(locale.List{en}, typ, Options{
				LanguageDisplay: LanguageDisplay("bogus"),
			})
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("New(Type=%q, LanguageDisplay=bogus) error = %v, want intl.ErrInvalidOption", typ, err)
			}
			testcontract.AssertOptionError(t, err, "displaynames", intl.InvalidOption, "languageDisplay", "bogus", en.String())
		})
	}
}

func TestDisplayNamesOptionErrorOrder(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		typ   Type
		opts  Options
		value string
	}{
		{"style", Type("bad"), Options{Style: Style("bad")}, "bad"},
		{"style", "", Options{Style: Style("bad")}, "bad"},
		{"localeMatcher", "", Options{LocaleMatcher: intl.LocaleMatcher("bad"), Style: Style("bad")}, "bad"},
		{"type", "", Options{Style: LongStyle}, ""},
		{"fallback", Language, Options{Fallback: Fallback("bad"), LanguageDisplay: LanguageDisplay("bad")}, "bad"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewForLocales(intltest.LocaleList(t, "en"), tc.typ, tc.opts)
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("error = %v, want ErrInvalidOption", err)
			}
			testcontract.AssertOptionError(t, err, "displaynames", intl.InvalidOption, tc.name, tc.value, "en")
		})
	}
}
