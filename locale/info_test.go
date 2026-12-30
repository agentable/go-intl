package locale

import (
	"encoding/json/v2"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/testcontract"
)

func TestGetWeekInfo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		in             string
		firstDayOption string
		wantTag        string
		firstDay       time.Weekday
		weekend        []time.Weekday
	}{
		{name: "US default", in: "en-US", firstDay: time.Sunday, weekend: []time.Weekday{time.Saturday, time.Sunday}},
		{name: "German default", in: "de-DE", firstDay: time.Monday, weekend: []time.Weekday{time.Saturday, time.Sunday}},
		{name: "tag keyword", in: "en-US-u-fw-mon", firstDay: time.Monday, weekend: []time.Weekday{time.Saturday, time.Sunday}},
		{name: "Morocco inherits world week data", in: "ar-EG-u-rg-mazzzz", firstDay: time.Monday, weekend: []time.Weekday{time.Saturday, time.Sunday}},
		{name: "weekday and region override inferred Egypt", in: "ar-u-fw-sun-rg-mazzzz-x-shop", firstDay: time.Sunday, weekend: []time.Weekday{time.Saturday, time.Sunday}},
		{name: "weekday preserves Nigerian weekend", in: "ar-EG-u-fw-fri-rg-ngzzzz", firstDay: time.Friday, weekend: []time.Weekday{time.Saturday, time.Sunday}},
		{name: "unknown region preserves Egyptian week", in: "ar-EG-u-rg-zzzzzz", firstDay: time.Saturday, weekend: []time.Weekday{time.Friday, time.Saturday}},
		{name: "ISO calendar preserves Egyptian weekend", in: "ar-EG-u-ca-iso8601", firstDay: time.Monday, weekend: []time.Weekday{time.Friday, time.Saturday}},
		{name: "ISO calendar before subdivision", in: "en-u-ca-iso8601-sd-usca", firstDay: time.Monday, weekend: []time.Weekday{time.Saturday, time.Sunday}},
		{name: "same region override before ISO calendar", in: "en-US-u-ca-iso8601-rg-uszzzz", firstDay: time.Sunday, weekend: []time.Weekday{time.Saturday, time.Sunday}},
		{name: "weekday before region and ISO calendar", in: "ar-EG-u-ca-iso8601-fw-fri-rg-uszzzz", firstDay: time.Friday, weekend: []time.Weekday{time.Saturday, time.Sunday}},
		{name: "unknown weekday and region leave ISO calendar in effect", in: "en-US-u-ca-iso8601-fw-xyz-rg-qqzzzz", firstDay: time.Monday, weekend: []time.Weekday{time.Saturday, time.Sunday}},
		{name: "numeric option 2", in: "en-US", firstDayOption: "2", firstDay: time.Tuesday, weekend: []time.Weekday{time.Saturday, time.Sunday}},
		{name: "numeric option 3", in: "en-US", firstDayOption: "3", firstDay: time.Wednesday, weekend: []time.Weekday{time.Saturday, time.Sunday}},
		{name: "numeric option 4", in: "en-US", firstDayOption: "4", firstDay: time.Thursday, weekend: []time.Weekday{time.Saturday, time.Sunday}},
		{name: "numeric option 5", in: "en-US", firstDayOption: "5", firstDay: time.Friday, weekend: []time.Weekday{time.Saturday, time.Sunday}},
		{name: "numeric option 6", in: "en-US", firstDayOption: "6", firstDay: time.Saturday, weekend: []time.Weekday{time.Saturday, time.Sunday}},
		{name: "Sunday zero", in: "de-DE", firstDayOption: "0", wantTag: "de-DE-u-fw-sun", firstDay: time.Sunday, weekend: []time.Weekday{time.Saturday, time.Sunday}},
		{name: "Sunday seven", in: "de-DE", firstDayOption: "7", wantTag: "de-DE-u-fw-sun", firstDay: time.Sunday, weekend: []time.Weekday{time.Saturday, time.Sunday}},
		{name: "unknown numeric type", in: "de-DE", firstDayOption: "007", wantTag: "de-DE-u-fw-007", firstDay: time.Monday, weekend: []time.Weekday{time.Saturday, time.Sunday}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			opts := Options{}
			if tc.firstDayOption != "" {
				opts.FirstDayOfWeek = tc.firstDayOption
			}
			loc, err := New(tc.in, opts)
			if err != nil {
				t.Fatal(err)
			}
			if tc.wantTag != "" && loc.String() != tc.wantTag {
				t.Errorf("String() = %q, want %q", loc.String(), tc.wantTag)
			}
			got := loc.WeekInfo()
			if got.FirstDay != tc.firstDay || !slices.Equal(got.Weekend, tc.weekend) {
				t.Fatalf("WeekInfo() = %#v", got)
			}
		})
	}
}

