package durationformat

import (
	"encoding/json/v2"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/conformance"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/internal/testcontract"
	"github.com/agentable/go-intl/locale"
)

func TestDurationFormatConformance(t *testing.T) {
	t.Parallel()

	conformance.RunFixtures(t, ".", runDurationConformanceFixture)
}

func runDurationConformanceFixture(t testing.TB, fixture conformance.Fixture) {
	t.Helper()

	if fixture.IsSupportedLocalesOf() {
		testcontract.AssertSupportedLocalesOfFixture(t, fixture, intltest.LocaleListJSON, func(locales locale.List) (locale.List, error) {
			return SupportedLocalesOf(locales, conformanceDurationOptions(t, fixture).LocaleMatcher)
		}, func(code string) error {
			return conformanceDurationError(t, code)
		})
		return
	}
	constructorError := fixture.ErrorCode == "invalid_option"
	if fixture.ExpectedRange != nil || fixture.ExpectedRangeParts != nil || fixture.ExpectedOK != nil || fixture.ExpectedLocales != nil ||
		fixture.ErrorCode != "" && (fixture.Expected != nil || fixture.ExpectedParts != nil) ||
		constructorError && fixture.ExpectedResolved != nil {
		t.Fatalf("fixture %s: unsupported durationformat observation", fixture.ID)
	}
	format, err := New(fixture.Locale, conformanceDurationOptions(t, fixture))
	if constructorError {
		testcontract.AssertErrorCode(t, "New("+fixture.Locale+")", err, fixture.ErrorCode, func(code string) error {
			return conformanceDurationError(t, code)
		})
		return
	}
	if err != nil {
		t.Fatalf("New(%q) error = %v", fixture.Locale, err)
	}
	if fixture.ExpectedResolved != nil {
		testcontract.AssertResolvedOptionsJSON(t, format.ResolvedOptions(), fixture.ExpectedResolved)
	}
	if fixture.ErrorCode == "" && fixture.Expected == nil && fixture.ExpectedParts == nil {
		return
	}
	input := conformanceDurationInput(t, fixture)
	if fixture.ErrorCode != "" {
		operation := "Format()"
		switch fixture.Feature {
		case "", "format":
			_, err = format.Format(input)
		case "formatToParts":
			operation = "FormatToParts()"
			_, err = format.FormatToParts(input)
		default:
			t.Fatalf("unsupported durationformat feature %q", fixture.Feature)
		}
		testcontract.AssertErrorCode(t, operation, err, fixture.ErrorCode, func(code string) error {
			return testcontract.IntlErrorCode(t, "durationformat runtime", code, "invalid_value")
		})
		return
	}
	if fixture.Expected != nil {
		got, err := format.Format(input)
		if err != nil {
			t.Fatalf("Format(%v) error = %v", input, err)
		}
		if got != *fixture.Expected {
			t.Fatalf("Format(%v) = %q, want %q", input, got, *fixture.Expected)
		}
		if buf, err := format.AppendFormat([]byte("+"), input); err != nil || string(buf) != "+"+got {
			t.Fatalf("AppendFormat(%v) = %q, %v, want %q", input, buf, err, "+"+got)
		}
	}
	if fixture.ExpectedParts != nil {
		got, err := format.FormatToParts(input)
		if err != nil {
			t.Fatalf("FormatToParts(%v) error = %v", input, err)
		}
		testcontract.AssertParts(t, "FormatToParts", got, fixture.ExpectedParts, conformanceDurationPart)
	}
}

func conformanceDurationOptions(t testing.TB, fixture conformance.Fixture) Options {
	t.Helper()
	var raw map[string]any
	if err := json.Unmarshal(fixture.Options, &raw); err != nil {
		t.Fatalf("fixture %s options: %v", fixture.ID, err)
	}
	var opts Options
	for key, value := range raw {
		switch key {
		case "localeMatcher":
			opts.LocaleMatcher = intl.LocaleMatcher(value.(string))
		case "numberingSystem":
			opts.NumberingSystem = value.(string)
		case "style":
			opts.Style = Style(value.(string))
		case "years":
			opts.Years = UnitStyle(value.(string))
		case "yearsDisplay":
			opts.YearsDisplay = Display(value.(string))
		case "months":
			opts.Months = UnitStyle(value.(string))
		case "monthsDisplay":
			opts.MonthsDisplay = Display(value.(string))
		case "weeks":
			opts.Weeks = UnitStyle(value.(string))
		case "weeksDisplay":
			opts.WeeksDisplay = Display(value.(string))
		case "days":
			opts.Days = UnitStyle(value.(string))
		case "daysDisplay":
			opts.DaysDisplay = Display(value.(string))
		case "hours":
			opts.Hours = UnitStyle(value.(string))
		case "hoursDisplay":
			opts.HoursDisplay = Display(value.(string))
		case "minutes":
			opts.Minutes = UnitStyle(value.(string))
		case "minutesDisplay":
			opts.MinutesDisplay = Display(value.(string))
		case "seconds":
			opts.Seconds = UnitStyle(value.(string))
		case "secondsDisplay":
			opts.SecondsDisplay = Display(value.(string))
		case "milliseconds":
			opts.Milliseconds = UnitStyle(value.(string))
		case "millisecondsDisplay":
			opts.MillisecondsDisplay = Display(value.(string))
		case "microseconds":
			opts.Microseconds = UnitStyle(value.(string))
		case "microsecondsDisplay":
			opts.MicrosecondsDisplay = Display(value.(string))
		case "nanoseconds":
			opts.Nanoseconds = UnitStyle(value.(string))
		case "nanosecondsDisplay":
			opts.NanosecondsDisplay = Display(value.(string))
		case "fractionalDigits":
			opts.FractionalDigits = new(int(value.(float64)))
		default:
			t.Fatalf("fixture %s has unsupported option %q", fixture.ID, key)
		}
	}
	return opts
}

func conformanceDurationError(t testing.TB, code string) error {
	t.Helper()

	return testcontract.IntlErrorCode(t, "durationformat", code, "invalid_option")
}

func conformanceDurationInput(t testing.TB, fixture conformance.Fixture) Duration {
	t.Helper()
	var d Duration
	if err := json.Unmarshal(fixture.Input, &d); err != nil {
		t.Fatalf("fixture %s input: %v", fixture.ID, err)
	}
	return d
}

func conformanceDurationPart(part Part) conformance.Part {
	return conformance.Part{Type: string(part.Type), Value: part.Value, Unit: string(part.Unit)}
}
