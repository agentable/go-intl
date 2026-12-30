package datetimeformat

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/testcontract"
)

func TestStyleHourCycles(t *testing.T) {
	t.Parallel()
	for _, loc := range []string{"en-US", "en-GB", "ja-JP", "fr-CA"} {
		for _, cycle := range []HourCycle{H11HourCycle, H12HourCycle, H23HourCycle, H24HourCycle} {
			for _, style := range []Style{ShortStyle, MediumStyle} {
				for _, dateStyle := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/%s/%s/%t", loc, cycle, style, dateStyle), func(t *testing.T) {
						t.Parallel()
						opts := Options{TimeZone: "UTC", TimeStyle: style, HourCycle: cycle}
						if dateStyle {
							opts.DateStyle = ShortStyle
						}
						f, err := New(loc, opts)
						if err != nil {
							t.Fatal(err)
						}
						record, err := json.Marshal(f.ResolvedOptions())
						if err != nil {
							t.Fatal(err)
						}
						var values map[string]any
						if err := json.Unmarshal(record, &values); err != nil {
							t.Fatal(err)
						}
						for _, key := range []string{"hour", "minute", "second", "dayPeriod"} {
							if _, ok := values[key]; ok {
								t.Errorf("style reports component %s", key)
							}
						}
						if values["hourCycle"] != string(cycle) {
							t.Errorf("record = %s", record)
						}
						midnight := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
						assertHourCycle(t, f, string(cycle), midnight)
						assertHourCycle(t, f, string(cycle), midnight.Add(15*time.Hour))
						assertCycleRange(t, f, string(cycle), midnight, midnight.Add(3*time.Hour))
						assertCycleRange(t, f, string(cycle), midnight, midnight.Add(27*time.Hour))
					})
				}
			}
		}
	}
}

func TestHourCycleForSelectedPattern(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		tag    string
		opts   Options
		cycle  HourCycle
		noHour bool
	}{
		{"minute h11", "en", Options{Minute: NumericFieldStyle, HourCycle: H11HourCycle}, H11HourCycle, true},
		{"minute h12", "en", Options{Minute: NumericFieldStyle, HourCycle: H12HourCycle}, H12HourCycle, true},
		{"minute h23", "en", Options{Minute: NumericFieldStyle, HourCycle: H23HourCycle}, H23HourCycle, true},
		{"minute h24", "en", Options{Minute: NumericFieldStyle, HourCycle: H24HourCycle}, H24HourCycle, true},
		{"hour12 overrides hc", "en-u-hc-h24", Options{Minute: NumericFieldStyle, Hour12: new(true)}, H12HourCycle, true},
		{"date components", "en", Options{Year: NumericFieldStyle, HourCycle: H24HourCycle}, "", true},
		{"date style", "en", Options{DateStyle: LongStyle, HourCycle: H24HourCycle}, "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			opts := tc.opts
			opts.TimeZone = "UTC"
			f, err := New(tc.tag, opts)
			if err != nil {
				t.Fatal(err)
			}
			r := f.ResolvedOptions()
			midnight := time.Date(2026, 5, 8, 0, 7, 0, 0, time.UTC)
			parts := f.FormatToParts(midnight)
			hasHour := false
			for _, p := range parts {
				hasHour = hasHour || p.Type == PartHour
			}
			if hasHour != (r.Hour != "") || (tc.noHour && hasHour) {
				t.Fatalf("hour presence disagrees: resolved=%#v parts=%v", r, parts)
			}
			if tc.opts.Hour12 != nil && strings.Contains(r.Locale.String(), "hc-") {
				t.Errorf("hour12 retained overridden hc: %s", r.Locale)
			}
			if !hasHour {
				if r.HourCycle != "" || r.Hour12 != nil {
					t.Errorf("hourCycle/hour12 present without hour: %#v", r)
				}
				return
			}
			want12 := tc.cycle == H11HourCycle || tc.cycle == H12HourCycle
			if r.HourCycle != tc.cycle || r.Hour12 == nil || *r.Hour12 != want12 {
				t.Errorf("resolved = %#v, want %s/%t", r, tc.cycle, want12)
			}
			assertHourCycle(t, f, string(tc.cycle), midnight)
			assertHourCycle(t, f, string(tc.cycle), midnight.Add(21*time.Hour))
			assertCycleRange(t, f, string(tc.cycle), midnight, midnight.Add(3*time.Hour))
			assertCycleRange(t, f, string(tc.cycle), midnight, midnight.Add(27*time.Hour))
		})
	}
}