func TestNumericRegionPreferences(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		tag, control   string
		first, weekend time.Weekday
		hours          []string
	}{
		{"ar-EG-u-rg-826zzzz", "ar-EG-u-rg-gbzzzz", time.Monday, time.Saturday, []string{"h23", "h12"}},
		{"ar-EG-u-rg-000zzzz", "ar-EG", time.Saturday, time.Friday, []string{"h12", "h23"}},
		{"ar-u-sd-840ca", "ar-u-sd-usca", time.Sunday, time.Saturday, []string{"h12", "h23"}},
		{"ar-EG-u-sd-840ca", "ar-EG", time.Saturday, time.Friday, []string{"h12", "h23"}},
	} {
		for _, tag := range []string{tc.tag, tc.control} {
			loc := parseLocaleForTest(tag)
			week := loc.WeekInfo()
			if week.FirstDay != tc.first || !slices.Equal(week.Weekend, []time.Weekday{tc.weekend, (tc.weekend + 1) % 7}) || !slices.Equal(loc.HourCycles(), tc.hours) {
				t.Errorf("%s: week = %+v, hours = %v", tag, week, loc.HourCycles())
			}
		}
	}
}

func TestLocaleInfoRegionPreference(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		in         string
		calendars  []string
		hourCycles []string
		firstDay   time.Weekday
	}{
		{
			name:      "rg overrides calendar preference",
			in:        "en-US-u-rg-thzzzz",
			calendars: []string{"gregory"},
			firstDay:  time.Sunday,
		},
		{
			name:       "rg overrides hour cycle and week preference",
			in:         "en-US-u-rg-gbzzzz",
			hourCycles: []string{"h23", "h12"},
			firstDay:   time.Monday,
		},
		{
			name:       "sd supplies region when base locale has none",
			in:         "und-u-sd-gbeng",
			hourCycles: []string{"h23", "h12"},
			firstDay:   time.Monday,
		},
		{
			name:       "invalid sd falls back to likely region",
			in:         "und-u-sd-1azzzz",
			hourCycles: []string{"h12", "h23"},
			firstDay:   time.Sunday,
		},
		{
			name:       "explicit unknown region does not use subdivision",
			in:         "en-ZZ-u-sd-usca",
			hourCycles: []string{"h23"},
			firstDay:   time.Monday,
		},
		{
			name:       "missing likely region uses world data",
			in:         "qaa",
			hourCycles: []string{"h23", "h12"},
			firstDay:   time.Monday,
		},
		{
			name:       "subdivision supplies a missing likely region",
			in:         "qaa-u-sd-usca",
			hourCycles: []string{"h12", "h23"},
			firstDay:   time.Sunday,
		},
		{
			name:       "weekday and region overrides take priority over world data",
			in:         "qaa-u-fw-fri-rg-uszzzz",
			hourCycles: []string{"h12", "h23"},
			firstDay:   time.Friday,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			loc := parseLocaleForTest(tc.in)
			if tc.calendars != nil {
				if got := loc.Calendars(); !slices.Equal(got, tc.calendars) {
					t.Fatalf("Calendars() = %#v, want %#v", got, tc.calendars)
				}
			}
			if tc.hourCycles != nil {
				if got := loc.HourCycles(); !slices.Equal(got, tc.hourCycles) {
					t.Fatalf("HourCycles() = %#v, want %#v", got, tc.hourCycles)
				}
			}
			if got := loc.WeekInfo().FirstDay; got != tc.firstDay {
				t.Fatalf("WeekInfo().FirstDay = %v, want %v", got, tc.firstDay)
			}
		})
	}
}

