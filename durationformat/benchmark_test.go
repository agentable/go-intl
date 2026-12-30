package durationformat

import "testing"

func BenchmarkDurationFormat_Short_PerCall(b *testing.B) {
	benchmarkPerCall(b, Options{}, benchmarkDuration())
}

// Include the first use of all ten text units in each construction.
func BenchmarkDurationFormat_Long_PerCall(b *testing.B) {
	d := benchmarkDuration()
	d.Microseconds, d.Nanoseconds = 9, 10
	benchmarkPerCall(b, Options{Style: LongStyle}, d)
}

func benchmarkPerCall(b *testing.B, opts Options, d Duration) {
	b.Helper()
	b.ReportAllocs()
	for b.Loop() {
		f, err := New("en-US", opts)
		if err != nil {
			b.Fatal(err)
		}
		if _, err := f.Format(d); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDurationFormat_Short_Cached(b *testing.B) {
	format := benchmarkDurationFormat(b, Options{})
	duration := benchmarkDuration()

	b.ReportAllocs()
	for b.Loop() {
		if _, err := format.Format(duration); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDurationFormat_Digital_Cached(b *testing.B) {
	format := benchmarkDurationFormat(b, Options{Style: DigitalStyle})
	duration := Duration{Hours: 12, Minutes: 3, Seconds: 4, Milliseconds: 567}

	b.ReportAllocs()
	for b.Loop() {
		if _, err := format.Format(duration); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDurationFormat_TextSeconds_Cached(b *testing.B) {
	format := benchmarkDurationFormat(b, Options{Seconds: LongUnitStyle, Milliseconds: NumericUnitStyle})
	duration := Duration{Seconds: -1, Milliseconds: -473}

	b.ReportAllocs()
	for b.Loop() {
		if got, err := format.Format(duration); err != nil || got != "-1.473 seconds" {
			b.Fatalf("Format() = %q, %v; want -1.473 seconds", got, err)
		}
	}
}

// Run alone with -benchtime=1x to include the first load of shared data.
func BenchmarkDurationFormat_NewDigital(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, err := New("en-US", Options{Style: DigitalStyle}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDurationFormat_DigitalParts(b *testing.B) {
	f := benchmarkDurationFormat(b, Options{Style: DigitalStyle})
	d := Duration{Hours: -1, Minutes: -2, Seconds: -3, Milliseconds: -4}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := f.FormatToParts(d); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDurationFormat_UnitPrograms_New(b *testing.B) {
	for _, tc := range []struct {
		name string
		opts Options
	}{
		{"digital", Options{Style: DigitalStyle}},
		{"numeric-seconds", Options{Seconds: NumericUnitStyle}},
		{"two-digit-seconds", Options{Seconds: TwoDigitUnitStyle}},
		{"fixed-fraction", Options{Style: DigitalStyle, FractionalDigits: new(3)}},
		{"text-seconds", Options{Seconds: LongUnitStyle, Milliseconds: NumericUnitStyle}},
		{"text-milliseconds", Options{Milliseconds: LongUnitStyle, Microseconds: NumericUnitStyle}},
		{"text-microseconds", Options{Microseconds: LongUnitStyle, Nanoseconds: NumericUnitStyle}},
		{"text-units", Options{Style: LongStyle}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			if _, err := New("en-US", tc.opts); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				if _, err := New("en-US", tc.opts); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func benchmarkDurationFormat(b *testing.B, opts Options) *DurationFormat {
	b.Helper()

	format, err := New("en-US", opts)
	if err != nil {
		b.Fatal(err)
	}
	return format
}

func benchmarkDuration() Duration {
	return Duration{Years: 1, Months: 2, Weeks: 3, Days: 4, Hours: 5, Minutes: 6, Seconds: 7, Milliseconds: 8}
}
