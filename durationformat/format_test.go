package durationformat

import (
	"strings"
	"testing"
)

func TestFormatEqualsConcatOfParts(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		opts Options
		dur  Duration
	}{
		{name: "default long", opts: Options{}, dur: Duration{Hours: 1, Minutes: 30, Seconds: 15}},
		{name: "negative", opts: Options{}, dur: Duration{Hours: -1, Minutes: -30}},
		{name: "digital numeric", opts: Options{Style: DigitalStyle}, dur: Duration{Hours: 1, Minutes: 2, Seconds: 3}},
		{name: "fractional seconds", opts: Options{Style: DigitalStyle}, dur: Duration{Seconds: 1, Milliseconds: 234}},
		{name: "mixed styles", opts: Options{Years: LongUnitStyle, Months: NarrowUnitStyle, Days: ShortUnitStyle}, dur: Duration{Years: 1, Months: 2, Days: 3}},
		{name: "single unit", opts: Options{}, dur: Duration{Days: 5}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f, err := New("en", tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			got, err := f.Format(tc.dur)
			if err != nil {
				t.Fatal(err)
			}
			parts, err := f.FormatToParts(tc.dur)
			if err != nil {
				t.Fatal(err)
			}
			var b strings.Builder
			for _, p := range parts {
				b.WriteString(p.Value)
			}
			if want := b.String(); got != want {
				t.Errorf("Format = %q, concat(FormatToParts) = %q", got, want)
			}
			appended, err := f.AppendFormat([]byte("prefix:"), tc.dur)
			if err != nil {
				t.Fatal(err)
			}
			if string(appended) != "prefix:"+got {
				t.Errorf("AppendFormat = %q, want %q", appended, "prefix:"+got)
			}
		})
	}
}

func TestLargeFractionalDurationPreservesLeadingZeros(t *testing.T) {
	t.Parallel()

	f, err := New("en", Options{
		Style: DigitalStyle,
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := f.Format(Duration{
		Seconds:      1,
		Milliseconds: 10_000_000_000_000_000,
		Nanoseconds:  5,
	})
	if err != nil {
		t.Fatal(err)
	}
	const want = "0:00:10000000000001.000000005"
	if got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
}
