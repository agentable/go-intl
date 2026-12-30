package displaynames_test

import (
	"errors"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/displaynames"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/internal/testcontract"
	"github.com/agentable/go-intl/locale"
)

func TestDisplayNames_Of(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		typ  displaynames.Type
		opts displaynames.Options
		code string
		want string
		ok   bool
	}{
		{"language", displaynames.Language, displaynames.Options{}, "fr", "French", true},
		{"language-tag", displaynames.Language, displaynames.Options{}, "zh-Hans", "Simplified Chinese", true},
		{"language-standard", displaynames.Language, displaynames.Options{LanguageDisplay: displaynames.StandardLanguageDisplay}, "en-GB", "English (United Kingdom)", true},
		{"region", displaynames.Region, displaynames.Options{}, "US", "United States", true},
		{"region-lower-canonicalized", displaynames.Region, displaynames.Options{}, "us", "United States", true},
		{"region-short", displaynames.Region, displaynames.Options{Style: displaynames.ShortStyle}, "GB", "UK", true},
		{"script", displaynames.Script, displaynames.Options{}, "latn", "Latin", true},
		{"currency", displaynames.Currency, displaynames.Options{}, "usd", "US Dollar", true},
		{"currency-narrow", displaynames.Currency, displaynames.Options{Style: displaynames.NarrowStyle}, "EUR", "Euro", true},
		{"calendar", displaynames.Calendar, displaynames.Options{}, "gregory", "Gregorian Calendar", true},
		{"calendar-alias", displaynames.Calendar, displaynames.Options{}, "ethioaa", "Ethiopic Amete Alem Calendar", true},
		{"calendar-uppercase", displaynames.Calendar, displaynames.Options{}, "GREGORY", "Gregorian Calendar", true},
		{"calendar-uppercase-none", displaynames.Calendar, displaynames.Options{Fallback: displaynames.NoneFallback}, "GREGORY", "Gregorian Calendar", true},
		{"calendar-alias-uppercase", displaynames.Calendar, displaynames.Options{}, "ETHIOAA", "Ethiopic Amete Alem Calendar", true},
		{"calendar-alias-uppercase-none", displaynames.Calendar, displaynames.Options{Fallback: displaynames.NoneFallback}, "ETHIOAA", "Ethiopic Amete Alem Calendar", true},
		{"calendar-roc", displaynames.Calendar, displaynames.Options{}, "roc", "Minguo Calendar", true},
		{"calendar-unknown", displaynames.Calendar, displaynames.Options{}, "CORE", "core", true},
		{"calendar-unknown-none", displaynames.Calendar, displaynames.Options{Fallback: displaynames.NoneFallback}, "core", "", false},
		{"datetimefield", displaynames.DateTimeField, displaynames.Options{}, "year", "year", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dn, err := displaynames.New("en", tc.typ, tc.opts)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			got, ok, err := dn.Of(tc.code)
			if err != nil {
				t.Fatalf("Of(%q) error = %v", tc.code, err)
			}
			if ok != tc.ok {
				t.Fatalf("Of(%q) ok = %v, want %v", tc.code, ok, tc.ok)
			}
			if got != tc.want {
				t.Errorf("Of(%q) = %q, want %q", tc.code, got, tc.want)
			}
		})
	}
}

func TestDisplayNames_Fallback(t *testing.T) {
	t.Parallel()

	t.Run("code returns canonicalized code", func(t *testing.T) {
		t.Parallel()
		dn, err := displaynames.New("en", displaynames.Region, displaynames.Options{})
		if err != nil {
			t.Fatal(err)
		}
		got, ok, err := dn.Of("qq")
		if err != nil {
			t.Fatal(err)
		}
		if !ok || got != "QQ" {
			t.Errorf("Of(qq) = (%q, %v), want (QQ, true)", got, ok)
		}
	})

	for _, style := range []displaynames.Style{displaynames.ShortStyle, displaynames.NarrowStyle} {
		dn, err := displaynames.New("en", displaynames.Region, displaynames.Options{Style: style, Fallback: displaynames.NoneFallback})
		if err != nil {
			t.Fatal(err)
		}
		for code, want := range map[string]string{"US": "US", "QQ": ""} {
			if got, ok, err := dn.Of(code); err != nil || ok != (want != "") || got != want {
				t.Errorf("%s Of(%s) = (%q,%v,%v), want (%q,%v,nil)", style, code, got, ok, err, want, want != "")
			}
		}
	}

	t.Run("none returns empty", func(t *testing.T) {
		t.Parallel()
		dn, err := displaynames.New("en", displaynames.Region, displaynames.Options{Fallback: displaynames.NoneFallback})
		if err != nil {
			t.Fatal(err)
		}
		got, ok, err := dn.Of("qq")
		if err != nil {
			t.Fatal(err)
		}
		if ok || got != "" {
			t.Errorf("Of(qq) = (%q, %v), want (\"\", false)", got, ok)
		}
	})
}

