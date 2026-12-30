package durationformat

import (
	"encoding/json/jsontext"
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
	testcontract.AssertFormatFeature(t, "durationformat", fixture)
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
		if fixture.Feature == "formatToParts" {
			operation = "FormatToParts()"
			_, err = format.FormatToParts(input)
		} else {
			_, err = format.Format(input)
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
	var opts Options
	for key, raw := range fixture.OptionFields(t) {
		if key == "fractionalDigits" {
			// GetNumberOption converts an explicit null to zero.
			if raw.Kind() == jsontext.KindNull {
				opts.FractionalDigits = new(0)
				continue
			}
			if raw.Kind() != jsontext.KindNumber {
				t.Fatalf("fixture %s: fractionalDigits must be a number, got %s", fixture.ID, raw)
			}
			// Leave integer errors to New. GetNumberOption checks bounds before truncation.
			var digits int
			if json.Unmarshal(raw, &digits) != nil {
				var n float64
				if json.Unmarshal(raw, &n) != nil || n < 0 || n > 9 {
					t.Fatalf("fixture %s: cannot represent fractionalDigits %s as a Go option", fixture.ID, raw)
				}
				digits = int(n)
			}
			opts.FractionalDigits = &digits
			continue
		}
		value := testcontract.StringOption(t, fixture.ID, key, raw)
		switch key {
		case "localeMatcher":
			opts.LocaleMatcher = intl.LocaleMatcher(value)
		case "numberingSystem":
			opts.NumberingSystem = value
		case "style":
			opts.Style = Style(value)
		case "years":
			opts.Years = UnitStyle(value)
		case "yearsDisplay":
			opts.YearsDisplay = Display(value)
		case "months":
			opts.Months = UnitStyle(value)
		case "monthsDisplay":
			opts.MonthsDisplay = Display(value)
		case "weeks":
			opts.Weeks = UnitStyle(value)
		case "weeksDisplay":
			opts.WeeksDisplay = Display(value)
		case "days":
			opts.Days = UnitStyle(value)
		case "daysDisplay":
			opts.DaysDisplay = Display(value)
		case "hours":
			opts.Hours = UnitStyle(value)
		case "hoursDisplay":
			opts.HoursDisplay = Display(value)
		case "minutes":
			opts.Minutes = UnitStyle(value)
		case "minutesDisplay":
			opts.MinutesDisplay = Display(value)
		case "seconds":
			opts.Seconds = UnitStyle(value)
		case "secondsDisplay":
			opts.SecondsDisplay = Display(value)
		case "milliseconds":
			opts.Milliseconds = UnitStyle(value)
		case "millisecondsDisplay":
			opts.MillisecondsDisplay = Display(value)
		case "microseconds":
			opts.Microseconds = UnitStyle(value)
		case "microsecondsDisplay":
			opts.MicrosecondsDisplay = Display(value)
		case "nanoseconds":
			opts.Nanoseconds = UnitStyle(value)
		case "nanosecondsDisplay":
			opts.NanosecondsDisplay = Display(value)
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
	if fixture.Input.Kind() != jsontext.KindBeginObject {
		t.Fatalf("fixture %s input must be an object", fixture.ID)
	}
	var d Duration
	if err := json.Unmarshal(fixture.Input, &d, json.RejectUnknownMembers(true)); err != nil {
		t.Fatalf("fixture %s input: %v", fixture.ID, err)
	}
	return d
}

func conformanceDurationPart(part Part) conformance.Part {
	return conformance.Part{Type: string(part.Type), Value: part.Value, Unit: string(part.Unit)}
}