func TestLocaleInfoGetters(t *testing.T) {
	t.Parallel()

	loc := parseLocaleForTest("en-US")
	if got := loc.Calendars(); !slices.Equal(got, []string{"gregory"}) {
		t.Fatalf("Calendars() = %#v", got)
	}
	withCalendar, err := New("en-US", Options{Calendar: "buddhist"})
	if err != nil {
		t.Fatal(err)
	}
	if got := withCalendar.Calendars(); !slices.Equal(got, []string{"buddhist"}) {
		t.Fatalf("Calendars() with calendar = %#v", got)
	}
	for _, tag := range []string{"en-US", "und", "tlh", "de-DE"} {
		loc := parseLocaleForTest(tag)
		got := loc.Collations()
		if !slices.Equal(got, []string{"emoji", "eor"}) {
			t.Fatalf("Collations(%s) = %#v, want emoji/eor", tag, got)
		}
		got[0] = "changed"
		if !slices.Equal(loc.Collations(), []string{"emoji", "eor"}) {
			t.Fatal("collation result aliases shared state")
		}
	}
	withCollation, err := New("en-US", Options{Collation: "phonebk"})
	if err != nil {
		t.Fatal(err)
	}
	if got := withCollation.Collations(); !slices.Equal(got, []string{"phonebk"}) {
		t.Fatalf("Collations() with collation = %#v", got)
	}
	if got := loc.HourCycles(); !slices.Equal(got, []string{"h12", "h23"}) {
		t.Fatalf("HourCycles() = %#v", got)
	}
	withHourCycle, err := New("en-US", Options{HourCycle: "h23"})
	if err != nil {
		t.Fatal(err)
	}
	if got := withHourCycle.HourCycles(); !slices.Equal(got, []string{"h23"}) {
		t.Fatalf("HourCycles() with hourCycle = %#v", got)
	}
	withNumberingSystem, err := New("en-US", Options{NumberingSystem: "arab"})
	if err != nil {
		t.Fatal(err)
	}
	if got := withNumberingSystem.NumberingSystems(); !slices.Equal(got, []string{"arab"}) {
		t.Fatalf("NumberingSystems() = %#v", got)
	}
	if got := parseLocaleForTest("fr-FR").NumberingSystems(); !slices.Equal(got, []string{"latn"}) {
		t.Fatalf("NumberingSystems() fallback = %#v, want latn", got)
	}
	if got := parseLocaleForTest("und").NumberingSystems(); !slices.Equal(got, []string{"latn"}) {
		t.Fatalf("NumberingSystems(und) fallback = %#v, want latn", got)
	}
	if got := parseLocaleForTest("en-US").TimeZones(); !slices.Contains(got, "America/New_York") || !slices.Contains(got, "America/Los_Angeles") {
		t.Fatalf("TimeZones(en-US) = %#v, want canonical US zones", got)
	}
	testcontract.AssertStringSliceSortedUnique(t, "TimeZones(en-US)", parseLocaleForTest("en-US").TimeZones())
	if got := parseLocaleForTest("en-GB").TimeZones(); !slices.Equal(got, []string{"Europe/London"}) {
		t.Fatalf("TimeZones(en-GB) = %#v, want Europe/London", got)
	}
	if got := parseLocaleForTest("zh-CN").TimeZones(); !slices.Equal(got, []string{"Asia/Shanghai", "Asia/Urumqi"}) {
		t.Fatalf("TimeZones(zh-CN) = %#v, want CLDR China zones", got)
	}
	if got := parseLocaleForTest("en-IN").TimeZones(); !slices.Equal(got, []string{"Asia/Kolkata"}) {
		t.Fatalf("TimeZones(en-IN) = %#v, want IANA primary India zone", got)
	}
	if got := parseLocaleForTest("en-CA").TimeZones(); len(got) < 20 || !slices.Contains(got, "America/Toronto") || !slices.Contains(got, "America/Vancouver") {
		t.Fatalf("TimeZones(en-CA) = %#v, want full IANA Canadian projection", got)
	}
	if got := parseLocaleForTest("ar").TimeZones(); got != nil {
		t.Fatalf("TimeZones(ar) = %#v, want nil without region", got)
	}
	for _, tag := range []string{"en-ZZ", "en-Zzzz-ZZ", "en-XX"} {
		if got := parseLocaleForTest(tag).TimeZones(); got == nil || len(got) != 0 {
			t.Errorf("TimeZones(%s) = %#v, want a present empty list", tag, got)
		}
	}
}

