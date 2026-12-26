package locale

import "testing"

func FuzzParse(f *testing.F) {
	seeds := []string{
		"", "en", "en-US", "zh-Hans-CN", "sr-Cyrl-RS-u-ca-gregory-hc-h23-nu-latn",
		"en-u-kf-upper-kn-true-co-phonebk-fw-mon-rg-gbzzzz-sd-usca",
		"und-Latn-US-x-private-1", "en-t-ja-t0-und-m0-ungegn",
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
		// Parsing a valid canonicalized locale string must be idempotent.
		canonical := loc.String()
		reparsed, err := Parse(canonical)
		if err != nil {
			t.Fatalf("Parse(%q) -> %q failed reparse: %v", input, canonical, err)
		}
		if !loc.Equal(reparsed) {
			t.Fatalf("Parse(%q) -> %q not equal after reparse (%q)", input, canonical, reparsed.String())
		}
		maxLoc := loc.Maximize()
		if !maxLoc.Maximize().Equal(maxLoc) {
			t.Fatalf("Maximize(%q) not idempotent: %q -> %q", canonical, maxLoc.String(), maxLoc.Maximize().String())
		}
		minLoc := loc.Minimize()
		if !minLoc.Minimize().Equal(minLoc) {
			t.Fatalf("Minimize(%q) not idempotent: %q -> %q", canonical, minLoc.String(), minLoc.Minimize().String())
		}
	})
}
