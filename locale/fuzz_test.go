package locale

import "testing"

func FuzzParse(f *testing.F) {
	seeds := []string{
		"", "en", "en-US", "zh-Hans-CN", "sr-Cyrl-RS-u-ca-gregory-hc-h23-nu-latn",
		"en-u-kf-upper-kn-true-co-phonebk-fw-mon-rg-gbzzzz-sd-usca",
		"und-Latn-US-x-private-1", "en-t-ja-t0-und-m0-ungegn",
		"und-CN-guoyu-u-nu-arab-x-abc", "sgn-fonipa", "qaa-Latn-US",
		"und-Shaw-US-fonipa-u-kn-x-keep", "und-Shaw-GB", "qaa-Shaw-US",
		"iw-IL", "zh-cmn-Hans-CN", "bad_locale", "123", "a-", "-en",
		"en--US", "en-u-", "en-u-ca-", "en-x-", "en-123456789",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		loc, err := Parse(input)
		if err != nil {
			return
		}
		canonical := loc.String()
		maxLoc, minLoc := loc.Maximize(), loc.Minimize()
		for _, value := range []Locale{loc, maxLoc, minLoc} {
			reparsed, err := Parse(value.String())
			if err != nil || !value.Equal(reparsed) {
				t.Fatalf("input %q: Parse(%q) = %q, %v", input, value, reparsed, err)
			}
		}
		if !maxLoc.Minimize().Equal(minLoc) || !minLoc.Maximize().Equal(maxLoc) {
			t.Fatalf("%q: maximize/minimize disagree: %q -> %q, %q -> %q", canonical, maxLoc, maxLoc.Minimize(), minLoc, minLoc.Maximize())
		}
		if !maxLoc.Maximize().Equal(maxLoc) {
			t.Fatalf("Maximize(%q) not idempotent: %q -> %q", canonical, maxLoc.String(), maxLoc.Maximize().String())
		}
		if !minLoc.Minimize().Equal(minLoc) {
			t.Fatalf("Minimize(%q) not idempotent: %q -> %q", canonical, minLoc.String(), minLoc.Minimize().String())
		}
	})
}