func TestTextInfo(t *testing.T) {
	t.Parallel()

	for _, tag := range []string{"und-Sogd", "und-Phli", "und-Narb"} {
		assertTextDirection(t, tag, RTL)
	}
	assertTextDirection(t, "ar-SA", RTL)
	assertTextDirection(t, "und-Arab", RTL)
	assertTextDirection(t, "qaa-Arab", RTL)
	assertTextDirection(t, "qaa", "")
	assertTextDirection(t, "und-Armn-SU", LTR)
	assertTextDirection(t, "qaa-Armn-SU", LTR)
	assertTextDirection(t, "yi", RTL)
	assertTextDirection(t, "dv", RTL)
	assertTextDirection(t, "en-US", LTR)
}

func TestLocaleInfoPreservesIdentity(t *testing.T) {
	t.Parallel()

	suffix := "-t-en-u-nu-arab-x" + strings.Repeat("-abcdefgh", 1024)
	for _, tc := range []struct {
		tag, maxTag, minTag string
		direction           TextDirection
		firstDay            time.Weekday
	}{
		{"und-CN-guoyu", "zh-Hans-CN", "zh", LTR, time.Monday},
		{"ar-Zzzz", "ar-Arab-EG", "ar", "", time.Saturday},
		{"ar-ZZ", "ar-Arab-EG", "ar", RTL, time.Monday},
		{"ar-Zzzz-ZZ", "ar-Arab-EG", "ar", "", time.Monday},
		{"ar-fonipa", "ar-Arab-EG-fonipa", "ar-fonipa", RTL, time.Saturday},
	} {
		loc := MustParse(tc.tag + suffix)
		if got := loc.TextInfo().Direction; got != tc.direction {
			t.Errorf("%s direction = %q, want %q", tc.tag, got, tc.direction)
		}
		if got := loc.WeekInfo().FirstDay; got != tc.firstDay {
			t.Errorf("%s first day = %v, want %v", tc.tag, got, tc.firstDay)
		}
		if loc.String() != tc.tag+suffix || loc.Maximize().String() != tc.maxTag+suffix || loc.Minimize().String() != tc.minTag+suffix {
			t.Errorf("%s changed identity or lost its suffix after reading preferences", tc.tag)
		}
	}
}

func assertTextDirection(t *testing.T, tag string, want TextDirection) {
	t.Helper()
	got := parseLocaleForTest(tag).TextInfo().Direction
	if got != want {
		t.Errorf("%s direction = %q, want %q", tag, got, want)
	}
}

func TestTextInfoUnknownDirectionIsAbsent(t *testing.T) {
	t.Parallel()
	for _, tag := range []string{"und-Brai", "en-Zzzz", "ar-Zzzz-ZZ"} {
		t.Run(tag, func(t *testing.T) {
			t.Parallel()
			info := parseLocaleForTest(tag).TextInfo()
			if info.Direction != "" {
				t.Errorf("TextInfo(%s).Direction = %q, want empty", tag, info.Direction)
			}
			raw, err := json.Marshal(info)
			if err != nil {
				t.Fatal(err)
			}
			if got := string(raw); got != `{}` {
				t.Errorf("TextInfo(%s) JSON = %s, want {}", tag, got)
			}
		})
	}
}

