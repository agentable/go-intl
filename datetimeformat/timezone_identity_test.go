package datetimeformat

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/testprocess"
)

func TestPrimaryTimeZoneDisplayIdentity(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ locale, zone, primary, want string }{
		{"en-US", "Asia/Kolkata", "Asia/Kolkata", "India Standard Time"}, {"en-US", "Asia/Calcutta", "Asia/Kolkata", "India Standard Time"},
		{"en-US", "Europe/Kyiv", "Europe/Kyiv", "Eastern European Standard Time"}, {"en-US", "Europe/Kiev", "Europe/Kyiv", "Eastern European Standard Time"},
		{"en-US", "UTC", "UTC", "Coordinated Universal Time"}, {"en-US", "Etc/UTC", "UTC", "Coordinated Universal Time"},
		{"fr", "Asia/Kolkata", "Asia/Kolkata", "heure de l’Inde"},
	} {
		t.Run(tc.locale+tc.zone, func(t *testing.T) {
			t.Parallel()
			f, err := New(tc.locale, Options{TimeZone: tc.zone, TimeZoneName: LongTimeZoneName, Hour: NumericFieldStyle, Minute: TwoDigitFieldStyle})
			if err != nil {
				t.Fatal(err)
			}
			if got := f.ResolvedOptions().TimeZone; got != tc.primary {
				t.Errorf("primary = %q, want %q", got, tc.primary)
			}
			assertZoneNameMethods(t, f, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), tc.want)
		})
	}
}

func TestAbidjanTimeZoneNames(t *testing.T) {
	t.Parallel()
	historical := time.Date(1900, time.January, 15, 12, 0, 0, 0, time.UTC)
	modern := time.Date(2025, time.January, 15, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		form               TimeZoneName
		historical, modern string
	}{
		{ShortTimeZoneName, "GMT-0:16:08", "GMT"},
		{LongTimeZoneName, "GMT-00:16:08", "Greenwich Mean Time"},
		{ShortGenericTimeZoneName, "Côte d’Ivoire Time", "GMT"},
		{LongGenericTimeZoneName, "Côte d’Ivoire Time", "Greenwich Mean Time"},
		{LongOffsetTimeZoneName, "GMT-00:16:08", "GMT+00:00"},
	} {
		t.Run(string(tc.form), func(t *testing.T) {
			t.Parallel()
			f, err := New("en-US", Options{TimeZone: "Africa/Abidjan", TimeZoneName: tc.form, Hour: NumericFieldStyle})
			if err != nil {
				t.Fatal(err)
			}
			assertZoneNameMethods(t, f, historical, tc.historical)
			assertZoneNameMethods(t, f, modern, tc.modern)
		})
	}
}

func TestGenericNameAcrossDifferentOffsets(t *testing.T) {
	t.Parallel()
	instant := time.Date(2022, time.March, 20, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		zone  string
		style TimeZoneName
		want  string
	}{
		{"America/Merida", ShortGenericTimeZoneName, "CT"},
		{"America/Chicago", ShortGenericTimeZoneName, "CT"},
		{"America/Merida", ShortOffsetTimeZoneName, "GMT-6"},
		{"America/Chicago", ShortOffsetTimeZoneName, "GMT-5"},
	} {
		f, err := New("en-US", Options{TimeZone: tc.zone, TimeZoneName: tc.style, Hour: NumericFieldStyle})
		if err != nil {
			t.Fatal(err)
		}
		assertZoneNameMethods(t, f, instant, tc.want)
	}
}

