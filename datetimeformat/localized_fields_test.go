package datetimeformat

import (
	"reflect"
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
