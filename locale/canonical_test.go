package locale

import (
	"encoding/json/v2"
	"testing"
)

func TestMaximize(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in   string
		want string
	}{
		{in: "en", want: "en-Latn-US"},
		{in: "und-Arab-FR", want: "ar-Arab-FR"},
		{in: "und-Arab-FR-u-nu-latn", want: "ar-Arab-FR-u-nu-latn"},
		{in: "und-Arab-GB", want: "ur-Arab-GB"},
		{in: "und-Latn-FR", want: "fr-Latn-FR"},
		{in: "und-CN-guoyu-u-nu-arab-x-abc", want: "zh-Hans-CN-u-nu-arab-x-abc"},
		{in: "zh", want: "zh-Hans-CN"},
		{in: "zh-Hant", want: "zh-Hant-TW"},
		{in: "qaa", want: "qaa"},
		{in: "sgn-fonipa", want: "sgn-fonipa"},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			t.Parallel()
			if got := parseLocaleForTest(tc.in).Maximize().String(); got != tc.want {
				t.Fatalf("Maximize() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMinimize(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in   string
		want string
	}{
		{in: "en-Latn-US", want: "en"},
		{in: "en-Shaw-GB-fonipa-u-kn-x-keep", want: "en-Shaw-fonipa-u-kn-x-keep"},
		{in: "en-Shaw-US", want: "en-Shaw-US"},
		{in: "sr-Latn-RS", want: "sr-Latn"},
		{in: "zh-Hans-CN", want: "zh"},
		{in: "zh-Hant-TW", want: "zh-TW"},
		{in: "zh-Hant", want: "zh-TW"},
		{in: "und-Armn-SU", want: "hy"},
		{in: "und-CN-guoyu-u-nu-arab-x-abc", want: "zh-u-nu-arab-x-abc"},
		{in: "und", want: "en"},
		{in: "en-Latn-ZZ", want: "en"},
		{in: "en-Latn-XX", want: "en-XX"},
		{in: "qaa-Arab", want: "qaa-Arab"},
		{in: "qaa-Latn-US", want: "qaa-Latn-US"},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			t.Parallel()
			if got := parseLocaleForTest(tc.in).Minimize().String(); got != tc.want {
				t.Fatalf("Minimize() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLikelySubtagsCanonicalizeNewAliases(t *testing.T) {
	t.Parallel()

	const suffix = "-t-he-m0-prprname-u-nu-arab-x-keep"
	loc := MustParse("und-CN-fonipa-guoyu-t-iw-m0-names-u-nu-arab-x-keep")
	for _, tc := range []struct {
		got  Locale
		want string
	}{
		{loc.Maximize(), "zh-Hans-CN-fonipa" + suffix},
		{loc.Minimize(), "zh-fonipa" + suffix},
	} {
		if tc.got.String() != tc.want || tc.got.NumberingSystem() != "arab" {
			t.Errorf("projection = %q, want %q with arab numbering", tc.got, tc.want)
		}
		data, err := json.Marshal(tc.got)
		if err != nil {
			t.Fatal(err)
		}
		var restored Locale
		if err := json.Unmarshal(data, &restored); err != nil {
			t.Fatal(err)
		}
		if !tc.got.Equal(restored) || len(Canonicalize(List{tc.got, restored})) != 1 {
			t.Errorf("JSON round trip changed identity from %q to %q", tc.got, restored)
		}
	}
}

func TestMaximizePreservesExtensions(t *testing.T) {
	t.Parallel()

	loc := parseLocaleForTest("zh-u-hc-h23-ca-chinese")
	got := loc.Maximize()
	if got.String() != "zh-Hans-CN-u-ca-chinese-hc-h23" {
		t.Fatalf("Maximize() = %q", got.String())
	}
	if got.Calendar() != "chinese" || got.HourCycle() != "h23" {
		t.Fatalf("extensions = %#v", got)
	}
}

func TestMaximizePreservesLanguageIdentifierSuffixes(t *testing.T) {
	t.Parallel()

	loc := parseLocaleForTest("de-1901-t-en-u-ca-gregory-x-private")
	got := loc.Maximize()
	const want = "de-Latn-DE-1901-t-en-u-ca-gregory-x-private"
	if got.String() != want {
		t.Fatalf("Maximize() = %q, want %q", got.String(), want)
	}
	if got.Calendar() != "gregory" || got.Variants()[0] != "1901" {
		t.Fatalf("Maximize() suffix getters = calendar %q, variants %v", got.Calendar(), got.Variants())
	}
}

func TestMinimizePreservesLanguageIdentifierSuffixes(t *testing.T) {
	t.Parallel()

	loc := parseLocaleForTest("de-Latn-DE-1901-t-en-u-ca-gregory-x-private")
	got := loc.Minimize()
	const want = "de-1901-t-en-u-ca-gregory-x-private"
	if got.String() != want {
		t.Fatalf("Minimize() = %q, want %q", got.String(), want)
	}
	if got.Calendar() != "gregory" || got.Variants()[0] != "1901" {
		t.Fatalf("Minimize() suffix getters = calendar %q, variants %v", got.Calendar(), got.Variants())
	}
}

func TestMinimizePreservesNondefaultRegionAndSuffixes(t *testing.T) {
	t.Parallel()

	loc := parseLocaleForTest("de-Latn-CA-1901-t-en-u-ca-gregory-x-private")
	got := loc.Minimize()
	const want = "de-CA-1901-t-en-u-ca-gregory-x-private"
	if got.String() != want {
		t.Fatalf("Minimize() = %q, want %q", got.String(), want)
	}
}
