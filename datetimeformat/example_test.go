package datetimeformat_test

import (
	"fmt"
	"time"

	"github.com/agentable/go-intl/datetimeformat"
)

// Example demonstrates Intl.DateTimeFormat.prototype.format from ECMA-402.
func Example() {
	format, err := datetimeformat.New("en-US", datetimeformat.Options{
		TimeZone: "UTC",
	})
	if err != nil {
		panic(err)
	}

	t := time.Date(2020, time.May, 14, 15, 4, 0, 0, time.UTC)
	fmt.Println(format.Format(t))

	// Output:
	// 5/14/2020
}

// Example_options demonstrates Intl.DateTimeFormat constructor options from ECMA-402.
func Example_options() {
	format, err := datetimeformat.New("en-US", datetimeformat.Options{
		DateStyle: datetimeformat.LongStyle,
		TimeZone:  "UTC",
	})
	if err != nil {
		panic(err)
	}

	t := time.Date(2020, time.May, 14, 15, 4, 0, 0, time.UTC)
	fmt.Println(format.Format(t))

	// Output:
	// May 14, 2020
}

// ExampleDateTimeFormat_FormatToParts demonstrates Intl.DateTimeFormat.prototype.formatToParts from ECMA-402.
func ExampleDateTimeFormat_FormatToParts() {
	format, err := datetimeformat.New("en-US", datetimeformat.Options{
		Year:     datetimeformat.NumericFieldStyle,
		Month:    datetimeformat.ShortMonthStyle,
		Day:      datetimeformat.NumericFieldStyle,
		TimeZone: "UTC",
	})
	if err != nil {
		panic(err)
	}

	t := time.Date(2020, time.May, 14, 15, 4, 0, 0, time.UTC)
	for _, part := range format.FormatToParts(t) {
		fmt.Printf("%s=%q\n", part.Type, part.Value)
	}

	// Output:
	// month="May"
	// literal=" "
	// day="14"
	// literal=", "
	// year="2020"
}

// A day-only range adds the month when its endpoints span different months.
func ExampleDateTimeFormat_FormatRange() {
	format, err := datetimeformat.New("en-US", datetimeformat.Options{
		Day:      datetimeformat.NumericFieldStyle,
		TimeZone: "UTC",
	})
	if err != nil {
		panic(err)
	}

	start := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	fmt.Println(format.FormatRange(start, end))
	for _, part := range format.FormatRangeToParts(start, end) {
		fmt.Print(part.Value)
	}
	fmt.Println()

	// Output:
	// 5/8 – 6/8
	// 5/8 – 6/8
}

// When clocks go back, format departure and arrival separately to show both
// offsets. Compute the travel time from the original instants.
func ExampleDateTimeFormat_FormatRange_repeatedHour() {
	format, err := datetimeformat.New("en-US", datetimeformat.Options{
		TimeZone:     "America/New_York",
		TimeZoneName: datetimeformat.ShortOffsetTimeZoneName,
		HourCycle:    datetimeformat.H23HourCycle,
		Hour:         datetimeformat.TwoDigitFieldStyle,
		Minute:       datetimeformat.TwoDigitFieldStyle,
	})
	if err != nil {
		panic(err)
	}

	departure := time.Date(2026, time.November, 1, 5, 30, 0, 0, time.UTC)
	arrival := departure.Add(time.Hour)
	fmt.Println(format.FormatRange(departure, arrival))
	fmt.Println(format.Format(departure), "to", format.Format(arrival))
	fmt.Println(arrival.Sub(departure))

	// Output:
	// 01:30 GMT-4
	// 01:30 GMT-4 to 01:30 GMT-5
	// 1h0m0s
}
