package locale

import (
	"errors"
	"strings"
	"testing"
	"time"

	intl "github.com/agentable/go-intl"
)

func TestParsePrivateUseTail(t *testing.T) {
	t.Parallel()
	for _, n := range []int{13, 14, 15, 2048} {
		tag := "en-x" + strings.Repeat("-a", n)
		if got := MustParse(tag).String(); got != tag {
			t.Errorf("%d private subtags: got %q", n, got)
		}
		if _, err := Parse(tag + "-"); !errors.Is(err, intl.ErrInvalidValue) {
			t.Errorf("%d private subtags: trailing separator error = %v", n, err)
		}
	}
}

func TestParseRepeatedUnicodeKeys(t *testing.T) {
	t.Parallel()

	repeated := strings.Repeat("-kn", 2048)
	for _, first := range []string{"-kn", "-kn-false"} {
		tag := "en-u" + first
		loc := MustParse(tag + repeated)
		if loc.String() != tag || loc.Numeric() != (first == "-kn") {
			t.Errorf("first key %s gave %s", first, loc)
		}
	}
	if _, err := Parse("en-u" + repeated + "-!"); !errors.Is(err, intl.ErrInvalidValue) {
		t.Fatalf("invalid trailing subtag error = %v", err)
	}
}

func allUnicodeKeysTag() string {
	var tag strings.Builder
	tag.WriteString("en-u")
	for _, first := range "0123456789abcdefghijklmnopqrstuvwxyz" {
		for second := 'a'; second <= 'z'; second++ {
			tag.WriteByte('-')
			tag.WriteRune(first)
			tag.WriteRune(second)
		}
	}
	return tag.String()
}

func TestParseUnicodeKeySpace(t *testing.T) {
	t.Parallel()

	want := allUnicodeKeysTag()
	input := want + "-0A-abc-KN-false" + strings.Repeat("-ZZ-def", 2048)
	got, err := New(input, Options{})
	if err != nil || got.String() != want || !got.Numeric() {
		t.Fatalf("expected all bare keys in order, got %q, %v", got, err)
	}
	if _, err := Parse(input + "-zz-a1"); !errors.Is(err, intl.ErrInvalidValue) {
		t.Fatalf("invalid key after duplicate = %v, want intl.ErrInvalidValue", err)
	}
}

func TestParseSimpleLocale(t *testing.T) {
	t.Parallel()

	loc, err := Parse("en-US")
	if err != nil {
		t.Fatalf("Parse err = %v", err)
	}
	if got := loc.String(); got != "en-US" {
		t.Fatalf("Tag.String() = %q, want en-US", got)
	}
	if got := loc.BaseName(); got != "en-US" {
		t.Fatalf("BaseName() = %q, want en-US", got)
	}
	if got := loc.Language(); got != "en" {
		t.Fatalf("Language() = %q, want en", got)
	}
	if got := loc.Region(); got != "US" {
		t.Fatalf("Region() = %q, want US", got)
	}
	if got := loc.String(); got != "en-US" {
		t.Fatalf("String() = %q, want en-US", got)
	}
	if loc.Calendar() != "" || loc.Collation() != "" || loc.HourCycle() != "" || loc.CaseFirst() != "" || loc.NumberingSystem() != "" || loc.FirstDayOfWeek() != "" {
		t.Fatalf("extensions = %#v, want empty", loc)
	}
	if loc.Numeric() {
		t.Fatal("Numeric = true, want false")
	}
}

