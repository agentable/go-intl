package locale

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	intl "github.com/agentable/go-intl"
)

func TestNewWithOptions(t *testing.T) {
	t.Parallel()

	loc, err := New("ja", Options{Calendar: "japanese", HourCycle: "h23"})
	if err != nil {
		t.Fatalf("New err = %v", err)
	}
	if got := loc.String(); got != "ja-u-ca-japanese-hc-h23" {
		t.Fatalf("String() = %q, want ja-u-ca-japanese-hc-h23", got)
	}
}

func TestUnicodeTypeAliasesAreCanonicalizedByKey(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		in   string
		want string
	}{
		{name: "deprecated calendar", in: "en-u-ca-islamicc", want: "en-u-ca-islamic-civil"},
		{name: "canonical calendar", in: "en-u-ca-islamic-civil", want: "en-u-ca-islamic-civil"},
		{name: "measurement system", in: "en-u-ms-imperial", want: "en-u-ms-uksystem"},
		{name: "calendar value under collation key", in: "en-u-co-islamicc", want: "en-u-co-islamicc"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			loc, err := Parse(tc.in)
			if err != nil {
				t.Fatalf("Parse(%q) error = %v", tc.in, err)
			}
			if got := loc.String(); got != tc.want {
				t.Fatalf("Parse(%q).String() = %q, want %q", tc.in, got, tc.want)
			}
		})
	}

	loc, err := New("en-u-kn-yes", Options{Calendar: "ISLAMICC", Collation: "yes", NumberingSystem: "yes"})
	if err != nil {
		t.Fatal(err)
	}
	if loc.String() != "en-u-ca-islamic-civil-co-yes-kn-nu-yes" || !loc.Numeric() ||
		loc.Collation() != "yes" || loc.NumberingSystem() != "yes" {
		t.Errorf("key-specific aliases = %s, numeric %t, collation %q, numbering system %q",
			loc, loc.Numeric(), loc.Collation(), loc.NumberingSystem())
	}
}

func TestUnicodeTypeAliasDoesNotMakeMalformedInputValid(t *testing.T) {
	t.Parallel()

	if _, err := Parse("en-u-ca-gregorian"); !errors.Is(err, intl.ErrInvalidValue) {
		t.Fatalf("Parse(en-u-ca-gregorian) error = %v, want intl.ErrInvalidValue", err)
	}
	if _, err := New("en", Options{Calendar: "gregorian"}); !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("New(calendar=gregorian) error = %v, want intl.ErrInvalidOption", err)
	}
}

func TestNewOptionsOverrideTagExtensions(t *testing.T) {
	t.Parallel()

	loc, err := New("en-US-u-ca-buddhist-hc-h12", Options{Calendar: "gregory", HourCycle: "h23"})
	if err != nil {
		t.Fatalf("New err = %v", err)
	}
	if got := loc.String(); got != "en-US-u-ca-gregory-hc-h23" {
		t.Fatalf("String() = %q, want en-US-u-ca-gregory-hc-h23", got)
	}
}

func TestNewReplacesLongCalendar(t *testing.T) {
	t.Parallel()

	tag := "en-t-iw-u-ca-old" + strings.Repeat("-abcdefgh", 1024) + "-kn-nu-arab-x-keep"
	loc, err := New(tag, Options{Calendar: "islamicc"})
	if err != nil {
		t.Fatal(err)
	}
	const want = "en-t-he-u-ca-islamic-civil-kn-nu-arab-x-keep"
	if loc.String() != want || loc.Calendar() != "islamic-civil" || !loc.Numeric() || loc.NumberingSystem() != "arab" {
		t.Fatalf("New() = %q, want %q with matching keywords", loc, want)
	}
}