func assertCycleRange(t *testing.T, f *DateTimeFormat, cycle string, start, end time.Time) {
	t.Helper()
	parts := f.FormatRangeToParts(start, end)
	joined := ""
	var hours, periods int
	for _, p := range parts {
		joined += p.Value
		if p.Source != intl.StartRange && p.Source != intl.EndRange && p.Source != intl.Shared {
			t.Errorf("invalid source %q", p.Source)
		}
		if p.Type == PartDayPeriod {
			periods++
		}
		if p.Type != PartHour {
			continue
		}
		hours++
		instant := start
		if p.Source == intl.EndRange {
			instant = end
		}
		want := instant.Hour()
		if cycle == "h11" || cycle == "h12" {
			want %= 12
		}
		if cycle == "h12" && want == 0 {
			want = 12
		}
		if cycle == "h24" && want == 0 {
			want = 24
		}
		if got, err := strconv.Atoi(p.Value); err != nil || got != want {
			t.Errorf("range hour = %q (%s), want %d: %v", p.Value, p.Source, want, parts)
		}
		if p.Source == intl.Shared {
			t.Errorf("different hours marked shared: %v", parts)
		}
	}
	if hours != 2 {
		t.Errorf("range hour count %d: %v", hours, parts)
	}
	if want12 := cycle == "h11" || cycle == "h12"; (periods > 0) != want12 {
		t.Errorf("range day periods = %d for %s: %v", periods, cycle, parts)
	}
	if text := f.FormatRange(start, end); text != joined {
		t.Errorf("range %q differs from parts %q", text, joined)
	}
}

func TestExplicitHourCycles(t *testing.T) {
	t.Parallel()
	for _, loc := range []string{"en-US", "en-GB", "fr-CA"} {
		for _, cycle := range []HourCycle{H11HourCycle, H12HourCycle, H23HourCycle, H24HourCycle} {
			for _, matcher := range []FormatMatcher{BasicFormatMatcher, BestFitFormatMatcher} {
				for _, extension := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/%s/%s/%t", loc, cycle, matcher, extension), func(t *testing.T) {
						t.Parallel()
						opts := Options{TimeZone: "UTC", Hour: NumericFieldStyle, FormatMatcher: matcher}
						tag := loc
						if extension {
							tag += "-u-hc-" + string(cycle)
						} else {
							opts.HourCycle = cycle
						}
						f, err := New(tag, opts)
						if err != nil {
							t.Fatal(err)
						}
						resolved := f.ResolvedOptions()
						if resolved.HourCycle != cycle {
							t.Errorf("hourCycle = %q, want %s", resolved.HourCycle, cycle)
						}
						if extension && !strings.Contains(resolved.Locale.String(), "hc-"+string(cycle)) {
							t.Errorf("locale = %s, want hc retained", resolved.Locale)
						}
						assertHourCycle(t, f, string(cycle), time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
					})
				}
			}
		}
	}
	for _, optionCycle := range []HourCycle{H11HourCycle, H24HourCycle} {
		f, err := New("en-US-u-hc-h23", Options{TimeZone: "UTC", Hour: NumericFieldStyle, HourCycle: optionCycle})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(f.ResolvedOptions().Locale.String(), "hc-") {
			t.Errorf("overridden hc retained: %s", f.ResolvedOptions().Locale)
		}
		assertHourCycle(t, f, string(optionCycle), time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
	}
}

func TestBasicHourCyclePatterns(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		locale string
		cycle  HourCycle
		hour   string
		minute string
	}{
		{"en-US", H11HourCycle, "0 AM", "0:07 AM"},
		{"en-GB", H12HourCycle, "12 am", "12:07 am"},
		{"fr-CA", H12HourCycle, "12 h a.m.", "12 h 07 a.m."},
		{"ja-JP", H12HourCycle, "午前12時", "午前12:07"},
		{"en-US", H23HourCycle, "00", "00:07"},
	} {
		t.Run(tc.locale+"/"+string(tc.cycle), func(t *testing.T) {
			t.Parallel()
			for _, withMinute := range []bool{false, true} {
				opts := Options{Hour: NumericFieldStyle, HourCycle: tc.cycle, FormatMatcher: BasicFormatMatcher, TimeZone: "UTC"}
				want := tc.hour
				if withMinute {
					opts.Minute = NumericFieldStyle
					want = tc.minute
				}
				f, err := New(tc.locale, opts)
				if err != nil {
					t.Fatal(err)
				}
				start := time.Date(2026, 1, 1, 0, 7, 0, 0, time.UTC)
				if got := f.Format(start); got != want {
					t.Errorf("minute=%t: Format = %q, want %q", withMinute, got, want)
				}
				if got := joinPartValues(f.FormatToParts(start)); got != want {
					t.Errorf("minute=%t: parts = %q, want %q", withMinute, got, want)
				}
				assertCycleRange(t, f, string(tc.cycle), start, start.Add(3*time.Hour))
				assertCycleRange(t, f, string(tc.cycle), start, start.Add(27*time.Hour))
			}
		})
	}
}