func TestParseCanonicalLanguageAliases(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in   string
		want string
	}{
		{in: "twi", want: "ak"},
		{in: "und-Armn-SU", want: "und-Armn-AM"},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			t.Parallel()
			if got := parseLocaleForTest(tc.in).String(); got != tc.want {
				t.Fatalf("Parse(%q).String() = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestParseVariantGetters(t *testing.T) {
	t.Parallel()

	loc := parseLocaleForTest("en-Latn-US-emodeng")
	if got := loc.Script(); got != "Latn" {
		t.Fatalf("Script() = %q, want Latn", got)
	}
	if got := loc.Variants(); len(got) != 1 || got[0] != "emodeng" {
		t.Fatalf("Variants() = %#v, want emodeng", got)
	}
}

func TestParseBaseNameAndVariantsExcludeExtensions(t *testing.T) {
	t.Parallel()

	loc := parseLocaleForTest("de-1901-t-en-u-ca-gregory-x-private")
	if got, want := loc.BaseName(), "de-1901"; got != want {
		t.Fatalf("BaseName() = %q, want %q", got, want)
	}
	if got := loc.Variants(); len(got) != 1 || got[0] != "1901" {
		t.Fatalf("Variants() = %#v, want [1901]", got)
	}
	if got, want := loc.String(), "de-1901-t-en-u-ca-gregory-x-private"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestParsePrivateUseDoesNotPromoteUnicodeExtension(t *testing.T) {
	t.Parallel()

	loc, err := Parse("en-x-foo-u-ca-gregory")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got := loc.String(); got != "en-x-foo-u-ca-gregory" {
		t.Fatalf("String() = %q, want private-use u preserved", got)
	}
	if got := loc.Calendar(); got != "" {
		t.Fatalf("Calendar() = %q, want empty for private-use u", got)
	}
}

func TestParsePrivateUseKeepsUnicodeAliasTextOpaque(t *testing.T) {
	t.Parallel()

	loc, err := Parse("en-x-foo-u-ca-islamic-civil-fw-0")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got, want := loc.String(), "en-x-foo-u-ca-islamic-civil-fw-0"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	if loc.Calendar() != "" || loc.FirstDayOfWeek() != "" {
		t.Fatalf("private-use extensions promoted to locale fields: calendar=%q firstDayOfWeek=%q", loc.Calendar(), loc.FirstDayOfWeek())
	}
}

func TestParseDoesNotRewriteUnicodeAliasesOutsideUnicodeExtension(t *testing.T) {
	t.Parallel()

	for _, in := range []string{"en-ca-gregorian"} {
		t.Run(in, func(t *testing.T) {
			t.Parallel()

			_, err := Parse(in)
			if !errors.Is(err, intl.ErrInvalidValue) {
				t.Fatalf("Parse(%q) error = %v, want intl.ErrInvalidValue", in, err)
			}
			detail := assertStructuredLocaleError(t, err, intl.InvalidValue)
			if detail.Name != "languageTag" || detail.Value != in || detail.Expected != localeLanguageTagExpected {
				t.Fatalf("Parse(%q) error detail = %+v, want languageTag/%q expected %q", in, detail, in, localeLanguageTagExpected)
			}
		})
	}
	loc, err := Parse("en-ca-islamic-civil")
	if err != nil || loc.String() != "en-CA-civil-islamic" || loc.Calendar() != "" {
		t.Fatalf("unknown variants became Unicode keywords: %s, %v", loc, err)
	}
}

func TestLocaleMaximizeAndMinimize(t *testing.T) {
	t.Parallel()

	if got := parseLocaleForTest("zh").Maximize().String(); got != "zh-Hans-CN" {
		t.Fatalf("Maximize(zh) = %q, want zh-Hans-CN", got)
	}
	if got := parseLocaleForTest("zh-Hans-CN").Minimize().String(); got != "zh" {
		t.Fatalf("Minimize(zh-Hans-CN) = %q, want zh", got)
	}
	if got := parseLocaleForTest("en-Latn-US").Minimize().String(); got != "en" {
		t.Fatalf("Minimize(en-Latn-US) = %q, want en", got)
	}
}

func TestLocaleEqualUsesCanonicalForm(t *testing.T) {
	t.Parallel()

	loc := parseLocaleForTest("en-us-U-Ca-Islamicc-Hc-H23")
	same := parseLocaleForTest("en-US-u-hc-h23-ca-islamic-civil")
	if !loc.Equal(same) {
		t.Fatalf("Equal() = false, want true for %q and %q", loc.String(), same.String())
	}
	different := parseLocaleForTest("en-US-u-ca-buddhist-hc-h23")
	if loc.Equal(different) {
		t.Fatalf("Equal() = true, want false for %q and %q", loc.String(), different.String())
	}
}

func TestLocaleNewAppliesAndValidatesOptions(t *testing.T) {
	t.Parallel()

	loc, err := New("en-US-emodeng", Options{
		Language:        "FR",
		Script:          "latn",
		Region:          "ca",
		Calendar:        "islamicc",
		Collation:       "phonebk",
		HourCycle:       "h23",
		CaseFirst:       "upper",
		Numeric:         new(false),
		NumberingSystem: "ARAB",
		FirstDayOfWeek:  "0",
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if got, want := loc.String(), "fr-Latn-CA-emodeng-u-ca-islamic-civil-co-phonebk-fw-sun-hc-h23-kf-upper-kn-false-nu-arab"; got != want {
		t.Fatalf("New().String() = %q, want %q", got, want)
	}

	for _, tc := range []struct {
		name         string
		opts         Options
		wantName     string
		wantValue    string
		wantExpected string
	}{
		{
			name:         "invalid language",
			opts:         Options{Language: "abcd"},
			wantName:     "language",
			wantValue:    "abcd",
			wantExpected: "a well-formed BCP 47 language subtag",
		},
		{
			name:         "invalid script",
			opts:         Options{Script: "1"},
			wantName:     "script",
			wantValue:    "1",
			wantExpected: "a well-formed BCP 47 script subtag",
		},
		{
			name:         "invalid region",
			opts:         Options{Region: "abcd"},
			wantName:     "region",
			wantValue:    "abcd",
			wantExpected: "a well-formed BCP 47 region subtag",
		},
		{
			name:         "invalid calendar",
			opts:         Options{Calendar: "bad!"},
			wantName:     "calendar",
			wantValue:    "bad!",
			wantExpected: "a well-formed Unicode locale type",
		},
		{
			name:         "invalid numbering system",
			opts:         Options{NumberingSystem: "bad!"},
			wantName:     "numberingSystem",
			wantValue:    "bad!",
			wantExpected: "a well-formed Unicode locale type",
		},
		{
			name:         "invalid hour cycle",
			opts:         Options{HourCycle: "h99"},
			wantName:     "hourCycle",
			wantValue:    "h99",
			wantExpected: `one of "h11", "h12", "h23", "h24"`,
		},
		{
			name:         "invalid case first",
			opts:         Options{CaseFirst: "middle"},
			wantName:     "caseFirst",
			wantValue:    "middle",
			wantExpected: `one of "upper", "lower", "false"`,
		},
		{
			name:         "invalid first day",
			opts:         Options{FirstDayOfWeek: "8"},
			wantName:     "firstDayOfWeek",
			wantValue:    "8",
			wantExpected: "a Unicode locale type or weekday number from 0 through 7",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := New("iw-il-u-nu-arab", tc.opts)
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("New(%s) error = %v, want intl.ErrInvalidOption", tc.name, err)
			}
			detail := assertStructuredLocaleError(t, err, intl.InvalidOption)
			if detail.Locale != "he-IL-u-nu-arab" {
				t.Errorf("New(%s) error locale = %q, want he-IL-u-nu-arab", tc.name, detail.Locale)
			}
			if detail.Name != tc.wantName || detail.Value != tc.wantValue || detail.Expected != tc.wantExpected {
				t.Fatalf("New(%s) error detail = %+v, want name=%q value=%q expected=%q", tc.name, detail, tc.wantName, tc.wantValue, tc.wantExpected)
			}
		})
	}
}

func TestLocaleNewInvalidExtensionOptionPreservesNormalizerCause(t *testing.T) {
	t.Parallel()

	_, err := New("iw-il-u-nu-arab", Options{Language: "en", Calendar: "bad!", HourCycle: "!"})
	detail := assertStructuredLocaleError(t, err, intl.InvalidOption)
	if detail.Name != "calendar" || detail.Locale != "he-IL-u-nu-arab" {
		t.Errorf("first invalid option = %q for %q, want calendar for he-IL-u-nu-arab", detail.Name, detail.Locale)
	}
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("New() error = %v, want intl.ErrInvalidOption", err)
	}
	if !errors.Is(err, errInvalidLocaleOptionValue) {
		t.Fatalf("New() error = %v, want errInvalidLocaleOptionValue cause", err)
	}
}

func TestLocaleInfoUsesExtensionsAndRegionFallbacks(t *testing.T) {
	t.Parallel()

	loc := parseLocaleForTest("en-u-ca-buddhist-co-phonebk-hc-h23-nu-thai-fw-fri-rg-gbzzzz")
	if got := loc.Calendars(); len(got) != 1 || got[0] != "buddhist" {
		t.Fatalf("Calendars() = %v, want [buddhist]", got)
	}
	if got := loc.Collations(); len(got) != 1 || got[0] != "phonebk" {
		t.Fatalf("Collations() = %v, want [phonebk]", got)
	}
	if got := loc.HourCycles(); len(got) != 1 || got[0] != "h23" {
		t.Fatalf("HourCycles() = %v, want [h23]", got)
	}
	if got := loc.NumberingSystems(); len(got) != 1 || got[0] != "thai" {
		t.Fatalf("NumberingSystems() = %v, want [thai]", got)
	}
	if got := loc.WeekInfo().FirstDay; got != time.Friday {
		t.Fatalf("WeekInfo().FirstDay = %v, want Friday", got)
	}

	subdivision := parseLocaleForTest("en-u-sd-gbusct")
	if zones := subdivision.TimeZones(); len(zones) != 0 {
		t.Fatalf("TimeZones() for subdivision-only locale = %v, want nil without explicit region", zones)
	}
	if got := subdivision.WeekInfo().FirstDay; got != time.Monday {
		t.Fatalf("WeekInfo() first day via subdivision = %v, want Monday", got)
	}
}

func TestLocaleTextInfoAndUnmarshalText(t *testing.T) {
	t.Parallel()

	if got := parseLocaleForTest("ar").TextInfo().Direction; got != RTL {
		t.Fatalf("TextInfo(ar).Direction = %q, want rtl", got)
	}
	var loc Locale
	if err := loc.UnmarshalText([]byte("fr-CA")); err != nil {
		t.Fatalf("UnmarshalText(fr-CA) error = %v", err)
	}
	if got := loc.String(); got != "fr-CA" {
		t.Fatalf("UnmarshalText(fr-CA) = %q, want fr-CA", got)
	}
	if err := loc.UnmarshalText([]byte("bad_locale")); !errors.Is(err, intl.ErrInvalidValue) {
		t.Fatalf("UnmarshalText(bad_locale) error = %v, want intl.ErrInvalidValue", err)
	}
}

func TestParseInvalidLocale(t *testing.T) {
	t.Parallel()

	for _, in := range []string{
		"", "xx-abcdx-", "x-private", "\u212A\u212A", "en-u-ca-\u212Aarab",
		"i-klingon", "en-GB-oed", "zh-cmn",
		"en_US", "en-x-foo_bar", "en-a-foo_bar", "en-t-en_US",
		"en-1901-1901", "en-emodeng-EMODENG", "en-1901-1901-u-ca-gregory", "zh-guoyu-guoyu",
		"en-a-foo-a-bar", "en-a-foo-A-bar", "en-u-ca-gregory-u-nu-latn",
		"en-t-de-t-fr", "en-t-de-1901-1901", "en-t-en-emodeng-EMODENG-m0-ungegn",
	} {
		t.Run(in, func(t *testing.T) {
			t.Parallel()
			for _, entry := range []struct {
				name string
				call func(string) error
			}{
				{"Parse", func(s string) error { _, err := Parse(s); return err }},
				{"ParseList", func(s string) error { _, err := ParseList("en", s); return err }},
				{"New", func(s string) error { _, err := New(s, Options{}); return err }},
				{"New with invalid script", func(s string) error { _, err := New(s, Options{Script: "!"}); return err }},
			} {
				t.Run(entry.name, func(t *testing.T) {
					t.Parallel()
					err := entry.call(in)
					if !errors.Is(err, intl.ErrInvalidValue) {
						t.Fatalf("%s(%q) err = %v, want ErrInvalidValue", entry.name, in, err)
					}
					detail := assertStructuredLocaleError(t, err, intl.InvalidValue)
					if detail.Locale != "" {
						t.Errorf("invalid tag %q has error locale %q", in, detail.Locale)
					}
					if detail.Name != "languageTag" || detail.Value != in || detail.Expected != localeLanguageTagExpected {
						t.Fatalf("%s(%q) error detail = %+v, want languageTag/%q expected %q", entry.name, in, detail, in, localeLanguageTagExpected)
					}
				})
			}
		})
	}
}

func assertStructuredLocaleError(t *testing.T, err error, kind intl.ErrorKind) *intl.Error {
	t.Helper()

	detail, ok := errors.AsType[*intl.Error](err)
	if !ok {
		t.Fatalf("error = %v, want *intl.Error", err)
	}
	if detail.Kind != kind {
		t.Fatalf("error kind = %v, want %v", detail.Kind, kind)
	}
	if detail.Owner != "locale" {
		t.Fatalf("error owner = %q, want locale", detail.Owner)
	}
	return detail
}

func TestParseLocaleForTestHelper(t *testing.T) {
	t.Parallel()

	if got := parseLocaleForTest("en").String(); got != "en" {
		t.Fatalf("parseLocaleForTest(en).String() = %q, want en", got)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("parseLocaleForTest(bad) did not panic")
		}
	}()
	_ = parseLocaleForTest("")
}
