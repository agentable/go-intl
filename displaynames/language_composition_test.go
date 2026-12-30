package displaynames_test

import (
	"strings"
	"testing"

	"github.com/agentable/go-intl/displaynames"
)

func TestLanguageCompositionRetainsScriptAndRegion(t *testing.T) {
	t.Parallel()
	for _, tag := range []string{"en", "zh"} {
		for _, display := range []displaynames.LanguageDisplay{displaynames.StandardLanguageDisplay, displaynames.DialectLanguageDisplay} {
			t.Run(tag+"/"+string(display), func(t *testing.T) {
				t.Parallel()
				d, err := displaynames.New(tag, displaynames.Language, displaynames.Options{LanguageDisplay: display})
				if err != nil {
					t.Fatal(err)
				}
				for _, tc := range []struct {
					code      string
					fragments []string
				}{
					{"en-Cyrl", []string{"Cyrillic"}},
					{"en-Latn-US", []string{"Latin"}},
				} {
					name, ok, err := d.Of(tc.code)
					if err != nil || !ok {
						t.Fatalf("%s: %q %v %v", tc.code, name, ok, err)
					}
					if tag == "en" {
						for _, part := range tc.fragments {
							if !strings.Contains(name, part) {
								t.Errorf("%s => %q missing %s", tc.code, name, part)
							}
						}
					}
					if name == "English" || name == "英语" {
						t.Errorf("%s lost component in %q", tc.code, name)
					}
				}
			})
		}
	}
}

func TestLanguageVariantsAndFallback(t *testing.T) {
	const variants = "Traditional German orthography, Standardized Resian orthography, German orthography of 1996, IPA Phonetics, Oxford English Dictionary spelling, Resian"
	t.Parallel()
	for _, fallback := range []displaynames.Fallback{displaynames.CodeFallback, displaynames.NoneFallback} {
		d, err := displaynames.New("en", displaynames.Language, displaynames.Options{Fallback: fallback})
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			code, want string
			missing    bool
		}{
			{"sl-rozaj", "Slovenian (Resian)", false},
			{"de-1901", "German (Traditional German orthography)", false},
			{"sl-Latn-SI-rozaj", "Slovenian (Latin, Slovenia, Resian)", false},
			{"sl-rozaj-1994", "Slovenian (Standardized Resian orthography, Resian)", false},
			{"zh-Hans-CN", "Simplified Chinese (China)", false},
			{"sl-rozaj-abcde", "Slovenian (abcde, Resian)", true},
			{"en-Qaaa", "English (Qaaa)", true},
			{"en-US-rozaj-1996-1901-1994-fonipa-oxendict", "American English (" + variants + ")", false},
			{"en-Latn-US-rozaj-1996-1901-1994-fonipa-oxendict", "English (Latin, United States, " + variants + ")", false},
			{"en-Latn-US-rozaj-1996-1901-1994-fonipa-oxendict-zzzzz", "English (Latin, United States, " + variants + ", zzzzz)", true},
		} {
			want, wantOK := tc.want, true
			if tc.missing && fallback == displaynames.NoneFallback {
				want, wantOK = "", false
			}
			if got, ok, err := d.Of(tc.code); err != nil || got != want || ok != wantOK {
				t.Errorf("%s Of(%q) = %q, %v, %v, want %q, %v, nil", fallback, tc.code, got, ok, err, want, wantOK)
			}
		}
	}
}

func TestUnknownLanguageComponentFallback(t *testing.T) {
	t.Parallel()
	for _, display := range []displaynames.LanguageDisplay{displaynames.StandardLanguageDisplay, displaynames.DialectLanguageDisplay} {
		for _, fallback := range []displaynames.Fallback{displaynames.CodeFallback, displaynames.NoneFallback} {
			names, err := displaynames.New("en", displaynames.Language, displaynames.Options{LanguageDisplay: display, Fallback: fallback})
			if err != nil {
				t.Fatal(err)
			}
			for _, tc := range []struct{ code, want string }{{"zz-US", "zz (United States)"}, {"qaa-Latn-US", "qaa (Latin, United States)"}, {"zz-rozaj", "zz (Resian)"}, {"zz", "zz"}} {
				want, wantOK := tc.want, true
				if fallback == displaynames.NoneFallback {
					want, wantOK = "", false
				}
				got, ok, err := names.Of(tc.code)
				if err != nil || ok != wantOK || got != want {
					t.Errorf("%s/%s %s = %q,%v,%v; want %q,%v", display, fallback, tc.code, got, ok, err, want, wantOK)
				}
			}
		}
	}
}

func TestVariantListOrderAndDuplicates(t *testing.T) {
	t.Parallel()
	names, err := displaynames.New("en", displaynames.Language, displaynames.Options{})
	if err != nil {
		t.Fatal(err)
	}
	const tag = "en-00000-00001-00002-00003-00004-00005-00006-00007-00008-abcde"
	const want = "English (00000, 00001, 00002, 00003, 00004, 00005, 00006, 00007, 00008, abcde)"
	if got, ok, err := names.Of(tag); err != nil || !ok || got != want {
		t.Fatalf("Of = %q, %v, %v, want %q", got, ok, err, want)
	}
	if _, _, err := names.Of(tag + "-ABCDE"); err == nil {
		t.Fatal("accepted a case-insensitive duplicate variant")
	}
}

func TestLanguageDisplayLocaleInheritance(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		tag, code   string
		fallback    displaynames.Fallback
		long, short string
	}{
		{"zh-TW", "en-US", displaynames.CodeFallback, "英文（美國）", "英文（美國）"},
		{"zh-Hant", "en-US-oxendict", displaynames.CodeFallback, "英文（美國，牛津英文字典拼音）", "英文（美國，牛津英文字典拼音）"},
		{"zh-Hant", "skr", displaynames.CodeFallback, "skr", "skr"},
		{"zh-Hant", "skr", displaynames.NoneFallback, "", ""},
		{"zh-Hant-HK", "sl-rozaj", displaynames.CodeFallback, "斯洛文尼亞文（雷西亞方言）", "斯洛文尼亞文（雷西亞方言）"},
		{"zh-Hant-HK", "sl-rozaj", displaynames.NoneFallback, "斯洛文尼亞文（雷西亞方言）", "斯洛文尼亞文（雷西亞方言）"},
		{"zh-Hant-HK", "en-Kawi", displaynames.CodeFallback, "英文（Kawi）", "英文（Kawi）"},
		{"zh-Hant-HK", "en-Kawi", displaynames.NoneFallback, "", ""},
		{"zh-Hant", "en-basiceng", displaynames.NoneFallback, "", ""},
		{"zh-Hans", "en-US", displaynames.CodeFallback, "美国英语", "美式英语"},
		{"zh-Hant-HK", "en-US", displaynames.CodeFallback, "美國英文", "美式英文"},
	} {
		for _, style := range []displaynames.Style{displaynames.LongStyle, displaynames.ShortStyle, displaynames.NarrowStyle} {
			names, err := displaynames.New(tc.tag, displaynames.Language, displaynames.Options{Style: style, Fallback: tc.fallback})
			if err != nil {
				t.Fatal(err)
			}
			want := tc.long
			if style != displaynames.LongStyle {
				want = tc.short
			}
			if got, ok, err := names.Of(tc.code); err != nil || ok != (want != "") || got != want {
				t.Errorf("%s/%s Of(%q) = %q, %v, %v, want %q, %v, nil", tc.tag, style, tc.code, got, ok, err, want, want != "")
			}
		}
	}
}