func TestBasicHourCyclePreservesFlexibleDayPeriod(t *testing.T) {
	t.Parallel()
	for _, cycle := range []HourCycle{H23HourCycle, H24HourCycle} {
		t.Run(string(cycle), func(t *testing.T) {
			f, err := New("en-US", Options{
				FormatMatcher: BasicFormatMatcher, TimeZone: "UTC",
				HourCycle: cycle, Hour: NumericFieldStyle,
				Minute: TwoDigitFieldStyle, Second: TwoDigitFieldStyle, DayPeriod: ShortFieldStyle,
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := f.ResolvedOptions().DayPeriod; got != ShortFieldStyle {
				t.Errorf("resolved dayPeriod = %q, want short", got)
			}
			start := time.Date(2026, 1, 1, 13, 7, 8, 0, time.UTC)
			want := "13:07:08 in the afternoon"
			if got := f.Format(start); got != want {
				t.Errorf("Format = %q, want %q", got, want)
			}
			if got := joinPartValues(f.FormatToParts(start)); got != want {
				t.Errorf("parts = %q, want %q", got, want)
			}
			for _, delta := range []time.Duration{time.Hour, 25 * time.Hour} {
				end := start.Add(delta)
				parts := f.FormatRangeToParts(start, end)
				var joined strings.Builder
				periods := 0
				for _, part := range parts {
					joined.WriteString(part.Value)
					if part.Type == PartDayPeriod {
						periods++
						if part.Value != "in the afternoon" {
							t.Errorf("range dayPeriod = %q", part.Value)
						}
					}
				}
				if periods == 0 {
					t.Errorf("range %v omitted flexible dayPeriod: %v", delta, parts)
				}
				if got := f.FormatRange(start, end); got != joined.String() {
					t.Errorf("range text = %q, parts = %q", got, joined.String())
				}
			}
		})
	}
}

func TestLocaleHour12Preference(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		locale string
		hour12 bool
		cycle  HourCycle
	}{
		{"fr-CA", true, H12HourCycle}, {"fr-CA", false, H23HourCycle}, {"ja", true, H11HourCycle}, {"ja-JP", true, H11HourCycle}, {"en-US", true, H12HourCycle},
		{"ja", false, H23HourCycle}, {"en-US", false, H23HourCycle}, {"fr-FR", false, H23HourCycle},
	} {
		for _, style := range []bool{false, true} {
			for _, extension := range []string{"", "-u-hc-h11", "-u-hc-h12", "-u-hc-h23", "-u-hc-h24"} {
				t.Run(fmt.Sprintf("%s/%t/%t/%s", tc.locale, tc.hour12, style, extension), func(t *testing.T) {
					t.Parallel()
					opts := Options{TimeZone: "UTC", Hour12: new(tc.hour12), HourCycle: H24HourCycle}
					if style {
						opts.TimeStyle = ShortStyle
					} else {
						opts.Hour = NumericFieldStyle
						opts.Minute = TwoDigitFieldStyle
					}
					f, err := New(tc.locale+extension, opts)
					if err != nil {
						t.Fatal(err)
					}
					r := f.ResolvedOptions()
					if r.HourCycle != tc.cycle || r.Hour12 == nil || *r.Hour12 != tc.hour12 {
						t.Errorf("resolved = %#v, want %s/%t", r, tc.cycle, tc.hour12)
					}
					if strings.Contains(r.Locale.String(), "hc-") {
						t.Errorf("hour12 retained overridden hc: %s", r.Locale)
					}
					if tc.locale == "ja" && r.Locale.String() != "ja" {
						t.Errorf("maximization leaked into locale: %s", r.Locale)
					}
					midnight := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
					assertHourCycle(t, f, string(tc.cycle), midnight)
					assertCycleRange(t, f, string(tc.cycle), midnight, midnight.Add(3*time.Hour))
				})
			}
		}
	}
}

func assertHourCycle(t *testing.T, f *DateTimeFormat, cycle string, instant time.Time) {
	t.Helper()
	want := instant.Hour()
	if cycle == "h11" || cycle == "h12" {
		want %= 12
	}
	if cycle == "h12" && want == 0 {
		want = 12
	}
	if cycle == "h24" && want == 0 {
		want = 24
	}
	resolved := f.ResolvedOptions()
	parts := f.FormatToParts(instant)
	var joined string
	var hours, periods int
	for _, p := range parts {
		joined += p.Value
		if p.Type == PartDayPeriod && p.Value != "" {
			periods++
		}
		if p.Type == PartHour {
			hours++
			if got, err := strconv.Atoi(p.Value); err != nil || got != want {
				t.Errorf("hour = %q, want %d (%s)", p.Value, want, cycle)
			}
			if width := resolved.Hour; width != "" && ((width == TwoDigitFieldStyle) != (len(p.Value) == 2)) && want < 10 {
				t.Errorf("hour width %q disagrees with %s", p.Value, width)
			}
		}
	}
	if hours != 1 {
		t.Errorf("hours = %d, parts %v", hours, parts)
	}
	wantPeriod := cycle == "h11" || cycle == "h12" || resolved.DayPeriod != ""
	if (periods > 0) != wantPeriod {
		t.Errorf("day periods = %d for %s: %v", periods, cycle, parts)
	}
	if text := f.Format(instant); text != joined || string(f.AppendFormat([]byte("at "), instant)) != "at "+joined {
		t.Errorf("format methods disagree for %q, parts %v", text, parts)
	}
}

func TestLanguageRegionDefaultHourCycle(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, tag, cycle, resolved string
		options                    Options
	}{
		{"French components", "fr-CA", "h23", `{"locale":"fr-CA","calendar":"gregory","numberingSystem":"latn","timeZone":"UTC","hourCycle":"h23","hour12":false,"hour":"2-digit"}`, Options{Hour: NumericFieldStyle}},
		{"English components", "en-CA", "h12", `{"locale":"en-CA","calendar":"gregory","numberingSystem":"latn","timeZone":"UTC","hourCycle":"h12","hour12":true,"hour":"numeric"}`, Options{Hour: NumericFieldStyle}},
		{"French style", "fr-CA", "h23", `{"locale":"fr-CA","calendar":"gregory","numberingSystem":"latn","timeZone":"UTC","hourCycle":"h23","hour12":false,"timeStyle":"short"}`, Options{TimeStyle: ShortStyle}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			opts := tc.options
			opts.TimeZone = "UTC"
			f, err := New(tc.tag, opts)
			if err != nil {
				t.Fatal(err)
			}
			testcontract.AssertResolvedOptionsJSON(t, f.ResolvedOptions(), jsontext.Value(tc.resolved))
			midnight := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
			assertHourCycle(t, f, tc.cycle, midnight)
			assertCycleRange(t, f, tc.cycle, midnight, midnight.Add(3*time.Hour))
			assertCycleRange(t, f, tc.cycle, midnight, midnight.Add(27*time.Hour))
		})
	}
}

