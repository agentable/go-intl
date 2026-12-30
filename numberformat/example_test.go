package numberformat_test

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/decimal"
	"github.com/agentable/go-intl/locale"
	"github.com/agentable/go-intl/numberformat"
)

// Example demonstrates Intl.NumberFormat.prototype.format with the 0.5
// rounding example from ECMA-402 §15.5.
func Example() {
	format, err := numberformat.New("en-US", numberformat.Options{
		MaximumFractionDigits: new(0),
	})
	if err != nil {
		panic(err)
	}

	fmt.Println(format.FormatFloat(0.5))

	// Output:
	// 1
}

// Example_options demonstrates the "floor" rounding-mode row from ECMA-402 §15.5.
func Example_options() {
	format, err := numberformat.New("en-US", numberformat.Options{
		MaximumFractionDigits: new(0),
		RoundingMode:          numberformat.FloorRoundingMode,
	})
	if err != nil {
		panic(err)
	}

	fmt.Println(format.FormatFloat(-1.5))

	// Output:
	// -2
}

func ExampleNew_jsonOptions() {
	for _, data := range []string{
		`{"maximumFractionDigits":0,"useGrouping":false}`,
		`{"maximumFractionDigits":0}`,
		`{"useGrouping":false}`,
		`{}`,
	} {
		var input struct {
			Max   *int                     `json:"maximumFractionDigits,omitzero"`
			Group numberformat.UseGrouping `json:"useGrouping,omitzero"`
		}
		if err := json.Unmarshal([]byte(data), &input, json.RejectUnknownMembers(true)); err != nil {
			panic(err)
		}
		format, err := numberformat.New("en-US", numberformat.Options{
			MaximumFractionDigits: input.Max,
			UseGrouping:           input.Group,
		})
		if err != nil {
			panic(err)
		}
		fmt.Println(format.FormatFloat(1234.5))
	}
	// Output:
	// 1235
	// 1,235
	// 1234.5
	// 1,234.5
}

// Build a complete replacement before switching to the new settings.
func ExampleNewForLocales_reload() {
	active, err := numberformat.New("en", numberformat.Options{})
	if err != nil {
		panic(err)
	}
	reload := func(data string) error {
		var next *struct {
			Preferences locale.List              `json:"prefs"`
			Max         *int                     `json:"maximumFractionDigits"`
			Group       numberformat.UseGrouping `json:"useGrouping"`
		}
		if err := json.Unmarshal([]byte(data), &next, json.RejectUnknownMembers(true)); err != nil {
			return err
		}
		if next == nil {
			return errors.New("expected a settings object")
		}
		f, err := numberformat.NewForLocales(next.Preferences, numberformat.Options{
			MaximumFractionDigits: next.Max, UseGrouping: next.Group,
		})
		if err != nil {
			return err
		}
		active = f
		return nil
	}
	for _, data := range []string{
		`{"maximumFractionDigits":0,"prefs":["de",null]}`,
		`{"maximumFractionDigits":-1,"prefs":["de"]}`,
		`{"maximumFractionDigits":0,"useGrouping":false,"prefs":["de"]}`,
		`null`,
		`{}`,
	} {
		err := reload(data)
		fmt.Println(err == nil, active.FormatFloat(1234.5))
	}
	// Output:
	// false 1,234.5
	// false 1,234.5
	// true 1235
	// false 1235
	// true 1,234.5
}

// ExampleNumberFormat_FormatToParts demonstrates Intl.NumberFormat.prototype.formatToParts from ECMA-402.
func ExampleNumberFormat_FormatToParts() {
	format, err := numberformat.New("en-US", numberformat.Options{})
	if err != nil {
		panic(err)
	}

	for _, part := range format.FormatToParts(decimal.Float(-1.5)) {
		fmt.Printf("%s=%q\n", part.Type, part.Value)
	}

	// Output:
	// minusSign="-"
	// integer="1"
	// decimal="."
	// fraction="5"
}

func ExampleNumberFormat_FormatRange() {
	prices, err := numberformat.New("en-US", numberformat.Options{})
	if err != nil {
		panic(err)
	}
	_, err = prices.FormatRange(decimal.Int(1), decimal.Float(math.NaN()))
	if detail, ok := errors.AsType[*intl.Error](err); ok {
		fmt.Println(detail.Name, detail.Value)
	}
	// Output: end NaN
}

func ExampleNew_roundingIncrement() {
	_, err := numberformat.New("en-US", numberformat.Options{
		RoundingIncrement: 5, MaximumSignificantDigits: 2,
	})
	fmt.Println(errors.Is(err, intl.ErrRoundingTypeConflict))
	fmt.Println(errors.Is(err, intl.ErrInvalidOption))
	// Output:
	// true
	// true
}
