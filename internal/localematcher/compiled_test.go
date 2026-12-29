package localematcher

import (
	"fmt"
	"testing"

	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
)

func TestMatcherLookupAndBestFit(t *testing.T) {
	t.Parallel()

	maximizer := func(tag string) string {
		switch tag {
		case "zh-TW", "zh-Hant":
			return "zh-Hant-TW"
		default:
			return tag
		}
	}
	supported := []string{"en", "en-US", "fr", "zh-Hant"}
	matcher := NewMatcher(supported, maximizer)
	tests := []struct {
		name      string
		alg       Algorithm
		requested []string
		want      Result
	}{
		{name: "lookup", alg: AlgorithmLookup, requested: []string{"fr-CA", "en"}, want: Result{Locale: "fr", DataLocale: "fr"}},
		{name: "best fit", alg: AlgorithmBestFit, requested: []string{"zh-TW", "en"}, want: Result{Locale: "zh-TW", DataLocale: "zh-Hant"}},
		{name: "extension", alg: AlgorithmLookup, requested: []string{"en-US-u-nu-thai"}, want: Result{Locale: "en-US", DataLocale: "en-US", Extension: "-u-nu-thai"}},
		{name: "default", alg: AlgorithmBestFit, requested: []string{"ban"}, want: Result{Locale: "en", DataLocale: "en", Distance: 799}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := matcher.Match(tc.requested, "en", tc.alg)
			if got != tc.want {
				t.Fatalf("Matcher.Match() = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestResolveLocaleUsesCompiledMatcher(t *testing.T) {
	t.Parallel()

	matcher := NewMatcher([]string{"th", "en"}, nil)
	got := ResolveLocale(ResolveOptions{
		Algorithm:             AlgorithmLookup,
		Matcher:               matcher,
		Requested:             []string{"th-u-ca-buddhist-nu-thai"},
		DefaultLocale:         "en",
		RelevantExtensionKeys: []string{"ca", "nu"},
		OptionValues:          []Option{{Key: "ca", Value: "gregory"}},
		LocaleData: testLocaleData{
			"th": {
				"ca": []string{"buddhist", "gregory"},
				"nu": []string{"latn", "thai"},
			},
		},
	})
	if got.Locale != "th-u-nu-thai" || got.DataLocale != "th" {
		t.Fatalf("ResolveLocale() = %#v, want th-u-nu-thai / th", got)
	}
	if got.Extensions["ca"] != "gregory" || got.Extensions["nu"] != "thai" {
		t.Fatalf("ResolveLocale().Extensions = %#v, want ca=gregory nu=thai", got.Extensions)
	}
}

func TestResolveLocaleBestFitKeepsExtensionFromMatchedRequest(t *testing.T) {
	t.Parallel()

	matcher := NewMatcher([]string{"zh-Hant", "en"}, func(tag string) string {
		switch tag {
		case "zh-TW", "zh-Hant":
			return "zh-Hant-TW"
		default:
			return tag
		}
	})
	got := ResolveLocale(ResolveOptions{
		Algorithm:             AlgorithmBestFit,
		Matcher:               matcher,
		Requested:             []string{"zh-TW-u-ca-buddhist", "zh-TW-u-ca-gregory"},
		DefaultLocale:         "en",
		RelevantExtensionKeys: []string{"ca"},
		LocaleData: testLocaleData{
			"zh-Hant": {"ca": []string{"gregory", "buddhist"}},
		},
	})
	if got.Locale != "zh-TW-u-ca-buddhist" || got.DataLocale != "zh-Hant" {
		t.Fatalf("ResolveLocale() = %#v, want zh-TW-u-ca-buddhist / zh-Hant", got)
	}
	if got.Extensions["ca"] != "buddhist" {
		t.Fatalf("ResolveLocale().Extensions[ca] = %q, want buddhist", got.Extensions["ca"])
	}
}

func TestMatcherBestFitExactMatchKeepsFirstMatchedRequest(t *testing.T) {
	t.Parallel()

	matcher := NewMatcher([]string{"en", "fr"}, nil)
	got := matcher.Match([]string{"ban", "en-u-nu-thai", "fr-u-nu-latn"}, "de", AlgorithmBestFit)
	if got.Locale != "en" || got.Extension != "-u-nu-thai" || got.Distance != 40 {
		t.Fatalf(`Matcher.Match(best fit exact) = %#v, want locale "en", extension "-u-nu-thai", distance 40`, got)
	}
}

func TestMatcherMapsDerivedAvailableLocaleToDataLocale(t *testing.T) {
	t.Parallel()

	matcher := NewMatcher([]string{"zh-Hant-HK"}, func(tag string) string {
		switch tag {
		case "zh-HK", "zh-Hant-HK":
			return "zh-Hant-HK"
		default:
			return tag
		}
	})
	got := matcher.Match([]string{"zh-HK"}, "en", AlgorithmLookup)
	if got.Locale != "zh-HK" || got.DataLocale != "zh-Hant-HK" {
		t.Fatalf("Matcher.Match(lookup) = %#v, want locale zh-HK data zh-Hant-HK", got)
	}

	got = matcher.Match([]string{"zh-HK"}, "en", AlgorithmBestFit)
	if got.Locale != "zh-HK" || got.DataLocale != "zh-Hant-HK" {
		t.Fatalf("Matcher.Match(best fit) = %#v, want locale zh-HK data zh-Hant-HK", got)
	}
}

func TestMatcherMapsDefaultFallbackToDataLocale(t *testing.T) {
	t.Parallel()

	matcher := NewMatcher([]string{"en-US"}, nil)
	got := matcher.Match([]string{"ban"}, "en", AlgorithmLookup)
	if got.Locale != "en" || got.DataLocale != "en-US" {
		t.Fatalf("Matcher.Match(lookup fallback) = %#v, want locale en data en-US", got)
	}

	got = matcher.Match([]string{"ban"}, "en", AlgorithmBestFit)
	if got.Locale != "en" || got.DataLocale != "en-US" {
		t.Fatalf("Matcher.Match(best fit fallback) = %#v, want locale en data en-US", got)
	}
}

func TestMatcherDerivesDefaultRegionAliasFromMaximizedBase(t *testing.T) {
	t.Parallel()

	matcher := NewMatcher([]string{"en"}, defaultRegionTestMaximizer)
	for _, algorithm := range []Algorithm{AlgorithmLookup, AlgorithmBestFit} {
		got := matcher.Match([]string{"en-US"}, "en", algorithm)
		if got.Locale != "en-US" || got.DataLocale != "en" {
			t.Errorf("Matcher.Match(en-US, %v) = %#v, want locale en-US data en", algorithm, got)
		}
	}
}

func TestMatcherBackedDefaultRegionWinsOverDerivedAlias(t *testing.T) {
	t.Parallel()

	for _, supported := range [][]string{{"en", "en-US"}, {"en-US", "en"}} {
		matcher := NewMatcher(supported, defaultRegionTestMaximizer)
		for _, algorithm := range []Algorithm{AlgorithmLookup, AlgorithmBestFit} {
			got := matcher.Match([]string{"en-US"}, "en", algorithm)
			if got.Locale != "en-US" || got.DataLocale != "en-US" {
				t.Errorf("NewMatcher(%v).Match(en-US, %v) = %#v, want locale/data en-US", supported, algorithm, got)
			}
		}
	}
}

func TestMatcherBestFitSecondRequestPrefersExactData(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		supported []string
		want      string
	}{
		{[]string{"en", "en-US"}, "en-US"},
		{[]string{"en-US", "en"}, "en-US"},
		{[]string{"en"}, "en"},
	} {
		matcher := NewMatcher(tc.supported, defaultRegionTestMaximizer)
		got := matcher.Match([]string{"ko", "en-US-u-nu-thai"}, "", AlgorithmBestFit)
		want := Result{Locale: tc.want, DataLocale: tc.want, Extension: "-u-nu-thai", Distance: 40}
		if got != want {
			t.Errorf("NewMatcher(%v).Match() = %#v, want %#v", tc.supported, got, want)
		}
	}
}

func TestMatcherDoesNotExposeFullMaximizedTagAsAlias(t *testing.T) {
	t.Parallel()

	matcher := NewMatcher([]string{"en"}, defaultRegionTestMaximizer)
	for _, algorithm := range []Algorithm{AlgorithmLookup, AlgorithmBestFit} {
		got := matcher.Match([]string{"en-Latn-US"}, "en", algorithm)
		if got.Locale != "en" || got.DataLocale != "en" {
			t.Errorf("Matcher.Match(en-Latn-US, %v) = %#v, want locale/data en", algorithm, got)
		}
	}
}

func defaultRegionTestMaximizer(tag string) string {
	switch tag {
	case "en", "en-US", "en-Latn-US":
		return "en-Latn-US"
	default:
		return tag
	}
}

func TestLanguageRegionAliasUsesLocaleSubtagGrammar(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		loc  string
		want string
		ok   bool
	}{
		{name: "alpha region", loc: "zh-Hant-HK", want: "zh-HK", ok: true},
		{name: "numeric region", loc: "es-Latn-419", want: "es-419", ok: true},
		{name: "following subtags", loc: "en-Latn-US-posix", want: "en-US-posix", ok: true},
		{name: "invalid script", loc: "en-123-US"},
		{name: "invalid region", loc: "en-Latn-12x"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, ok := languageRegionAlias(tc.loc)
			if got != tc.want || ok != tc.ok {
				t.Fatalf("languageRegionAlias(%q) = %q, %v; want %q, %v", tc.loc, got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestMatcherConcurrentDistinctRequests(t *testing.T) {
	t.Parallel()
	matcher := NewMatcher([]string{"en", "nb", "de"}, cldrlocale.Maximize)
	for i := range 64 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			got := matcher.Match([]string{fmt.Sprintf("nn-x-%06d", i)}, "en", AlgorithmBestFit)
			if got.Locale != "nb" || got.DataLocale != "nb" {
				t.Fatalf("Match = %#v, want nb", got)
			}
		})
	}
}

// Application resources are an exact set; constructor fallback aliases do not
// establish that an application has a translation for another locale.
func TestExactMatcherAvailableResources(t *testing.T) {
	t.Parallel()
	matcher := NewExactMatcher([]string{"de-DE"}, AlgorithmLookup, func(tag string) string {
		t.Fatalf("unexpected maximization of %q during prefix lookup", tag)
		return ""
	})
	got := matcher.Match([]string{"de-AT"}, "", AlgorithmLookup)
	if got.Locale != "" {
		t.Fatalf("lookup returned unavailable resource %q", got.Locale)
	}
	if got := matcher.Match([]string{"de-DE"}, "", AlgorithmLookup); got.Locale != "de-DE" {
		t.Fatalf("exact lookup = %q, want de-DE", got.Locale)
	}
}

func TestMatcherUndeterminedDataRequiresExactMatch(t *testing.T) {
	t.Parallel()
	matcher := NewMatcher([]string{"und-x-archive"}, cldrlocale.Maximize)
	for _, tag := range []string{"en", "en-US", "und", "und-x-app", "und-x-archive-u-nu-thai"} {
		if got := matcher.Match([]string{tag}, "", AlgorithmBestFit); got.Locale != "" {
			t.Errorf("Match(%q) = %#v, want no match", tag, got)
		}
	}
	got := matcher.Match([]string{"und-u-nu-thai-x-archive"}, "", AlgorithmBestFit)
	want := Result{Locale: "und-x-archive", DataLocale: "und-x-archive", Extension: "-u-nu-thai"}
	if got != want {
		t.Errorf("Match = %#v, want %#v", got, want)
	}
}
