package durationformat

import (
	"strings"
	"testing"
)

func FuzzFormat(f *testing.F) {
	f.Add(int64(0), int64(0), int64(0), int64(1), int64(2), int64(3), int64(4), int64(5), int64(6), int64(7))
	f.Add(int64(-1), int64(-2), int64(0), int64(0), int64(0), int64(0), int64(0), int64(0), int64(0), int64(0))
	f.Add(int64(1), int64(-1), int64(0), int64(0), int64(0), int64(0), int64(0), int64(0), int64(0), int64(0))
	f.Add(int64(0), int64(0), int64(0), int64(0), int64(0), int64(0), int64(0), int64(0), int64(0), int64(0))

	dfLong, err := New("en-US", Options{Style: LongStyle})
	if err != nil {
		f.Fatal(err)
	}
	dfDigital, err := New("en-US", Options{Style: DigitalStyle})
	if err != nil {
		f.Fatal(err)
	}

	f.Fuzz(func(t *testing.T, y, mo, w, d, h, mi, s, ms, us, ns int64) {
		dur := Duration{
			Years: y, Months: mo, Weeks: w, Days: d,
			Hours: h, Minutes: mi, Seconds: s,
			Milliseconds: ms, Microseconds: us, Nanoseconds: ns,
		}
		for _, df := range []*DurationFormat{dfLong, dfDigital} {
			text, err := df.Format(dur)
			parts, partsErr := df.FormatToParts(dur)
			if (err != nil) != (partsErr != nil) {
				t.Fatalf("error mismatch for %+v: Format=%v, FormatToParts=%v", dur, err, partsErr)
			}
			if err != nil {
				continue
			}
			var b strings.Builder
			for _, p := range parts {
				b.WriteString(p.Value)
			}
			if b.String() != text {
				t.Fatalf("Format(%+v) = %q != Join(FormatToParts) = %q", dur, text, b.String())
			}
			appended, appErr := df.AppendFormat(nil, dur)
			if appErr != nil || string(appended) != text {
				t.Fatalf("AppendFormat(%+v) = %q, %v; want %q", dur, appended, appErr, text)
			}
		}
	})
}
