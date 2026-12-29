package datetimeformat

import (
	"math"
	"testing"
	"time"
)

func TestGregoryLocalTimeEraDisplayYear(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		year        int
		era         string
		displayYear int64
	}{
		{name: "ad", year: 2026, era: "AD", displayYear: 2026},
		{name: "year-zero", year: 0, era: "BC", displayYear: 1},
		{name: "negative-year", year: -44, era: "BC", displayYear: 45},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			local := gregoryLocalTime(time.Date(tt.year, time.March, 15, 12, 34, 56, 789, time.UTC))
			if local.Era != tt.era || local.displayYear() != tt.displayYear {
				t.Fatalf("gregoryLocalTime(%d).era/displayYear = %q/%d, want %q/%d", tt.year, local.Era, local.displayYear(), tt.era, tt.displayYear)
			}
		})
	}
}

func TestGregoryTimeInLocationFreezesConvertedFields(t *testing.T) {
	t.Parallel()

	loc := time.FixedZone("UTC+02", 2*60*60)
	instant := time.Date(2026, time.January, 1, 23, 30, 5, 7, time.UTC)
	converted, local := gregoryTimeInLocation(instant, loc)
	want := instant.In(loc)
	if !converted.Equal(want) || !local.Time.Equal(want) {
		t.Fatalf("gregoryTimeInLocation() time = %v/%v, want %v", converted, local.Time, want)
	}
	if local.Year != 2026 || local.Month != time.January || local.Day != 2 ||
		local.Hour != 1 || local.Minute != 30 || local.Second != 5 || local.Nanosecond != 7 ||
		local.Weekday != time.Friday || local.Era != "AD" {
		t.Fatalf("gregoryTimeInLocation() fields = %#v, want converted UTC+02 Gregorian fields", local)
	}
}

func TestGregoryLocalTimeMatchesStdlibAcrossErasAndZones(t *testing.T) {
	t.Parallel()

	zones := []*time.Location{
		time.UTC,
		time.FixedZone("UTC-07", -7*3600),
		time.FixedZone("UTC+05:30", 5*3600+30*60),
	}
	dates := []time.Time{
		time.Date(-10000, time.January, 1, 0, 0, 0, 0, time.UTC),
		time.Date(-1, time.December, 31, 23, 59, 59, 123_000_000, time.UTC),
		time.Date(0, time.February, 29, 12, 0, 0, 0, time.UTC),
		time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC),
		time.Date(1900, time.February, 28, 23, 59, 59, 0, time.UTC),
		time.Date(1969, time.December, 31, 23, 59, 59, 999_000_000, time.UTC),
		time.Date(1970, time.January, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2000, time.February, 29, 15, 4, 5, 0, time.UTC),
		time.Date(2024, time.March, 1, 0, 0, 0, 0, time.UTC),
		time.Date(9999, time.December, 31, 23, 59, 59, 0, time.UTC),
	}
	for _, z := range zones {
		for _, base := range dates {
			in := base.In(z)
			got := gregoryLocalTime(in)
			wy, wm, wd := in.Date()
			wh, wmin, ws := in.Clock()
			if got.Year != int64(wy) || got.Month != wm || got.Day != wd ||
				got.Hour != wh || got.Minute != wmin || got.Second != ws ||
				got.Weekday != in.Weekday() || got.Nanosecond != in.Nanosecond() {
				t.Fatalf("gregoryLocalTime(%v) = %+v, want %d-%02d-%02d %02d:%02d:%02d (%v)",
					in, got, wy, wm, wd, wh, wmin, ws, in.Weekday())
			}
		}
	}
}

func TestLocalTimeOffsetAtUnixLimits(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		sec    int64
		offset int
	}{
		{math.MinInt64 + 3599, -3600},
		{math.MaxInt64 - 3600, 3600},
		{3599, -3600},
		{-3601, 3600},
	} {
		at := time.Unix(tc.sec, 0).In(time.FixedZone("offset", tc.offset))
		a, b := gregoryLocalTime(at), gregoryLocalTime(at.Add(time.Second))
		if tc.sec == 3599 || tc.sec == -3601 {
			if a.Year != 1969 || a.Day != 31 || a.Hour != 23 || b.Year != 1970 || b.Day != 1 || b.Hour != 0 {
				t.Errorf("bad midnight transition: %+v to %+v", a, b)
			}
		} else if a.Era != b.Era || a.Year != b.Year || a.Day != b.Day || a.Hour != b.Hour || a.Minute != b.Minute || a.Second+1 != b.Second {
			t.Errorf("discontinuous local time: %+v to %+v", a, b)
		}
	}
}
