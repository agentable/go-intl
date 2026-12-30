package datetimeformat

import (
	"math"
	"strings"
	"testing"
	"time"
)

func TestInstantBoundary(t *testing.T) {
	t.Parallel()
	f, err := New("en-US", Options{TimeZone: "UTC"})
	if err != nil {
		t.Fatal(err)
	}
	positive := time.Unix(8640000000000, 0)
	negative := time.Unix(-8640000000000, 0)
	for _, tc := range []struct {
		name    string
		instant time.Time
	}{
		{"positive bound", positive},
		{"negative bound", negative},
		{"positive beyond ECMA-262 bound", positive.Add(time.Nanosecond)},
		{"negative beyond ECMA-262 bound", negative.Add(-time.Nanosecond)},
		{"negative submillisecond", time.Unix(0, -1)},
		{"zero Go time", time.Time{}},
		{"BCE", time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			text := f.Format(tc.instant)
			if text == "" {
				t.Errorf("Format(%v) returned empty string", tc.instant)
			}
			if got := joinPartValues(f.FormatToParts(tc.instant)); got != text {
				t.Errorf("FormatToParts join = %q, want %q", got, text)
			}
			if got, parts := f.FormatRange(tc.instant, positive), joinRangePartValues(f.FormatRangeToParts(tc.instant, positive)); got != parts {
				t.Errorf("FormatRange = %q, parts join = %q", got, parts)
			}
			if got, parts := f.FormatRange(negative, tc.instant), joinRangePartValues(f.FormatRangeToParts(negative, tc.instant)); got != parts {
				t.Errorf("FormatRange = %q, parts join = %q", got, parts)
			}
		})
	}
}

func TestInstantBoundaryYear(t *testing.T) {
	t.Parallel()
	// January 1 of years 2^31 and -2^31. time.Date takes a platform-sized int.
	ad := time.Unix(67_767_976_233_532_800, 0)
	bc := time.Unix(-67_768_100_567_971_200, 0)
	for _, tc := range []struct {
		year                        NumericStyle
		digits, before, at, ancient string
	}{
		{NumericFieldStyle, "latn", "2147483647 AD", "2147483648 AD", "2147483649 BC"},
		{TwoDigitFieldStyle, "latn", "47 AD", "48 AD", "49 BC"},
		{TwoDigitFieldStyle, "hanidec", "四七 AD", "四八 AD", "四九 BC"},
	} {
		f, err := New("en-US", Options{TimeZone: "UTC", Year: tc.year, Era: "short", NumberingSystem: tc.digits})
		if err != nil {
			t.Fatal(err)
		}
		before := ad.Add(-time.Second)
		for instant, want := range map[time.Time]string{before: tc.before, ad: tc.at, bc: tc.ancient} {
			if got, parts := f.Format(instant), joinPartValues(f.FormatToParts(instant)); got != want || parts != want {
				t.Errorf("Unix %d: Format = %q, parts = %q, want %q", instant.Unix(), got, parts, want)
			}
		}
		// Opposite eras remain distinguishable even when displaying only two digits.
		parts := f.FormatRangeToParts(bc, ad)
		assertRangePartsHaveEndpoints(t, parts)
		if got := f.FormatRange(bc, ad); got != joinRangePartValues(parts) || !strings.Contains(got, tc.ancient) || !strings.Contains(got, tc.at) {
			t.Errorf("FormatRange = %q, parts = %#v", got, parts)
		}
	}
}

func TestSameEraYearRange(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		style       NumericStyle
		end         time.Time
		first, last string
	}{
		// The years differ by 2^32. Unix seconds fit on 32-bit systems too.
		{NumericFieldStyle, time.Unix(135_536_078_568_643_200, 0), "2026", "4294969322"},
		{TwoDigitFieldStyle, start.AddDate(100, 0, 0), "26", "26"},
	} {
		f, err := New("en-US", Options{TimeZone: "UTC", Era: "short", Year: tc.style})
		if err != nil {
			t.Fatal(err)
		}
		assertRangePartsShared(t, f.FormatRangeToParts(start, start.AddDate(0, 0, 1)))
		assertRangeField(t, f.FormatRangeToParts(start, tc.end), PartYear, tc.first, tc.last)
		assertRangeField(t, f.FormatRangeToParts(tc.end, start), PartYear, tc.last, tc.first)
	}
}