func TestHourCycleLanguageRegionPreferences(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		tag  string
		want []string
	}{
		{"fr-CA", []string{"h23", "h12"}}, {"en-CA", []string{"h12", "h23"}},
		{"ku-SY", []string{"h23"}}, {"en-IL", []string{"h23", "h12"}},
		{"fr-CA-u-rg-uszzzz", []string{"h12", "h23"}},
		{"fr-CA-u-rg-zzzzzz", []string{"h23", "h12"}},
		{"fr-u-sd-caqc", []string{"h23", "h12"}},
		{"fr-US-u-sd-caqc", []string{"h12", "h23"}},
		{"fr-CA-u-hc-h11", []string{"h11"}},
		{"en-XX", []string{"h23"}},
	} {
		t.Run(tc.tag, func(t *testing.T) {
			t.Parallel()
			loc := parseLocaleForTest(tc.tag)
			got := loc.HourCycles()
			if !slices.Equal(got, tc.want) {
				t.Fatalf("HourCycles() = %v, want %v", got, tc.want)
			}
			got[0] = "modified"
			if !slices.Equal(loc.HourCycles(), tc.want) {
				t.Fatal("HourCycles exposed shared state")
			}
		})
	}
}

func TestSubdivisionRegionPreference(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		tag       string
		canonical string
		firstDay  time.Weekday
	}{
		{"en-u-sd-gb", "en-u-gb-sd", time.Sunday},
		{"en-u-sd-gba", "en-u-sd-gba", time.Monday},
		{"en-u-sd-gbabcd", "en-u-sd-gbabcd", time.Monday},
		{"en-u-sd-gbabcde", "en-u-sd-gbabcde", time.Sunday},
		{"en-u-sd-001", "en-u-sd-001", time.Sunday},
		{"en-u-sd-001a", "en-u-sd-001a", time.Monday},
		{"en-u-sd-001abcd", "en-u-sd-001abcd", time.Monday},
		{"en-u-sd-001abcde", "en-u-sd-001abcde", time.Sunday},
		{"en-US-u-sd-gba", "en-US-u-sd-gba", time.Sunday},
		{"en-US-u-rg-gba", "en-US-u-rg-gba", time.Monday},
		{"en-US-u-rg-gbabcde", "en-US-u-rg-gbabcde", time.Sunday},
		{"en-US-u-rg-zzzzzz", "en-US-u-rg-zzzzzz", time.Sunday},
	} {
		t.Run(tc.tag, func(t *testing.T) {
			t.Parallel()
			loc, err := Parse(tc.tag)
			if err != nil {
				t.Fatal(err)
			}
			if got := loc.WeekInfo().FirstDay; got != tc.firstDay {
				t.Errorf("firstDay = %s; want %s", got, tc.firstDay)
			}
			if got := loc.String(); got != tc.canonical {
				t.Errorf("String() = %q; want %q", got, tc.canonical)
			}
		})
	}
}

func TestGetNumberingSystemsLookup(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ tag, want string }{
		{"ar", "latn"},
		{"ar-EG", "arab"},
		{"ar-EG-x-private", "arab"},
		{"ar-EG-foobar", "arab"},
		{"ar-EG-t-en", "arab"},
		{"ar-EG-foobar-foobaz-t-en-u-ca-gregory-x-private", "arab"},
		{"bn-BD-x-private", "beng"},
		{"zz-ZZ-x-private", "latn"},
		{"ar-EG-u-nu-latn", "latn"},
		{"ar-EG-u-nu", ""},
		{"ar-EG-u-nu-foobar", "foobar"},
	} {
		t.Run(tc.tag, func(t *testing.T) {
			t.Parallel()
			loc, err := Parse(tc.tag)
			if err != nil {
				t.Fatal(err)
			}
			got := loc.NumberingSystems()
			if !slices.Equal(got, []string{tc.want}) {
				t.Fatalf("NumberingSystems() = %v, want [%q]", got, tc.want)
			}
			got[0] = "mutated"
			if got := loc.NumberingSystems(); !slices.Equal(got, []string{tc.want}) {
				t.Fatalf("NumberingSystems() after mutation = %v, want [%q]", got, tc.want)
			}
		})
	}
}

