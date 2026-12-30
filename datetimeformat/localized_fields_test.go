package datetimeformat

import (
	"reflect"
	"slices"
	"testing"
	"time"

	intl "github.com/agentable/go-intl"
)

func TestDateTimeFormatLocalizedFieldWidths(t *testing.T) {
	t.Parallel()
	friday := time.Date(2026, time.May, 8, 9, 7, 0, 0, time.UTC)

	tests := []struct {
		name    string
		locale  string
		options Options
		date    time.Time
		want    string
	}{
		{"standalone Roman month", "mn", Options{Month: TwoDigitMonthStyle, TimeZone: "UTC"}, friday, "V"},
		{"Roman month with day", "mn", Options{Month: TwoDigitMonthStyle, Day: NumericFieldStyle, TimeZone: "UTC"}, friday, "V/08"},
		{"numeric date", "mn", Options{Year: NumericFieldStyle, Month: TwoDigitMonthStyle, Day: NumericFieldStyle, TimeZone: "UTC"}, friday, "2026.05.08"},
		{"standalone weekday", "fi", Options{Weekday: LongFieldStyle, TimeZone: "UTC"}, friday, "perjantai"},
		{"full date", "fi", Options{DateStyle: FullStyle, TimeZone: "UTC"}, friday, "perjantai 8. toukokuuta 2026"},
		{"weekday with hour", "fi", Options{Weekday: LongFieldStyle, Hour: NumericFieldStyle, TimeZone: "UTC"}, friday, "perjantai klo 9"},
		{"weekday with time", "fi", Options{Weekday: LongFieldStyle, Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle, TimeZone: "UTC"}, friday, "perjantaina 9.07"},
		{"abbreviated standalone weekday", "de", Options{Weekday: ShortFieldStyle, TimeZone: "UTC"}, friday, "Fr"},
		{
			name:   "abbreviated weekday and numeric month",
			locale: "en-US-u-nu-arab",
			options: Options{
				Weekday:  ShortFieldStyle,
				Month:    TwoDigitMonthStyle,
				Day:      TwoDigitFieldStyle,
				TimeZone: "UTC",
			},
			date: time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC),
			want: "Fri, ٠٥/٠٨",
		},
		{
			name:   "narrow standard period",
			locale: "en-US",
			options: Options{
				Hour:      NumericFieldStyle,
				DayPeriod: NarrowFieldStyle,
				Hour12:    new(true),
				TimeZone:  "UTC",
			},
			date: time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC),
			want: "12 mi",
		},
		{
			name:   "short fixed-offset name falls back to GMT",
			locale: "fr-FR",
			options: Options{
				Hour:         NumericFieldStyle,
				TimeZone:     "+05:30",
				TimeZoneName: ShortTimeZoneName,
			},
			date: time.Date(2026, time.January, 8, 12, 0, 0, 0, time.UTC),
			want: "17 h UTC+5:30",
		},
		{
			name:   "long generic standard name",
			locale: "fr-FR",
			options: Options{
				Hour:         NumericFieldStyle,
				TimeZone:     "Antarctica/DumontDUrville",
				TimeZoneName: LongGenericTimeZoneName,
			},
			date: time.Date(2026, time.January, 8, 12, 0, 0, 0, time.UTC),
			want: "22 h heure de Dumont-d’Urville",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := New(tc.locale, tc.options)
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}
			if got := format.Format(tc.date); got != tc.want {
				t.Fatalf("Format() = %q, want %q", got, tc.want)
			}
			if got := string(format.AppendFormat(nil, tc.date)); got != tc.want {
				t.Fatalf("AppendFormat() = %q, want %q", got, tc.want)
			}
			parts := format.FormatToParts(tc.date)
			joined := joinPartValues(parts)
			if joined != tc.want {
				t.Fatalf("joined FormatToParts() = %q, want %q; parts=%#v", joined, tc.want, parts)
			}
		})
	}
}