func TestWeekdayHourWidth(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 5, 8, 3, 7, 0, 0, time.UTC)
	for _, tc := range []struct {
		tag        string
		width      NumericStyle
		text, hour string
	}{
		{"en-US", TwoDigitFieldStyle, "Fri 03:07", "03"},
		{"ja", NumericFieldStyle, "3:07 (金)", "3"},
	} {
		for _, matcher := range []FormatMatcher{BasicFormatMatcher, BestFitFormatMatcher} {
			f, err := New(tc.tag, Options{TimeZone: "UTC", HourCycle: H23HourCycle, Weekday: ShortFieldStyle, Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, FormatMatcher: matcher})
			if err != nil {
				t.Fatal(err)
			}
			if got := f.Format(start); got != tc.text || f.ResolvedOptions().Hour != tc.width {
				t.Errorf("%s %s: %q (%s), want %q (%s)", tc.tag, matcher, got, f.ResolvedOptions().Hour, tc.text, tc.width)
			}
			var hours []string
			for _, part := range f.FormatRangeToParts(start, start.Add(time.Minute)) {
				if part.Type == PartHour {
					hours = append(hours, part.Value)
				}
			}
			if len(hours) != 2 || hours[0] != tc.hour || hours[1] != tc.hour {
				t.Errorf("%s %s: hours = %v", tc.tag, matcher, hours)
			}
		}
	}
}