func TestWeekInfoJSONRoundTrip(t *testing.T) {
	t.Parallel()
	for _, tag := range []string{"en-US", "en-GB", "ar-EG", "fa-IR"} {
		want := MustParse(tag).WeekInfo()
		data, err := json.Marshal(want)
		if err != nil {
			t.Fatal(err)
		}
		var got WeekInfo
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if got.FirstDay != want.FirstDay || !slices.Equal(got.Weekend, want.Weekend) {
			t.Errorf("%s: %s decoded to %v, want %v", tag, data, got, want)
		}
	}
}

func TestWeekInfoJSONDecoderOptions(t *testing.T) {
	t.Parallel()

	var row struct {
		Week WeekInfo `json:"week"`
	}
	row.Week.FirstDay = time.Friday
	extra := []byte(`{"week":{"firstDay":7,"weekend":[],"extra":1}}`)
	err := json.Unmarshal(extra, &row, json.RejectUnknownMembers(true))
	if !errors.Is(err, json.ErrUnknownName) || row.Week.FirstDay != time.Friday {
		t.Errorf("strict decode = %v, %v", row, err)
	}
	if err := json.Unmarshal(extra, &row); err != nil || row.Week.FirstDay != time.Sunday || row.Week.Weekend == nil {
		t.Errorf("default decode = %v, %v", row, err)
	}
	err = json.Unmarshal([]byte(`{"week":{"FirstDay":1,"Weekend":[6,7]}}`), &row, json.MatchCaseInsensitiveNames(true))
	if err != nil || row.Week.FirstDay != time.Monday || !slices.Equal(row.Week.Weekend, []time.Weekday{time.Saturday, time.Sunday}) {
		t.Errorf("case-insensitive decode = %v, %v", row, err)
	}
	err = json.Unmarshal([]byte(`{"week":{"firstDay":1,"weekend":[6,"7"]}}`), &row)
	if e, ok := errors.AsType[*json.SemanticError](err); !ok || e.JSONPointer != "/week/weekend/1" || !errors.Is(err, intl.ErrInvalidValue) {
		t.Errorf("weekend element error = %v", err)
	}
}

