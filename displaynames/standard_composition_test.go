package displaynames_test

import (
	"testing"

	"github.com/agentable/go-intl/displaynames"
)

func TestStandardLanguageComposition(t *testing.T) {
	t.Parallel()
	for _, style := range []displaynames.Style{displaynames.LongStyle, displaynames.ShortStyle, displaynames.NarrowStyle} {
		for _, dataLocale := range []string{"en", "en-US"} {
			t.Run(dataLocale+"/"+string(style), func(t *testing.T) {
				t.Parallel()
				d, err := displaynames.New(dataLocale, displaynames.Language, displaynames.Options{
					LanguageDisplay: displaynames.StandardLanguageDisplay,
					Style:           style,
				})
				if err != nil {
					t.Fatal(err)
				}
				region := "United States"
				if style != displaynames.LongStyle {
					region = "US"
				}
				for _, tc := range []struct{ code, want string }{
					{"en", "English"}, {"zh-Hans", "Chinese (Simplified)"}, {"en-Cyrl", "English (Cyrillic)"},
					{"en-US", "English (" + region + ")"}, {"en-Cyrl-US", "English (Cyrillic, " + region + ")"},
					{"sl-Latn-SI-rozaj", "Slovenian (Latin, Slovenia, Resian)"},
				} {
					if got, ok, err := d.Of(tc.code); err != nil || !ok || got != tc.want {
						t.Errorf("Of(%s) = %q,%t,%v, want %q", tc.code, got, ok, err, tc.want)
					}
				}
			})
		}
	}
	for _, tc := range []struct {
		loc      string
		display  displaynames.LanguageDisplay
		code     string
		fallback displaynames.Fallback
		want     string
		ok       bool
	}{
		{"zh", displaynames.StandardLanguageDisplay, "en-Cyrl-US", displaynames.CodeFallback, "英语（西里尔文，美国）", true},
		{"en", displaynames.StandardLanguageDisplay, "en-Qaaa-US", displaynames.CodeFallback, "English (Qaaa, United States)", true},
		{"en", displaynames.StandardLanguageDisplay, "en-Qaaa-US", displaynames.NoneFallback, "", false},
		{"en", displaynames.DialectLanguageDisplay, "zh-Hans-CN", displaynames.CodeFallback, "Simplified Chinese (China)", true},
		{"en", displaynames.DialectLanguageDisplay, "en-US", displaynames.CodeFallback, "American English", true},
	} {
		d, err := displaynames.New(tc.loc, displaynames.Language, displaynames.Options{LanguageDisplay: tc.display, Fallback: tc.fallback})
		if err != nil {
			t.Fatal(err)
		}
		if got, ok, err := d.Of(tc.code); err != nil || ok != tc.ok || got != tc.want {
			t.Errorf("%s/%s Of(%s) = %q,%t,%v, want %q,%t", tc.loc, tc.display, tc.code, got, ok, err, tc.want, tc.ok)
		}
	}
}