func TestNewLanguageIdentifierOptions(t *testing.T) {
	t.Parallel()

	loc, err := New("en-US-pinyin-u-nu-arab", Options{
		Language: "ZH",
		Script:   "hANS",
		Region:   "cn",
	})
	if err != nil {
		t.Fatalf("New language options err = %v", err)
	}
	if got, want := loc.String(), "zh-Hans-CN-pinyin-u-nu-arab"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	if got := loc.Variants(); len(got) != 1 || got[0] != "pinyin" {
		t.Fatalf("Variants() = %#v, want pinyin", got)
	}
}

func TestNewLanguageIdentifierOptionsPreserveExtensions(t *testing.T) {
	t.Parallel()

	loc, err := New("de-1901-t-en-u-ca-gregory-x-private", Options{
		Language: "fr",
		Script:   "Latn",
		Region:   "CA",
	})
	if err != nil {
		t.Fatalf("New language options error = %v", err)
	}
	const want = "fr-Latn-CA-1901-t-en-u-ca-gregory-x-private"
	if got := loc.String(); got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}

	if got, want := loc.BaseName(), "fr-Latn-CA-1901"; got != want {
		t.Fatalf("BaseName() = %q, want %q", got, want)
	}
	if got := loc.Variants(); len(got) != 1 || got[0] != "1901" {
		t.Fatalf("Variants() = %#v, want [1901]", got)
	}
	if got, want := loc.Calendar(), "gregory"; got != want {
		t.Fatalf("Calendar() = %q, want %q", got, want)
	}
}

func TestNewLanguageOptionsPreserveExplicitUnknownSubtags(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		tag  string
		opts Options
		want string
	}{
		{"en-Zzzz-ZZ", Options{Language: "fr"}, "fr-Zzzz-ZZ"},
		{"en-Zzzz-ZZ", Options{Script: "Latn"}, "en-Latn-ZZ"},
		{"en-Zzzz-ZZ", Options{Region: "GB"}, "en-Zzzz-GB"},
		{"en-Zzzz", Options{Region: "GB"}, "en-Zzzz-GB"},
		{"en-ZZ", Options{Script: "Latn"}, "en-Latn-ZZ"},
		{"en-Latn-US", Options{Script: "Zzzz"}, "en-Zzzz-US"},
		{"en-Latn-US", Options{Region: "ZZ"}, "en-Latn-ZZ"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			t.Parallel()
			for _, suffix := range []string{"", "-emodeng-t-en-u-ca-gregory-x-private"} {
				loc, err := New(tc.tag+suffix, tc.opts)
				if err != nil {
					t.Fatal(err)
				}
				if got, want := loc.String(), tc.want+suffix; got != want {
					t.Errorf("New(%q) = %q, want %q", tc.tag+suffix, got, want)
				}
			}
		})
	}
}

func TestNewTreatsEmptyStringOptionsAsOmitted(t *testing.T) {
	t.Parallel()

	const tag = "iw-IL-t-en-u-ca-islamicc-kn-yes-x-keep"
	for _, tc := range []struct {
		in, want string
		numeric  *bool
		enabled  bool
	}{
		{"en-US-u-ca-gregory-hc-h23", "en-US-u-ca-gregory-hc-h23", nil, false},
		{tag, "he-IL-t-en-u-ca-islamic-civil-kn-x-keep", nil, true},
		{tag, "he-IL-t-en-u-ca-islamic-civil-kn-false-x-keep", new(false), false},
	} {
		loc, err := New(tc.in, Options{Numeric: tc.numeric})
		if err != nil {
			t.Fatal(err)
		}
		if loc.String() != tc.want || loc.Numeric() != tc.enabled {
			t.Errorf("New(%q) = %q, numeric %t, want %q, numeric %t", tc.in, loc, loc.Numeric(), tc.want, tc.enabled)
		}
	}
}