func TestWeekInfoJSONMarshalWeekdays(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		week         WeekInfo
		want, quoted string
	}{
		{WeekInfo{}, `{"firstDay":7,"weekend":[]}`, `{"firstDay":"7","weekend":[]}`},
		{
			WeekInfo{FirstDay: time.Saturday, Weekend: []time.Weekday{time.Saturday, time.Sunday}},
			`{"firstDay":6,"weekend":[6,7]}`, `{"firstDay":"6","weekend":["6","7"]}`,
		},
	} {
		before := slices.Clone(tc.week.Weekend)
		if got, err := tc.week.MarshalJSON(); err != nil || string(got) != tc.want {
			t.Errorf("MarshalJSON(%v) = %s, %v, want %s", tc.week, got, err, tc.want)
		}
		for i, want := range []string{tc.want, tc.quoted} {
			opt := json.StringifyNumbers(i == 1)
			data, err := json.Marshal(tc.week, opt)
			if err != nil || string(data) != want {
				t.Errorf("Marshal(%v) = %s, %v, want %s", tc.week, data, err, want)
			}
			var got WeekInfo
			err = json.Unmarshal(data, &got, opt)
			if err != nil || got.FirstDay != tc.week.FirstDay || got.Weekend == nil || !slices.Equal(got.Weekend, before) {
				t.Errorf("Unmarshal(%s) = %v, %v, want %v", data, got, err, tc.week)
			}
		}
		if !slices.Equal(tc.week.Weekend, before) {
			t.Errorf("Marshal changed weekend from %v to %v", before, tc.week.Weekend)
		}
	}

	for _, tc := range []struct {
		first, last  time.Weekday
		field, value string
	}{
		{-1, time.Sunday, "firstDay", "-1"},
		{7, 8, "firstDay", "7"},
		{8, time.Sunday, "firstDay", "8"},
		{time.Sunday, -1, "weekend", "-1"},
		{time.Sunday, 7, "weekend", "7"},
		{time.Sunday, 8, "weekend", "8"},
	} {
		week := WeekInfo{FirstDay: tc.first, Weekend: []time.Weekday{time.Saturday, tc.last}}
		data, err := json.Marshal(week)
		if !errors.Is(err, intl.ErrInvalidValue) {
			t.Errorf("Marshal(%#v) = %s, %v, want invalid %s", week, data, err, tc.field)
			continue
		}
		testcontract.AssertIntlError(t, err, intl.InvalidValue, "locale", tc.field, tc.value, "")
		type row struct{ Week WeekInfo }
		wantPath := "/1/Week/firstDay"
		if tc.field == "weekend" {
			wantPath = "/1/Week/weekend/1"
		}
		_, nestedErr := json.Marshal([]row{{}, {Week: week}}, json.StringifyNumbers(true))
		if e, ok := errors.AsType[*json.SemanticError](nestedErr); !ok || string(e.JSONPointer) != wantPath {
			t.Errorf("nested Marshal(%v) = %v, want %s", week, nestedErr, wantPath)
		}
		testcontract.AssertErrorExpected(t, err, "a time.Weekday from 0 through 6")
	}
}

func TestWeekInfoJSONRejectsInvalidDay(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		data, path, field, value string
	}{
		{`{"weekend":[]}`, "/week", "firstDay", ""},
		{`{"firstDay":null,"weekend":[]}`, "/week/firstDay", "firstDay", "null"},
		{`{"firstDay":0,"weekend":[6,7]}`, "/week/firstDay", "firstDay", "0"},
		{`{"firstDay":8,"weekend":[6,7]}`, "/week/firstDay", "firstDay", "8"},
		{`{"firstDay":1,"weekend":[6,null]}`, "/week/weekend/1", "weekend", "null"},
		{`{"firstDay":1,"weekend":[2,0]}`, "/week/weekend/1", "weekend", "0"},
		{`{"firstDay":1,"weekend":[7,8]}`, "/week/weekend/1", "weekend", "8"},
		{`{"firstDay":1,"weekend":null}`, "/week", "weekend", ""},
	} {
		t.Run(tc.data, func(t *testing.T) {
			var row struct {
				Week WeekInfo `json:"week"`
			}
			row.Week = WeekInfo{FirstDay: time.Friday, Weekend: []time.Weekday{time.Saturday}}
			err := row.Week.UnmarshalJSON([]byte(tc.data))
			testcontract.AssertIntlError(t, err, intl.InvalidValue, "locale", tc.field, tc.value, "")
			err = json.Unmarshal([]byte(`{"week":`+tc.data+`}`), &row)
			if e, ok := errors.AsType[*json.SemanticError](err); !ok || string(e.JSONPointer) != tc.path || !errors.Is(err, intl.ErrInvalidValue) {
				t.Errorf("%s error = %v, want invalid value at %s", tc.data, err, tc.path)
			}
			testcontract.AssertIntlError(t, err, intl.InvalidValue, "locale", tc.field, tc.value, "")
			got := row.Week
			if got.FirstDay != time.Friday || !slices.Equal(got.Weekend, []time.Weekday{time.Saturday}) {
				t.Errorf("%s changed receiver to %v", tc.data, got)
			}
		})
	}
}
