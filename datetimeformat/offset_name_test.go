package datetimeformat

import (
	"strings"
	"testing"
	"time"
)

func TestOffsetNameMinuteWidth(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ locale, zone, form, want string }{
		{"en-US", "-00", "short", "GMT"}, {"en-US", "-00", "long", "GMT+00:00"},
		{"en-US", "+05:30", "longGeneric", "GMT+05:30"}, {"en-US", "-03:30", "shortGeneric", "GMT-3:30"},
		{"en-US", "+23:59", "long", "GMT+23:59"}, {"fi", "+05:03", "longGeneric", "UTC+05.03"},
		{"en-US-u-nu-arab", "+05:30", "longGeneric", "GMT+٠٥:٣٠"},
		{"en-US", "+05:03", "shortOffset", "GMT+5:03"}, {"en-US", "-05:05", "shortOffset", "GMT-5:05"},
		{"en-US", "+05:00", "shortOffset", "GMT+5"}, {"en-US", "+00:00", "shortOffset", "GMT+0"},
		{"en-US", "+00:00", "longOffset", "GMT+00:00"}, {"en-US", "-05:03", "longOffset", "GMT-05:03"},
		{"fi", "+05:03", "shortOffset", "UTC+5.03"}, {"fi", "-05:05", "shortOffset", "UTC-5.05"},
		{"fi", "+05:00", "shortOffset", "UTC+5"}, {"fi", "-05:00", "longOffset", "UTC-05.00"},
	} {
		t.Run(tc.locale+tc.zone+tc.form, func(t *testing.T) {
			t.Parallel()
			f, err := New(tc.locale, Options{TimeZone: tc.zone, TimeZoneName: TimeZoneName(tc.form), Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle})
			if err != nil {
				t.Fatal(err)
			}
			assertZoneNameMethods(t, f, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), tc.want)
		})
	}
}

func assertZoneNameMethods(t *testing.T, f *DateTimeFormat, instant time.Time, want string) {
	t.Helper()
	parts := f.FormatToParts(instant)
	joined := ""
	found := false
	for _, p := range parts {
		joined += p.Value
		if p.Type == PartTimeZoneName {
			found = true
			if p.Value != want {
				t.Errorf("timeZoneName = %q, want %q", p.Value, want)
			}
		}
	}
	if !found {
		t.Fatal("no zone part")
	}
	if text := f.Format(instant); text != joined {
		t.Fatalf("Format = %q, parts %q", text, joined)
	}
	end := instant.Add(3 * time.Hour)
	rangeParts := f.FormatRangeToParts(instant, end)
	joined = ""
	found = false
	for _, p := range rangeParts {
		joined += p.Value
		if p.Type == PartTimeZoneName {
			found = true
			if p.Value != want {
				t.Errorf("range timeZoneName = %q, want %q", p.Value, want)
			}
		}
	}
	if !found {
		t.Fatalf("no range zone part: %v", rangeParts)
	}
	if text := f.FormatRange(instant, end); text != joined || !strings.Contains(text, want) {
		t.Errorf("FormatRange = %q, parts %q", text, joined)
	}
}

func TestOffsetNameNumberingSystem(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ tag, nu, zone, form, want string }{
		{"en-US-u-nu-arab", "", "+05:30", "longOffset", "GMT+٠٥:٣٠"},
		{"en-US", "arab", "-05:03", "shortOffset", "GMT-٥:٠٣"},
		{"en-US", "arab", "+05:03", "shortOffset", "GMT+٥:٠٣"},
		{"en-US", "arab", "-05:30", "longOffset", "GMT-٠٥:٣٠"},
		{"en-US-u-nu-arab", "latn", "+05:30", "longOffset", "GMT+05:30"},
		{"en-US", "arab", "Etc/GMT-5", "long", "GMT+٠٥:٠٠"},
		{"en-US", "arab", "America/New_York", "long", "Eastern Standard Time"},
	} {
		t.Run(tc.tag+tc.nu+tc.zone+tc.form, func(t *testing.T) {
			t.Parallel()
			f, err := New(tc.tag, Options{TimeZone: tc.zone, TimeZoneName: TimeZoneName(tc.form), NumberingSystem: tc.nu, Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle})
			if err != nil {
				t.Fatal(err)
			}
			assertZoneNameMethods(t, f, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), tc.want)
		})
	}
}

func TestHistoricalOffsetSeconds(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ form, nu, want string }{{"longOffset", "latn", "GMT+00:09:21"}, {"shortOffset", "latn", "GMT+0:09:21"}, {"longOffset", "arab", "GMT+٠٠:٠٩:٢١"}} {
		t.Run(tc.form+tc.nu, func(t *testing.T) {
			t.Parallel()
			f, err := New("en-US", Options{TimeZone: "Europe/Paris", TimeZoneName: TimeZoneName(tc.form), NumberingSystem: tc.nu, Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle})
			if err != nil {
				t.Fatal(err)
			}
			assertZoneNameMethods(t, f, time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC), tc.want)
		})
	}
}