func TestNewNormalizesRawOptionValuesDuringValidation(t *testing.T) {
	t.Parallel()

	loc, err := New("en", Options{
		Calendar:        "GREGORY",
		HourCycle:       "h23",
		CaseFirst:       "upper",
		NumberingSystem: "ARAB",
		FirstDayOfWeek:  "MON",
	})
	if err != nil {
		t.Fatalf("New err = %v", err)
	}
	if got, want := loc.String(), "en-u-ca-gregory-fw-mon-hc-h23-kf-upper-nu-arab"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	if got := loc.Calendar(); got != "gregory" {
		t.Fatalf("Calendar() = %q, want gregory", got)
	}
	if got := loc.HourCycle(); got != "h23" {
		t.Fatalf("HourCycle() = %q, want h23", got)
	}
	if got := loc.CaseFirst(); got != "upper" {
		t.Fatalf("CaseFirst() = %q, want upper", got)
	}
	if got := loc.NumberingSystem(); got != "arab" {
		t.Fatalf("NumberingSystem() = %q, want arab", got)
	}
	if got := loc.FirstDayOfWeek(); got != "mon" {
		t.Fatalf("FirstDayOfWeek() = %q, want mon", got)
	}
}

func TestNewRejectsUnicodeFoldedTypeOptions(t *testing.T) {
	t.Parallel()

	const foldedASCII = "\u212Aarab"
	for _, tc := range []struct {
		name string
		opts Options
	}{
		{name: "calendar", opts: Options{Calendar: foldedASCII}},
		{name: "collation", opts: Options{Collation: foldedASCII}},
		{name: "numberingSystem", opts: Options{NumberingSystem: foldedASCII}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := New("en", tc.opts)
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("New(%s) error = %v, want intl.ErrInvalidOption", tc.name, err)
			}
			detail := assertStructuredLocaleError(t, err, intl.InvalidOption)
			if detail.Name != tc.name || detail.Value != foldedASCII || detail.Expected != localeUnicodeTypeExpected {
				t.Fatalf("New(%s) error detail = %+v, want name=%q value=%q expected %q",
					tc.name, detail, tc.name, foldedASCII, localeUnicodeTypeExpected)
			}
		})
	}
}

func TestNewRejectsNonASCIIEnumOptions(t *testing.T) {
	t.Parallel()

	const foldedASCII = "\u212A"
	for _, tc := range []struct {
		name     string
		opts     Options
		value    string
		expected string
	}{
		{name: "hourCycle", opts: Options{HourCycle: foldedASCII + "23"}, value: foldedASCII + "23", expected: localeHourCycleExpected},
		{name: "caseFirst", opts: Options{CaseFirst: foldedASCII + "upper"}, value: foldedASCII + "upper", expected: localeCaseFirstExpected},
		{name: "firstDayOfWeek", opts: Options{FirstDayOfWeek: foldedASCII + "mon"}, value: foldedASCII + "mon", expected: localeFirstDayExpected},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := New("en", tc.opts)
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("New(%s) error = %v, want intl.ErrInvalidOption", tc.name, err)
			}
			detail := assertStructuredLocaleError(t, err, intl.InvalidOption)
			if detail.Name != tc.name || detail.Value != tc.value || detail.Expected != tc.expected {
				t.Fatalf("New(%s) error detail = %+v, want name=%q value=%q expected %q",
					tc.name, detail, tc.name, tc.value, tc.expected)
			}
		})
	}
}

func TestLocaleNewRejectsInvalidOption(t *testing.T) {
	t.Parallel()

	_, err := New("en", Options{HourCycle: "h25"})
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("New err = %v, want intl.ErrInvalidOption", err)
	}
}