func TestClockPatternDayPeriods(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 5, 8, 0, 7, 0, 0, time.UTC)
	weekday := Options{Weekday: ShortFieldStyle, Hour: NumericFieldStyle, Minute: NumericFieldStyle}
	zone := Options{Hour: TwoDigitFieldStyle, Minute: TwoDigitFieldStyle, TimeZoneName: ShortTimeZoneName}
	for _, tc := range []struct {
		tag  string
		opts Options
	}{
		{"en-US", weekday}, {"ja-JP", weekday}, {"fa", zone},
	} {
		for _, matcher := range []FormatMatcher{BasicFormatMatcher, BestFitFormatMatcher} {
			for _, cycle := range []HourCycle{H11HourCycle, H12HourCycle, H23HourCycle, H24HourCycle} {
				t.Run(fmt.Sprintf("%s/%s/%s", tc.tag, matcher, cycle), func(t *testing.T) {
					t.Parallel()
					opts := tc.opts
					opts.TimeZone, opts.NumberingSystem = "UTC", "latn"
					opts.FormatMatcher, opts.HourCycle = matcher, cycle
					f, err := New(tc.tag, opts)
					if err != nil {
						t.Fatal(err)
					}
					r := f.ResolvedOptions()
					if r.DayPeriod != "" || r.HourCycle != cycle || r.Minute == "" || r.Weekday != opts.Weekday || (opts.TimeZoneName != "" && r.TimeZoneName == "") {
						t.Errorf("resolved options = %+v", r)
					}
					for _, morning := range []time.Time{start, start.Add(time.Hour)} {
						afternoon := morning.Add(12 * time.Hour)
						assertHourCycle(t, f, string(cycle), morning)
						assertHourCycle(t, f, string(cycle), afternoon)
						am, pm := f.Format(morning), f.Format(afternoon)
						if am == pm {
							t.Errorf("same time %q for morning and afternoon", am)
						}
						if tc.tag == "ja-JP" && (cycle == H11HourCycle || cycle == H12HourCycle) &&
							(!strings.HasPrefix(am, "午前") || !strings.HasPrefix(pm, "午後")) {
							t.Errorf("missing Japanese day period prefixes in %q, %q", am, pm)
						}
					}
				})
			}
		}
	}
}

func TestHourWithFlexibleDayPeriod(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		tag   string
		opts  Options
		cycle HourCycle
	}{
		{"en-US", Options{HourCycle: H23HourCycle, Hour: TwoDigitFieldStyle}, H23HourCycle},
		{"en-US", Options{HourCycle: H24HourCycle, Hour: TwoDigitFieldStyle}, H24HourCycle},
		{"en-US", Options{Hour12: new(false), Hour: TwoDigitFieldStyle}, H23HourCycle},
		// The Lao weekday skeleton specifies B but its pattern uses a.
		{"lo", Options{HourCycle: H23HourCycle, Hour: NumericFieldStyle, Weekday: ShortFieldStyle, FormatMatcher: BasicFormatMatcher}, H23HourCycle},
	} {
		t.Run(fmt.Sprintf("%s/%s", tc.tag, tc.opts.HourCycle), func(t *testing.T) {
			t.Parallel()
			opts := tc.opts
			opts.TimeZone, opts.NumberingSystem, opts.DayPeriod = "UTC", "latn", ShortFieldStyle
			f, err := New(tc.tag, opts)
			if err != nil {
				t.Fatal(err)
			}
			r := f.ResolvedOptions()
			if r.HourCycle != tc.cycle || r.Hour12 == nil || *r.Hour12 || r.Hour != opts.Hour || r.DayPeriod != opts.DayPeriod || r.Weekday != opts.Weekday {
				t.Errorf("resolved options = %+v", r)
			}
			for _, h := range []int{0, 1, 2, 13} {
				assertHourCycle(t, f, string(tc.cycle), time.Date(2026, 5, 8, h, 7, 0, 0, time.UTC))
			}
		})
	}
}
