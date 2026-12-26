package durationformat_test

import (
	"fmt"
	"time"

	"github.com/agentable/go-intl/durationformat"
)

// Example demonstrates Intl.DurationFormat.prototype.format from ECMA-402.
func Example() {
	format, err := durationformat.New("en", durationformat.Options{
		Style: durationformat.DigitalStyle,
	})
	if err != nil {
		panic(err)
	}

	out, err := format.Format(durationformat.Duration{
		Hours:   1,
		Minutes: 2,
		Seconds: 3,
	})
	if err != nil {
		panic(err)
	}

	fmt.Println(out)

	// Output:
	// 1:02:03
}

// Example_options demonstrates Intl.DurationFormat constructor options from ECMA-402.
func Example_options() {
	format, err := durationformat.New("en", durationformat.Options{
		Style: durationformat.LongStyle,
	})
	if err != nil {
		panic(err)
	}

	out, err := format.Format(durationformat.Duration{
		Hours:   1,
		Minutes: 2,
	})
	if err != nil {
		panic(err)
	}

	fmt.Println(out)

	// Output:
	// 1 hour, 2 minutes
}

// ExampleFromStd demonstrates converting a standard library time.Duration.
func ExampleFromStd() {
	format, err := durationformat.New("en", durationformat.Options{
		Style: durationformat.LongStyle,
	})
	if err != nil {
		panic(err)
	}

	out, err := format.Format(durationformat.FromStd(90*time.Minute + 5*time.Second))
	if err != nil {
		panic(err)
	}

	fmt.Println(out)

	// Output:
	// 1 hour, 30 minutes, 5 seconds
}

// ExampleDurationFormat_FormatToParts demonstrates Intl.DurationFormat.prototype.formatToParts from ECMA-402.
func ExampleDurationFormat_FormatToParts() {
	format, err := durationformat.New("en", durationformat.Options{
		Style: durationformat.DigitalStyle,
	})
	if err != nil {
		panic(err)
	}

	parts, err := format.FormatToParts(durationformat.Duration{
		Hours:   1,
		Minutes: 2,
		Seconds: 3,
	})
	if err != nil {
		panic(err)
	}
	for _, part := range parts {
		fmt.Printf("%s=%q unit=%q\n", part.Type, part.Value, part.Unit)
	}

	// Output:
	// integer="1" unit="hour"
	// literal=":" unit=""
	// integer="02" unit="minute"
	// literal=":" unit=""
	// integer="03" unit="second"
}
