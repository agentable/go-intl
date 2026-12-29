package intl_test

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/datetimeformat"
	"github.com/agentable/go-intl/locale"
	"github.com/agentable/go-intl/numberformat"
)

func TestLocaleValuesReleaseLongTags(t *testing.T) {
	t.Parallel()

	tail := strings.Repeat("-abcdefgh", 1024)
	for _, prefix := range []string{"en-Latn-US-x", "en-Latn-US-u-zz"} {
		tag := prefix + tail
		loc := locale.MustParse(tag)
		assertDetachedValues(t, tag, []string{loc.BaseName(), loc.Language(), loc.Script(), loc.Region()},
			"en-Latn-US", "en", "Latn", "US")
	}

	tag := "en-u-ca-gregory-co-phonebk-fw-mon-hc-h23-kf-upper-nu-arab-x" + tail
	loc := locale.MustParse(tag)
	assertDetachedValues(t, tag, []string{
		loc.Calendar(), loc.Collation(), loc.FirstDayOfWeek(), loc.HourCycle(), loc.CaseFirst(), loc.NumberingSystem(),
	}, "gregory", "phonebk", "mon", "h23", "upper", "arab")
	assertDetachedValues(t, tag, loc.Calendars(), "gregory")
	assertDetachedValues(t, tag, loc.Collations(), "phonebk")
	assertDetachedValues(t, tag, loc.HourCycles(), "h23")
	assertDetachedValues(t, tag, loc.NumberingSystems(), "arab")
}

func assertDetachedValues(t *testing.T, tag string, values []string, want ...string) {
	t.Helper()
	if !slices.Equal(values, want) {
		t.Fatalf("values = %q, want %q", values, want)
	}
	// Each value occurs once. A substring would keep the discarded suffix alive.
	for _, value := range values {
		i := strings.Index(tag, value)
		if i < 0 {
			t.Fatalf("tag missing %q", value)
		}
		if reflect.ValueOf(value).Pointer() == reflect.ValueOf(tag[i:]).Pointer() {
			t.Errorf("%q retains the original request", value)
		}
	}
}

func TestResolvedExtensionsReleasePrivateUse(t *testing.T) {
	t.Parallel()

	const resolved = "en-u-ca-gregory-hc-h23-nu-arab"
	tag := resolved + "-x" + strings.Repeat("-abcdefgh", 1024)
	for _, matcher := range []intl.LocaleMatcher{intl.BestFit, intl.Lookup} {
		f, err := datetimeformat.New(tag, datetimeformat.Options{
			LocaleMatcher: matcher, TimeZone: "UTC", Hour: datetimeformat.NumericFieldStyle,
		})
		if err != nil {
			t.Fatal(err)
		}
		got := f.ResolvedOptions()
		if got.Locale.String() != resolved {
			t.Fatalf("%s: resolved options = %+v", matcher, got)
		}
		assertDetachedValues(t, tag, []string{got.Calendar, string(got.HourCycle), got.NumberingSystem}, "gregory", "h23", "arab")
	}
}

func TestSparseLocaleLists(t *testing.T) {
	t.Parallel()

	want := locale.MustParseList("fr-u-ca-gregory", "en-u-nu-arab")
	duplicates := slices.Repeat(want, 128)
	requested := make(locale.List, len(duplicates))
	copy(requested, want)
	for i := len(want); i < len(requested); i++ {
		requested[i] = locale.MustParse("qaa-x-" + strconv.Itoa(i))
	}
	matched, err := numberformat.SupportedLocalesOf(requested, intl.Lookup)
	if err != nil {
		t.Fatal(err)
	}
	for _, got := range []locale.List{locale.Canonicalize(duplicates), matched} {
		if !slices.Equal(got.Strings(), want.Strings()) || cap(got) > len(requested)/2 {
			t.Errorf("sparse result = %v, capacity %d", got, cap(got))
		}
		clear(got)
	}
	if !duplicates[0].Equal(want[0]) || !requested[0].Equal(want[0]) {
		t.Fatal("clearing a result changed its input")
	}
	empty, err := numberformat.SupportedLocalesOf(requested[len(want):], intl.Lookup)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("unsupported locales = %v, %v", empty, err)
	}
}

func TestNumberFormatBestFitRequestIsolation(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ tag, option, wantLocale, system, text string }{
		{"qaa-FR-u-nu-thai", "", "fr-u-nu-thai", "thai", "๑๒๓"},
		{"qaa-FR-u-nu-arab", "", "fr-u-nu-arab", "arab", "١٢٣"},
		{"qaa-FR", "", "fr", "latn", "123"},
		{"qaa-FR-u-nu-thai", "latn", "fr", "latn", "123"},
		{"qaa-FR-u-nu-arab", "arab", "fr-u-nu-arab", "arab", "١٢٣"},
		{"qaa-FR-u-nu-thai", "foobar", "fr-u-nu-thai", "thai", "๑๒๓"},
		{"ar-EG", "", "ar-EG", "arab", "١٢٣"},
		{"ar-EG-x-shop", "", "ar", "latn", "123"},
	} {
		requested := locale.MustParseList(tc.tag)
		digits := 0
		f, err := numberformat.NewForLocales(requested, numberformat.Options{NumberingSystem: tc.option, MaximumFractionDigits: &digits})
		if err != nil {
			t.Fatal(err)
		}
		clear(requested)
		digits = 2
		opts := f.ResolvedOptions()
		if text := f.FormatFloat(123.125); opts.Locale.String() != tc.wantLocale || opts.NumberingSystem != tc.system || text != tc.text {
			t.Errorf("%s with nu=%q resolved %s, %s, %q, want %s, %s, %q", tc.tag, tc.option, opts.Locale, opts.NumberingSystem, text, tc.wantLocale, tc.system, tc.text)
		}
	}
}

func TestNumberFormatLocaleExtensionOption(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name   string
		option string
		want   string
	}{
		{"absent", "", "en-u-nu-arab"},
		{"equal", "arab", "en-u-nu-arab"},
		{"different", "latn", "en"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f, err := numberformat.New("en-u-nu-arab", numberformat.Options{NumberingSystem: tt.option})
			if err != nil {
				t.Fatal(err)
			}
			if got := f.ResolvedOptions().Locale.String(); got != tt.want {
				t.Fatalf("locale = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDateTimeFormatLocaleExtensionOptions(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name    string
		options datetimeformat.Options
		want    string
	}{
		{"absent", datetimeformat.Options{}, "en-u-ca-gregory-hc-h23-nu-arab"},
		{"equal", datetimeformat.Options{Calendar: "gregory", HourCycle: datetimeformat.H23HourCycle, NumberingSystem: "arab"}, "en-u-ca-gregory-hc-h23-nu-arab"},
		{"different numbering system", datetimeformat.Options{Calendar: "gregory", HourCycle: datetimeformat.H23HourCycle, NumberingSystem: "latn"}, "en-u-ca-gregory-hc-h23"},
		{"different hour cycle", datetimeformat.Options{Calendar: "gregory", HourCycle: datetimeformat.H12HourCycle, NumberingSystem: "arab"}, "en-u-ca-gregory-nu-arab"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tt.options.Hour = datetimeformat.NumericFieldStyle
			tt.options.TimeZone = "UTC"
			f, err := datetimeformat.New("en-u-ca-gregory-hc-h23-nu-arab", tt.options)
			if err != nil {
				t.Fatal(err)
			}
			if got := f.ResolvedOptions().Locale.String(); got != tt.want {
				t.Fatalf("locale = %q, want %q", got, tt.want)
			}
		})
	}
}