func TestDisplayNames_FallbackDoesNotCrossLocales(t *testing.T) {
	t.Parallel()

	for _, localeName := range []string{"fr", "ja"} {
		for _, tc := range []struct {
			name     string
			fallback displaynames.Fallback
			want     string
			wantOK   bool
		}{
			{name: "none", fallback: displaynames.NoneFallback},
			{name: "code", fallback: displaynames.CodeFallback, want: "islamic-rgsa", wantOK: true},
		} {
			t.Run(localeName+"/"+tc.name, func(t *testing.T) {
				t.Parallel()

				dn, err := displaynames.New(localeName, displaynames.Calendar, displaynames.Options{
					Fallback: tc.fallback,
				})
				if err != nil {
					t.Fatal(err)
				}
				got, ok, err := dn.Of("islamic-rgsa")
				if err != nil {
					t.Fatal(err)
				}
				if got != tc.want || ok != tc.wantOK {
					t.Fatalf("Of(islamic-rgsa) = (%q, %v), want (%q, %v)", got, ok, tc.want, tc.wantOK)
				}
			})
		}
	}
}

func TestDisplayNames_RejectsInvalidLanguageCodes(t *testing.T) {
	t.Parallel()

	dn, err := displaynames.New("en", displaynames.Language, displaynames.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{
		"x-private",
		"en-x-private",
		"en-u-ca-gregory",
		"i-klingon",
		"zh-cmn",
		"en-POSIX-posix",
		"abcd",
	} {
		t.Run(code, func(t *testing.T) {
			t.Parallel()

			_, _, err := dn.Of(code)
			if !errors.Is(err, intl.ErrInvalidValue) {
				t.Fatalf("Of(%q) error = %v, want intl.ErrInvalidValue", code, err)
			}
		})
	}
}

func TestDisplayNames_New_Errors(t *testing.T) {
	t.Parallel()
	en := intltest.Locale(t, "en")

	tests := []struct {
		name         string
		typ          displaynames.Type
		opts         displaynames.Options
		wantName     string
		wantValue    string
		wantExpected string
	}{
		{
			name:         "missing type",
			typ:          "",
			opts:         displaynames.Options{},
			wantName:     "type",
			wantExpected: `one of "language", "region", "script", "currency", "calendar", "dateTimeField"`,
		},
		{
			name:         "invalid style",
			typ:          displaynames.Region,
			opts:         displaynames.Options{Style: displaynames.Style("bogus")},
			wantName:     "style",
			wantValue:    "bogus",
			wantExpected: `one of "long", "short", "narrow"`,
		},
		{
			name:         "invalid locale matcher",
			typ:          displaynames.Region,
			opts:         displaynames.Options{LocaleMatcher: intl.LocaleMatcher("bogus")},
			wantName:     "localeMatcher",
			wantValue:    "bogus",
			wantExpected: `one of "lookup", "best fit"`,
		},
		{
			name:         "invalid fallback",
			typ:          displaynames.Region,
			opts:         displaynames.Options{Fallback: displaynames.Fallback("bogus")},
			wantName:     "fallback",
			wantValue:    "bogus",
			wantExpected: `one of "code", "none"`,
		},
		{
			name:         "invalid language display",
			typ:          displaynames.Language,
			opts:         displaynames.Options{LanguageDisplay: displaynames.LanguageDisplay("bogus")},
			wantName:     "languageDisplay",
			wantValue:    "bogus",
			wantExpected: `one of "dialect", "standard"`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := displaynames.NewForLocales(locale.List{en}, tc.typ, tc.opts)
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Errorf("err = %v, want intl.ErrInvalidOption", err)
			}
			testcontract.AssertOptionError(t, err, "displaynames", intl.InvalidOption, tc.wantName, tc.wantValue, en.String())
			testcontract.AssertOptionExpected(t, err, tc.wantExpected)
		})
	}
}

func TestDisplayNames_ResolvedOptions(t *testing.T) {
	t.Parallel()
	dn, err := displaynames.New("en", displaynames.Region, displaynames.Options{})
	if err != nil {
		t.Fatal(err)
	}
	got := dn.ResolvedOptions()
	if got.Type != displaynames.Region {
		t.Errorf("Type = %q, want %q", got.Type, displaynames.Region)
	}
	if got.Style != displaynames.LongStyle {
		t.Errorf("Style = %q, want %q", got.Style, displaynames.LongStyle)
	}
	if got.Fallback != displaynames.CodeFallback {
		t.Errorf("Fallback = %q, want %q", got.Fallback, displaynames.CodeFallback)
	}
	if got.LanguageDisplay != "" {
		t.Errorf("LanguageDisplay = %q, want empty for Type=Region", got.LanguageDisplay)
	}
}

