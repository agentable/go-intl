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