func TestInstantBoundaryUnixSeconds(t *testing.T) {
	t.Parallel()
	b := time.Unix(math.MinInt64, 0).UTC()
	// A Gregorian cycle exceeds time.Duration. Its date and weekday repeat.
	const halfCycle = 146097 * 12 * time.Hour
	prior := b.Add(-halfCycle).Add(-halfCycle)
	for _, tc := range []struct {
		zone, minute, previous, current, next, offset string
	}{
		{"UTC", "Sun, Jan 27, 292277022658 BC, 08:29:", "51", "52", "53", " GMT+00:00"},
		{"+18:00", "Mon, Jan 28, 292277022658 BC, 02:29:", "51", "52", "53", " GMT+18:00"},
		{"Europe/Paris", "Sun, Jan 27, 292277022658 BC, 08:39:", "12", "13", "14", " GMT+00:09:21"},
	} {
		f, err := New("en-US", Options{
			TimeZone: tc.zone, TimeZoneName: LongOffsetTimeZoneName,
			Weekday: "short", Era: "short", Year: "numeric", Month: "short", Day: "numeric",
			HourCycle: H23HourCycle, Hour: "2-digit", Minute: "2-digit", Second: "2-digit", FractionalSecondDigits: 3,
		})
		if err != nil {
			t.Fatal(err)
		}
		priorMinute := strings.Replace(tc.minute, "292277022658", "292277023058", 1)
		if got, want := f.Format(prior), priorMinute+tc.current+".000"+tc.offset; got != want {
			t.Errorf("%s one cycle earlier = %q, want %q", tc.zone, got, want)
		}
		for delta, second := range map[time.Duration]string{
			-time.Second: tc.previous + ".000", -time.Millisecond: tc.previous + ".999",
			-time.Nanosecond: tc.current + ".000", 0: tc.current + ".000",
			time.Nanosecond: tc.current + ".001", time.Millisecond: tc.current + ".001", time.Second: tc.next + ".000",
		} {
			at, want := b.Add(delta), tc.minute+second+tc.offset
			if got, parts := f.Format(at), joinPartValues(f.FormatToParts(at)); got != want || parts != want || string(f.AppendFormat([]byte("!"), at)) != "!"+want {
				t.Errorf("%s %s: Format = %q, parts = %q, want %q", tc.zone, delta, got, parts, want)
			}
		}
		for _, delta := range []time.Duration{-time.Nanosecond, -time.Millisecond} {
			a := b.Add(delta)
			for _, pair := range [][2]time.Time{{a, b}, {b, a}} {
				start, end := pair[0], pair[1]
				got := f.FormatRange(start, end)
				parts := f.FormatRangeToParts(start, end)
				if got != joinRangePartValues(parts) || string(f.AppendFormatRange([]byte("!"), start, end)) != "!"+got {
					t.Errorf("range %q, parts %#v", got, parts)
				}
				if delta == -time.Nanosecond {
					assertRangePartsShared(t, parts)
					if got != f.Format(b) {
						t.Errorf("sub-millisecond range = %q, want %q", got, f.Format(b))
					}
				} else {
					assertRangePartsHaveEndpoints(t, parts)
				}
			}
		}
	}
}

func TestParisMetazoneStart(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		form              TimeZoneName
		historical, epoch string
	}{
		{LongTimeZoneName, "Central European Standard Time", "Central European Standard Time"},
		{LongOffsetTimeZoneName, "GMT+00:09:21", "GMT+01:00"},
	} {
		f, err := New("en-US", Options{TimeZone: "Europe/Paris", Hour: NumericFieldStyle, TimeZoneName: tc.form})
		if err != nil {
			t.Fatal(err)
		}
		assertZoneNameMethods(t, f, time.Date(1900, time.January, 15, 12, 0, 0, 0, time.UTC), tc.historical)
		assertZoneNameMethods(t, f, time.UnixMilli(-1), tc.epoch)
		assertZoneNameMethods(t, f, time.UnixMilli(0), tc.epoch)
	}
}

func TestLisbonMetazoneBoundaries(t *testing.T) {
	t.Parallel()
	f, err := New("en-US", Options{TimeZone: "Europe/Lisbon", TimeZoneName: LongTimeZoneName})
	if err != nil {
		t.Fatal(err)
	}
	earliest, latest := time.UnixMilli(math.MinInt64), time.UnixMilli(math.MaxInt64)
	change := time.Date(1996, time.March, 31, 1, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		instant time.Time
		region  string
	}{
		{earliest.Add(-time.Millisecond), "Central European"},
		{earliest, "Central European"},
		{change.Add(-time.Millisecond), "Central European"},
		{change, "Western European"},
		{latest, "Western European"},
		{latest.Add(time.Millisecond), "Western European"},
	} {
		parts := f.FormatToParts(tc.instant)
		var name string
		for _, p := range parts {
			if p.Type == PartTimeZoneName {
				name = p.Value
			}
		}
		if !strings.HasPrefix(name, tc.region) {
			t.Errorf("time zone at %v = %q, want %s name", tc.instant, name, tc.region)
		}
		text := f.Format(tc.instant)
		if got := joinPartValues(parts); got != text {
			t.Errorf("joined parts at %v = %q, want %q", tc.instant, got, text)
		}
		if got := f.AppendFormat([]byte("prefix"), tc.instant); string(got) != "prefix"+text {
			t.Errorf("AppendFormat(%v) = %q", tc.instant, got)
		}
	}
	start, end := earliest.Add(-time.Millisecond), latest.Add(time.Millisecond)
	interval := f.FormatRange(start, end)
	if got := joinRangePartValues(f.FormatRangeToParts(start, end)); got != interval {
		t.Errorf("joined range parts = %q, want %q", got, interval)
	}
	if got := f.AppendFormatRange([]byte("prefix"), start, end); string(got) != "prefix"+interval {
		t.Errorf("AppendFormatRange = %q", got)
	}
}