func TestDateWithZonePreservesPrecision(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, time.January, 8, 11, 3, 0, 0, time.UTC)
	for _, matcher := range []FormatMatcher{BasicFormatMatcher, BestFitFormatMatcher} {
		for _, tc := range []struct {
			tag, zone string
			name      TimeZoneName
			winter    string
			summer    string
		}{
			{"fa", "UTC", ShortTimeZoneName, "2026, UTC", "2026, UTC"},
			{"en", "America/New_York", LongOffsetTimeZoneName, "2026, GMT-05:00", "2026, GMT-04:00"},
		} {
			t.Run(tc.tag+"/"+string(matcher), func(t *testing.T) {
				f, err := New(tc.tag, Options{
					Year: NumericFieldStyle, NumberingSystem: "latn", TimeZone: tc.zone,
					TimeZoneName: tc.name, FormatMatcher: matcher,
				})
				if err != nil {
					t.Fatal(err)
				}
				r := f.ResolvedOptions()
				if r.TimeZoneName != tc.name || r.Hour != "" || r.Minute != "" || r.HourCycle != "" || r.Hour12 != nil {
					t.Errorf("unexpected fields in %+v", r)
				}
				if got := f.Format(start); got != tc.winter || joinPartValues(f.FormatToParts(start)) != tc.winter {
					t.Errorf("winter = %q, want %q", got, tc.winter)
				}
				if got := f.Format(start.AddDate(0, 6, 0)); got != tc.summer {
					t.Errorf("summer = %q, want %q", got, tc.summer)
				}
				end := start.Add(time.Hour)
				if got := f.FormatRange(start, end); got != tc.winter {
					t.Errorf("same year = %q, want %q", got, tc.winter)
				}
				assertRangePartsShared(t, f.FormatRangeToParts(start, end))
			})
		}
	}
}

func TestLongMonthFromFullDatePattern(t *testing.T) {
	t.Parallel()
	f, err := New("sk", Options{Weekday: "long", Year: "numeric", Month: "long", Day: "numeric", TimeZone: "UTC"})
	if err != nil {
		t.Fatal(err)
	}
	date := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	const want = "piatok 8. mája 2026"
	if got := f.Format(date); got != want || f.ResolvedOptions().Month != LongMonthStyle || string(f.AppendFormat(nil, date)) != want || f.FormatRange(date, date) != want {
		t.Fatalf("long month: got %q, %v, want %q", got, f.ResolvedOptions(), want)
	}
	for _, part := range f.FormatToParts(date) {
		if part.Type == "month" && part.Value == "mája" {
			return
		}
	}
	t.Errorf("missing month: %v", f.FormatToParts(date))
}

func TestDateWithFractionalClockAndZone(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 5, 8, 3, 7, 9, 103_000_000, time.UTC)
	for _, tc := range []struct {
		opts       Options
		width      NumericStyle
		hour, want string
	}{
		{Options{Year: NumericFieldStyle, Month: NumericMonthStyle, Day: NumericFieldStyle, HourCycle: H23HourCycle},
			TwoDigitFieldStyle, "03", "5/8/2026, 03:07:09.103 UTC"},
		{Options{Weekday: LongFieldStyle, HourCycle: H12HourCycle},
			NumericFieldStyle, "3", "Friday, 3:07:09.103 AM UTC"},
	} {
		f, err := New("en-US", withFractionalClockAndZone(tc.opts))
		if err != nil {
			t.Fatal(err)
		}
		if r := f.ResolvedOptions(); r.Hour != tc.width || r.HourCycle != tc.opts.HourCycle || r.DayPeriod != "" {
			t.Errorf("unexpected clock options for %s: %+v", tc.opts.HourCycle, r)
		}
		if got := f.Format(start); got != tc.want || string(f.AppendFormat([]byte(">"), start)) != ">"+tc.want {
			t.Errorf("formatted date = %q, want %q", got, tc.want)
		}
		parts := f.FormatToParts(start)
		for _, want := range []Part{{PartHour, tc.hour}, {PartFractionalSecond, "103"}, {PartTimeZoneName, "UTC"}} {
			if !slices.Contains(parts, want) {
				t.Errorf("missing %+v in %v", want, parts)
			}
		}
		interval := f.FormatRangeToParts(start, start.Add(time.Millisecond))
		if !slices.Contains(interval, RangePart{Type: PartFractionalSecond, Value: "103", Source: intl.StartRange}) ||
			!slices.Contains(interval, RangePart{Type: PartFractionalSecond, Value: "104", Source: intl.EndRange}) {
			t.Errorf("fractional second sources for %s: %v", tc.opts.HourCycle, interval)
		}
	}
}

func withFractionalClockAndZone(opts Options) Options {
	opts.Hour, opts.Minute, opts.Second = NumericFieldStyle, TwoDigitFieldStyle, TwoDigitFieldStyle
	opts.FractionalSecondDigits = 3
	opts.TimeZone, opts.TimeZoneName = "UTC", ShortTimeZoneName
	return opts
}