func TestNewCanonicalizesNumericFirstDayOfWeek(t *testing.T) {
	t.Parallel()

	tests := []struct {
		value string
		want  string
	}{
		{value: "0", want: "sun"},
		{value: "1", want: "mon"},
		{value: "2", want: "tue"},
		{value: "3", want: "wed"},
		{value: "4", want: "thu"},
		{value: "5", want: "fri"},
		{value: "6", want: "sat"},
		{value: "7", want: "sun"},
	}
	for _, tc := range tests {
		t.Run(tc.value, func(t *testing.T) {
			t.Parallel()

			loc, err := New("en-US", Options{FirstDayOfWeek: tc.value})
			if err != nil {
				t.Fatalf("New err = %v", err)
			}
			if got, want := loc.String(), "en-US-u-fw-"+tc.want; got != want {
				t.Fatalf("String() = %q, want %q", got, want)
			}
			if got := loc.FirstDayOfWeek(); got != tc.want {
				t.Fatalf("FirstDayOfWeek() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNewNumericOptionPresence(t *testing.T) {
	t.Parallel()

	enabled, err := New("en-US", Options{Numeric: new(true)})
	if err != nil {
		t.Fatalf("New numeric=true err = %v", err)
	}
	if got, want := enabled.String(), "en-US-u-kn"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}

	disabled, err := New("en-US-u-kn", Options{Numeric: new(false)})
	if err != nil {
		t.Fatalf("New numeric=false err = %v", err)
	}
	if got, want := disabled.String(), "en-US-u-kn-false"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	if disabled.Numeric() {
		t.Fatal("Numeric() = true, want false")
	}

	enabledOverride, err := New("en-US-u-kn-false", Options{Numeric: new(true)})
	if err != nil {
		t.Fatalf("New numeric=true overriding false err = %v", err)
	}
	if got, want := enabledOverride.String(), "en-US-u-kn"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	if !enabledOverride.Numeric() {
		t.Fatal("Numeric() = false, want true")
	}
}

func TestEqual(t *testing.T) {
	t.Parallel()

	a := parseLocaleForTest("en-us-u-hc-h23-ca-islamicc")
	b := parseLocaleForTest("en-US-u-ca-islamic-civil-hc-h23")
	if !a.Equal(b) {
		t.Fatalf("%q Equal(%q) = false, want true", a.String(), b.String())
	}
	if a.Equal(parseLocaleForTest("en-US-u-ca-buddhist-hc-h23")) {
		t.Fatal("Equal returned true for different calendar")
	}
}

func TestTextMarshaling(t *testing.T) {
	t.Parallel()

	loc := parseLocaleForTest("en-US-u-hc-h23")
	text, err := loc.MarshalText()
	if err != nil {
		t.Fatalf("MarshalText err = %v", err)
	}
	if string(text) != "en-US-u-hc-h23" {
		t.Fatalf("MarshalText = %q", text)
	}
	var got Locale
	if err := got.UnmarshalText(text); err != nil {
		t.Fatalf("UnmarshalText err = %v", err)
	}
	if !got.Equal(loc) {
		t.Fatalf("UnmarshalText = %q, want %q", got.String(), loc.String())
	}
}

func TestNewPreservesExistingVariantsWhenLanguageOptionsChange(t *testing.T) {
	t.Parallel()

	loc, err := New("de-1901", Options{Region: "AT"})
	if err != nil {
		t.Fatalf("New err = %v", err)
	}
	if got, want := loc.String(), "de-AT-1901"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	variants := loc.Variants()
	if len(variants) != 1 || variants[0] != "1901" {
		t.Fatalf("Variants() = %#v, want [1901]", variants)
	}
}

func TestUnmarshalTextRejectsInvalidLocale(t *testing.T) {
	t.Parallel()

	var loc Locale
	if err := loc.UnmarshalText([]byte("")); !errors.Is(err, intl.ErrInvalidValue) {
		t.Fatalf("UnmarshalText(empty) error = %v, want intl.ErrInvalidValue", err)
	}
}

func TestNewValidatesOnlyExplicitUnicodeOptions(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, tag string
		opts      Options
		want      string
		bad       bool
	}{
		{name: "unknown tag", tag: "en-u-hc-h25-kf-middle", want: "en-u-hc-h25-kf-middle"},
		{name: "override unknown", tag: "en-u-hc-h25", opts: Options{HourCycle: "h23"}, want: "en-u-hc-h23"},
		{name: "hour casing", tag: "en", opts: Options{HourCycle: "H23"}, bad: true},
		{name: "case first casing", tag: "en", opts: Options{CaseFirst: "UPPER"}, bad: true},
		{name: "unknown weekday", tag: "en-US", opts: Options{FirstDayOfWeek: "funday"}, want: "en-US-u-fw-funday"},
		{name: "weekday compound type", tag: "en", opts: Options{FirstDayOfWeek: "foo-bar"}, want: "en-u-fw-foo-bar"},
		{name: "weekday malformed", tag: "en", opts: Options{FirstDayOfWeek: "foo_b ar"}, bad: true},
		{name: "empty presence", tag: "en-u-ca", want: "en-u-ca"},
		{name: "true option", tag: "en", opts: Options{Calendar: "true"}, want: "en-u-ca"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			loc, err := New(tc.tag, tc.opts)
			if tc.bad {
				if !errors.Is(err, intl.ErrInvalidOption) {
					t.Fatalf("error = %v, want invalid option", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := loc.String(); got != tc.want {
				t.Fatalf("String() = %q, want %q", got, tc.want)
			}
			if tc.name == "true option" && loc.Calendar() != "" {
				t.Fatalf("Calendar() = %q, want empty type", loc.Calendar())
			}
		})
	}
}

func TestUnicodeKeyGrammar(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		tag   string
		valid bool
	}{
		{"en-u-00", false}, {"en-u-a0", false}, {"en-u-A0-foobar", false},
		{"en-u-0a", true}, {"en-u-aa", true}, {"EN-u-0A", true},
		{"en-u-attr-0a-foobar-aa-x-private", true},
	} {
		t.Run(tc.tag, func(t *testing.T) {
			t.Parallel()
			for name, parse := range map[string]func(string) (Locale, error){"Parse": Parse, "New": func(tag string) (Locale, error) { return New(tag, Options{}) }} {
				_, err := parse(tc.tag)
				if tc.valid {
					if err != nil {
						t.Fatalf("%s(%q): %v", name, tc.tag, err)
					}
				} else {
					if !errors.Is(err, intl.ErrInvalidValue) {
						t.Fatalf("%s(%q) error = %v, want invalid value", name, tc.tag, err)
					}
					detail := assertStructuredLocaleError(t, err, intl.InvalidValue)
					if detail.Value != tc.tag {
						t.Fatalf("error value = %q, want %q", detail.Value, tc.tag)
					}
				}
			}
		})
	}
}

func TestVariantsOption(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ value, want string }{
		{"1996", "1996"}, {"FONIPA", "fonipa"}, {"foobar", "foobar"}, {"1996-fonipa", "1996-fonipa"},
	} {
		t.Run(tc.value, func(t *testing.T) {
			loc, err := New("de-1901-t-en-u-nu-latn-x-private", Options{Variants: tc.value})
			if err != nil {
				t.Fatal(err)
			}
			if want := "de-" + tc.want + "-t-en-u-nu-latn-x-private"; loc.String() != want {
				t.Fatalf("got %s, want %s", loc, want)
			}
		})
	}
	for _, tc := range []struct{ input, want string }{
		{"en-US-posix", "en-US-fonipa"},
		{"en-US-u-va-posix", "en-US-fonipa-u-va-posix"},
	} {
		loc, err := New(tc.input, Options{Variants: "fonipa"})
		if err != nil || loc.String() != tc.want || loc.BaseName() != "en-US-fonipa" {
			t.Errorf("override variants in %s = %s (base %s), %v", tc.input, loc, loc.BaseName(), err)
		}
	}
	for _, value := range []string{"abcd", "1996-1996", "POSIX-posix", "1996-", "1996-u-ca-gregory"} {
		if _, err := New("de", Options{Variants: value}); !errors.Is(err, intl.ErrInvalidOption) {
			t.Errorf("Variants(%q): %v", value, err)
		}
	}
}

func BenchmarkVariantsOption(b *testing.B) {
	for _, n := range []int{1, 1024, 2048, 4096} {
		variants := make([]string, n)
		for i := range variants {
			variants[i] = fmt.Sprintf("v%04d", i)
		}
		opts := Options{Variants: strings.Join(variants, "-")}
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := New("de", opts); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
