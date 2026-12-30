package datetimeformat

import (
	"encoding/json/v2"
	"testing"
	"time"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/conformance"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/internal/testcontract"
	"github.com/agentable/go-intl/locale"
)

func TestUnifiedConformanceFixtures(t *testing.T) {
	t.Parallel()

	conformance.RunFixtures(t, ".", runDateTimeConformanceFixture)
}

func runDateTimeConformanceFixture(t testing.TB, fixture conformance.Fixture) {
	t.Helper()

	hasSingle := fixture.Expected != nil || fixture.ExpectedParts != nil
	hasRange := fixture.ExpectedRange != nil || fixture.ExpectedRangeParts != nil
	if fixture.ExpectedOK != nil || fixture.ExpectedLocales != nil || hasSingle && hasRange ||
		fixture.ErrorCode != "" && (hasSingle || hasRange || fixture.ExpectedResolved != nil) {
		t.Fatalf("fixture %s: unsupported datetimeformat observation", fixture.ID)
	}

	loc := intltest.Locale(t, fixture.Locale)
	format, err := NewForLocales(locale.List{loc}, conformanceDateTimeOptions(t, fixture))
	if testcontract.AssertErrorCode(t, "NewForLocales()", err, fixture.ErrorCode, func(code string) error {
		return conformanceDateTimeError(t, code)
	}) {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if fixture.ExpectedResolved != nil {
		testcontract.AssertResolvedOptionsJSON(t, format.ResolvedOptions(), fixture.ExpectedResolved)
	}
	if fixture.ExpectedRange != nil || fixture.ExpectedRangeParts != nil {
		start, end := conformanceDateTimeRangeInput(t, fixture)
		if fixture.ExpectedRange != nil {
			got := format.FormatRange(start, end)
			testcontract.AssertExpectedRange(t, "FormatRange", got, fixture.ExpectedRange)
		}
		if fixture.ExpectedRangeParts != nil {
			parts := format.FormatRangeToParts(start, end)
			testcontract.AssertRangeParts(t, "FormatRangeToParts", parts, fixture.ExpectedRangeParts, conformanceDateTimeRangePart)
		}
		return
	}
	if fixture.Expected == nil && fixture.ExpectedParts == nil {
		return
	}
	input := conformanceDateTimeInput(t, fixture)
	if fixture.Expected != nil {
		if got := format.Format(input); got != *fixture.Expected {
			t.Fatalf("Format(%v) = %q, want %q", input, got, *fixture.Expected)
		}
	}
	if fixture.ExpectedParts != nil {
		parts := format.FormatToParts(input)
		testcontract.AssertParts(t, "FormatToParts", parts, fixture.ExpectedParts, conformanceDateTimePart)
	}
}

func conformanceDateTimeError(t testing.TB, code string) error {
	t.Helper()

	return testcontract.IntlErrorCode(t, "datetimeformat", code, "invalid_option", "unsupported_option")
}

func conformanceDateTimePart(part Part) conformance.Part {
	return conformance.Part{Type: string(part.Type), Value: part.Value}
}

func conformanceDateTimeRangePart(part RangePart) conformance.RangePart {
	return conformance.RangePart{Type: string(part.Type), Value: part.Value, Source: string(part.Source)}
}

func conformanceDateTimeOptions(t testing.TB, fixture conformance.Fixture) Options {
	t.Helper()
	fields := fixture.OptionFields(t)
	str := testcontract.StringOptions(t, fixture.ID, fields)
	var precision int
	if raw, ok := fields["fractionalSecondDigits"]; ok && (json.Unmarshal(raw, &precision) != nil || precision == 0) {
		t.Fatalf("fixture %s: options.fractionalSecondDigits must be a nonzero integer, got %s", fixture.ID, raw)
	}
	return Options{
		Calendar:               str("calendar"),
		NumberingSystem:        str("numberingSystem"),
		LocaleMatcher:          intl.LocaleMatcher(str("localeMatcher")),
		FormatMatcher:          FormatMatcher(str("formatMatcher")),
		TimeZone:               str("timeZone"),
		TimeZoneName:           TimeZoneName(str("timeZoneName")),
		Weekday:                FieldStyle(str("weekday")),
		Era:                    FieldStyle(str("era")),
		Year:                   NumericStyle(str("year")),
		Month:                  MonthStyle(str("month")),
		Day:                    NumericStyle(str("day")),
		DayPeriod:              FieldStyle(str("dayPeriod")),
		Hour:                   NumericStyle(str("hour")),
		Minute:                 NumericStyle(str("minute")),
		Second:                 NumericStyle(str("second")),
		HourCycle:              HourCycle(str("hourCycle")),
		Hour12:                 testcontract.BoolOption(t, fixture.ID, "hour12", fields["hour12"]),
		DateStyle:              Style(str("dateStyle")),
		TimeStyle:              Style(str("timeStyle")),
		FractionalSecondDigits: precision,
	}
}

func conformanceDateTimeInput(t testing.TB, fixture conformance.Fixture) time.Time {
	t.Helper()

	var input string
	if err := json.Unmarshal(fixture.Input, &input); err != nil {
		t.Fatal(err)
	}
	return parseConformanceTime(t, input)
}

func conformanceDateTimeRangeInput(t testing.TB, fixture conformance.Fixture) (time.Time, time.Time) {
	t.Helper()

	var input struct {
		Start string `json:"start"`
		End   string `json:"end"`
	}
	if err := json.Unmarshal(fixture.Input, &input); err != nil {
		t.Fatal(err)
	}
	return parseConformanceTime(t, input.Start), parseConformanceTime(t, input.End)
}

func parseConformanceTime(t testing.TB, value string) time.Time {
	t.Helper()

	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}