func TestClockWithZonePreservesFractions(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 5, 8, 1, 3, 4, 0, time.UTC)
	for _, matcher := range []FormatMatcher{BestFitFormatMatcher, BasicFormatMatcher} {
		for _, minute := range []NumericStyle{"", TwoDigitFieldStyle} {
			for _, tc := range []struct {
				step       time.Duration
				start, end string
			}{
				{100 * time.Millisecond, "0", "1"}, {10 * time.Millisecond, "00", "01"}, {time.Millisecond, "000", "001"},
			} {
				precision := len(tc.start)
				f, err := New("fa", Options{
					TimeZone: "UTC", TimeZoneName: ShortOffsetTimeZoneName, NumberingSystem: "latn",
					FormatMatcher: matcher, Hour: TwoDigitFieldStyle, Minute: minute, FractionalSecondDigits: precision,
				})
				if err != nil {
					t.Fatal(err)
				}
				end := start.Add(tc.step)
				r := f.ResolvedOptions()
				parts := f.FormatRangeToParts(start, end)
				if r.FractionalSecondDigits != precision || r.TimeZoneName == "" || f.Format(start) == f.Format(end) ||
					!slices.Contains(parts, RangePart{Type: PartFractionalSecond, Value: tc.start, Source: intl.StartRange}) ||
					!slices.Contains(parts, RangePart{Type: PartFractionalSecond, Value: tc.end, Source: intl.EndRange}) ||
					string(f.AppendFormatRange(nil, start, end)) != joinRangePartValues(parts) {
					t.Errorf("%s minute %q precision %d: %v", matcher, minute, precision, parts)
				}
			}
		}
	}
}

func TestClockWithZonePreservesSeconds(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 5, 8, 1, 3, 4, 0, time.UTC)
	end := start.Add(time.Second)
	for _, matcher := range []FormatMatcher{BestFitFormatMatcher, BasicFormatMatcher} {
		for _, zone := range []TimeZoneName{
			ShortTimeZoneName, LongTimeZoneName, ShortOffsetTimeZoneName,
			LongOffsetTimeZoneName, ShortGenericTimeZoneName, LongGenericTimeZoneName,
		} {
			for _, hour := range []NumericStyle{NumericFieldStyle, TwoDigitFieldStyle} {
				opts := Options{
					FormatMatcher: matcher, TimeZone: "UTC", NumberingSystem: "latn",
					Hour: hour, Minute: TwoDigitFieldStyle, Second: TwoDigitFieldStyle, TimeZoneName: zone,
				}
				f, err := New("fa", opts)
				if err != nil {
					t.Fatal(err)
				}
				r := f.ResolvedOptions()
				if r.Second != TwoDigitFieldStyle || r.TimeZoneName == "" ||
					!slices.Contains(f.FormatToParts(start), Part{Type: PartSecond, Value: "04"}) {
					t.Errorf("%s %s %s resolved to %+v, formatted %q", matcher, zone, hour, r, f.Format(start))
				}
				parts := f.FormatRangeToParts(start, end)
				if !slices.Contains(parts, RangePart{Type: PartSecond, Value: "04", Source: intl.StartRange}) ||
					!slices.Contains(parts, RangePart{Type: PartSecond, Value: "05", Source: intl.EndRange}) ||
					f.FormatRange(start, end) != joinRangePartValues(parts) {
					t.Errorf("%s %s %s range lost seconds: %v", matcher, zone, hour, parts)
				}
			}
		}
	}
}

func TestDateTimeFormatLocalizedRangeNamesKeepSources(t *testing.T) {
	t.Parallel()

	format, err := New("fr-FR", Options{
		Weekday:      LongFieldStyle,
		Month:        LongMonthStyle,
		Day:          NumericFieldStyle,
		Hour:         NumericFieldStyle,
		Minute:       TwoDigitFieldStyle,
		TimeZone:     "Europe/Paris",
		TimeZoneName: LongTimeZoneName,
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	start := time.Date(2026, time.March, 28, 22, 30, 0, 0, time.UTC)
	end := time.Date(2026, time.March, 29, 1, 30, 0, 0, time.UTC)
	text := format.FormatRange(start, end)
	parts := format.FormatRangeToParts(start, end)
	var joined string
	seen := map[intl.RangeSource]bool{}
	for _, part := range parts {
		joined += part.Value
		seen[part.Source] = true
	}
	if joined != text {
		t.Fatalf("joined FormatRangeToParts() = %q, want FormatRange() %q; parts=%#v", joined, text, parts)
	}
	if !reflect.DeepEqual(seen, map[intl.RangeSource]bool{intl.StartRange: true, intl.Shared: true, intl.EndRange: true}) {
		t.Fatalf("range sources = %#v, want start/shared/end; parts=%#v", seen, parts)
	}
}
