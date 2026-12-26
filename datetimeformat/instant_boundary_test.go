package datetimeformat

import (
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