func TestDisplayNames_ResolvedOptionsLanguageDisplayPresentForLanguageType(t *testing.T) {
	t.Parallel()
	dn, err := displaynames.New("en", displaynames.Language, displaynames.Options{LanguageDisplay: displaynames.StandardLanguageDisplay})
	if err != nil {
		t.Fatal(err)
	}
	got := dn.ResolvedOptions()
	if got.LanguageDisplay != displaynames.StandardLanguageDisplay {
		t.Errorf("LanguageDisplay = %q, want %q", got.LanguageDisplay, displaynames.StandardLanguageDisplay)
	}
}

func TestSupportedLocalesOf(t *testing.T) {
	t.Parallel()

	requested := locale.List{intltest.Locale(t, "en-US"), intltest.Locale(t, "xh")}
	tests := []struct {
		name    string
		matcher intl.LocaleMatcher
		want    []string
	}{
		{name: "best fit", matcher: "", want: []string{"en-US", "xh"}},
		{name: "lookup", matcher: intl.Lookup, want: []string{"en-US"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := displaynames.SupportedLocalesOf(requested, tc.matcher)
			if err != nil {
				t.Fatal(err)
			}
			testcontract.AssertLocaleListStrings(t, "SupportedLocalesOf", got, tc.want)
		})
	}
}

func TestSupportedLocalesOfErrors(t *testing.T) {
	t.Parallel()

	requested := locale.List{intltest.Locale(t, "en-US")}
	_, err := displaynames.SupportedLocalesOf(requested, intl.LocaleMatcher("bogus"))
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("SupportedLocalesOf(invalid matcher) error = %v, want intl.ErrInvalidOption", err)
	}
	testcontract.AssertOptionError(t, err, "displaynames", intl.InvalidOption, "localeMatcher", "bogus", "en-US")
	testcontract.AssertOptionExpected(t, err, `one of "lookup", "best fit"`)
}

func TestCurrencyAllStylesEqual(t *testing.T) {
	t.Parallel()

	for _, code := range []string{"USD", "EUR", "JPY"} {
		var long string
		for _, style := range []displaynames.Style{displaynames.LongStyle, displaynames.ShortStyle, displaynames.NarrowStyle} {
			dn, err := displaynames.New("en", displaynames.Currency, displaynames.Options{Style: style})
			if err != nil {
				t.Fatal(err)
			}
			got, ok, err := dn.Of(code)
			if err != nil || !ok {
				t.Fatalf("Of(%s) [%s] ok=%v err=%v", code, style, ok, err)
			}
			if style == displaynames.LongStyle {
				long = got
			} else if got != long {
				t.Errorf("Of(%s) [%s] = %q, want %q (all styles must match long)", code, style, got, long)
			}
		}
	}
}

func TestDisplayNamesDialectScriptAndVariant(t *testing.T) {
	t.Parallel()
	dn, err := displaynames.New("en", displaynames.Language, displaynames.Options{
		LanguageDisplay: displaynames.DialectLanguageDisplay,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ code, want string }{
		{"sr-Cyrl-ME", "Serbian (Cyrillic, Montenegro)"},
		{"de-AT", "Austrian German"},
		{"es-419", "Latin American Spanish"},
		{"en-GB-oxendict", "British English (Oxford English Dictionary spelling)"},
	} {
		got, ok, err := dn.Of(tc.code)
		if err != nil || !ok || got != tc.want {
			t.Errorf("Of(%q) = (%q, %v, %v), want (%q, true, nil)", tc.code, got, ok, err, tc.want)
		}
	}
}

func TestDisplayNames_ScriptInheritance(t *testing.T) {
	t.Parallel()

	for _, style := range []displaynames.Style{displaynames.LongStyle, displaynames.ShortStyle, displaynames.NarrowStyle} {
		names, err := displaynames.New("zh-Hant", displaynames.Script, displaynames.Options{Style: style})
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct{ code, want string }{
			{"Kawi", "Kawi"},
			{"Beng", "孟加拉文"},
		} {
			if got, ok, err := names.Of(tc.code); err != nil || !ok || got != tc.want {
				t.Errorf("%s Of(%q) = %q, %v, %v, want %q, true, nil", style, tc.code, got, ok, err, tc.want)
			}
		}
	}
}