func TestChitaMetazoneGap(t *testing.T) {
	t.Parallel()
	f, err := New("en-US", Options{TimeZone: "Asia/Chita", TimeZoneName: LongTimeZoneName, Hour: NumericFieldStyle})
	if err != nil {
		t.Fatal(err)
	}
	// CLDR leaves one hour between the Yakutsk and Irkutsk periods.
	start := time.Date(2014, time.October, 25, 16, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	for _, tc := range []struct {
		at   time.Time
		want string
	}{
		{start.Add(-time.Millisecond), "Yakutsk Standard Time"},
		{start, "GMT+08:00"},
		{end.Add(-time.Millisecond), "GMT+08:00"},
		{end, "Irkutsk Standard Time"},
	} {
		var name string
		for _, part := range f.FormatToParts(tc.at) {
			if part.Type == PartTimeZoneName {
				name = part.Value
			}
		}
		if name != tc.want {
			t.Errorf("time zone at %v = %q, want %q", tc.at, name, tc.want)
		}
	}
}

func TestDublinTimeZoneNames(t *testing.T) {
	t.Parallel()
	spring := time.Date(2025, time.March, 30, 1, 0, 0, 0, time.UTC)
	autumn := time.Date(2025, time.October, 26, 1, 0, 0, 0, time.UTC)
	for _, style := range []struct {
		form           TimeZoneName
		winter, summer string
	}{
		{LongTimeZoneName, "Greenwich Mean Time", "Irish Standard Time"},
		{ShortTimeZoneName, "GMT", "GMT+1"},
		{ShortOffsetTimeZoneName, "GMT+0", "GMT+1"},
		{LongGenericTimeZoneName, "Ireland Time", "Ireland Time"},
	} {
		f, err := New("en-US", Options{
			TimeZone: "Europe/Dublin", TimeZoneName: style.form,
			Hour: TwoDigitFieldStyle, HourCycle: H23HourCycle,
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			instant    time.Time
			hour, name string
		}{
			{time.Date(2025, time.January, 15, 12, 0, 0, 0, time.UTC), "12", style.winter},
			{time.Date(2025, time.July, 15, 12, 0, 0, 0, time.UTC), "13", style.summer},
			{spring.Add(-time.Millisecond), "00", style.winter},
			{spring, "02", style.summer},
			{spring.Add(time.Millisecond), "02", style.summer},
			{autumn.Add(-time.Millisecond), "01", style.summer},
			{autumn, "01", style.winter},
			{autumn.Add(time.Millisecond), "01", style.winter},
		} {
			var hour, name string
			for _, part := range f.FormatToParts(tc.instant) {
				if part.Type == PartHour {
					hour = part.Value
				}
				if part.Type == PartTimeZoneName {
					name = part.Value
				}
			}
			if hour != tc.hour || name != tc.name {
				t.Errorf("%s at %s = (%q, %q), want (%q, %q)", style.form, tc.instant, hour, name, tc.hour, tc.name)
			}
		}
	}
}

func TestTimeZoneLocationFallback(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		tag, zone     string
		form          TimeZoneName
		january, july string
	}{
		{"zh", "America/Indiana/Vincennes", ShortGenericTimeZoneName, "印第安纳州温森斯时间", "印第安纳州温森斯时间"},
		{"zh", "America/Indiana/Vincennes", ShortTimeZoneName, "GMT-5", "GMT-4"},
		{"en-US", "America/Indiana/Vincennes", ShortGenericTimeZoneName, "ET", "ET"},
		{"en-US", "America/Argentina/Rio_Gallegos", ShortGenericTimeZoneName, "Río Gallegos Time", "Río Gallegos Time"},
		{"zh", "America/Argentina/Rio_Gallegos", ShortGenericTimeZoneName, "里奥加耶戈斯时间", "里奥加耶戈斯时间"},
		{"en-US", "America/Argentina/Buenos_Aires", ShortGenericTimeZoneName, "GMT-3", "GMT-3"},
		{"en-US", "America/Buenos_Aires", ShortGenericTimeZoneName, "GMT-3", "GMT-3"},
		{"en-US", "Australia/Sydney", ShortGenericTimeZoneName, "GMT+11", "GMT+10"},
		{"en-US", "Europe/London", LongGenericTimeZoneName, "United Kingdom Time", "United Kingdom Time"},
		{"zh", "Europe/London", LongGenericTimeZoneName, "英国时间", "英国时间"},
		{"en-US", "Asia/Tokyo", ShortGenericTimeZoneName, "Japan Time", "Japan Time"},
		{"en-US", "+05:30", ShortGenericTimeZoneName, "GMT+5:30", "GMT+5:30"},
	} {
		t.Run(tc.tag+"/"+tc.zone+"/"+string(tc.form), func(t *testing.T) {
			t.Parallel()
			f, err := New(tc.tag, Options{TimeZone: tc.zone, Hour: NumericFieldStyle, TimeZoneName: tc.form})
			if err != nil {
				t.Fatal(err)
			}
			assertZoneNameMethods(t, f, time.Date(2025, time.January, 15, 12, 0, 0, 0, time.UTC), tc.january)
			assertZoneNameMethods(t, f, time.Date(2025, time.July, 15, 12, 0, 0, 0, time.UTC), tc.july)
		})
	}
}

func TestHostZoneInfoPrecedence(t *testing.T) {
	// Go reads ZONEINFO once, on the first lookup in this process.
	if !testprocess.RunInFreshProcess(t, "GO_INTL_TEST_ZONEINFO") {
		return
	}
	dir := t.TempDir()
	t.Setenv("ZONEINFO", dir)
	for _, name := range []string{"America/New_York", "Test/City"} {
		writeZoneTransition(t, dir, name, time.Unix(0, 0), 0, 20700)
	}
	if _, err := time.LoadLocation("Test/City"); err != nil {
		t.Fatal(err)
	}
	if _, err := New("en", Options{TimeZone: "Test/City"}); !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("unregistered host zone: %v", err)
	}
	for _, name := range []string{"us/eastern", "America/New_York"} {
		f, err := New("en-US", Options{TimeZone: name, HourCycle: "h23", Hour: "2-digit", Minute: "2-digit", Second: "2-digit", TimeZoneName: LongOffsetTimeZoneName})
		if err != nil {
			t.Fatal(err)
		}
		if got := f.ResolvedOptions().TimeZone; got != "America/New_York" {
			t.Errorf("%s resolved to %s", name, got)
		}
		for ms, want := range map[int64]string{-1: "23:59:59 GMT+00:00", 0: "05:45:00 GMT+05:45"} {
			if got := f.Format(time.UnixMilli(ms)); got != want {
				t.Errorf("%s at %d ms = %q, want %q", name, ms, got, want)
			}
		}
	}
}

// writeZoneTransition writes a TZif v1 file with one transition and offsets in seconds.
func writeZoneTransition(t *testing.T, dir, name string, at time.Time, before, after int32) {
	t.Helper()
	data := make([]byte, 20)
	copy(data, "TZif")
	for _, n := range []uint32{0, 0, 0, 1, 2, 8} {
		data = binary.BigEndian.AppendUint32(data, n)
	}
	data = binary.BigEndian.AppendUint32(data, uint32(at.Unix()))
	data = append(data, 1) // transition to the second type
	data = binary.BigEndian.AppendUint32(data, uint32(before))
	data = append(data, 0, 0) // DST flag and name index
	data = binary.BigEndian.AppendUint32(data, uint32(after))
	data = append(data, 1, 4)
	data = append(data, "AAA\x00BBB\x00"...)
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}
