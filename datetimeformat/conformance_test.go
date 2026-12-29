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

	var options struct {
		NumberingSystem        string             `json:"numberingSystem"`
		LocaleMatcher          intl.LocaleMatcher `json:"localeMatcher"`
		FormatMatcher          FormatMatcher      `json:"formatMatcher"`
		TimeZone               string             `json:"timeZone"`
		TimeZoneName           TimeZoneName       `json:"timeZoneName"`
		Weekday                FieldStyle         `json:"weekday"`
		Era                    FieldStyle         `json:"era"`
		Year                   NumericStyle       `json:"year"`
		Month                  MonthStyle         `json:"month"`
		Day                    NumericStyle       `json:"day"`
		DayPeriod              FieldStyle         `json:"dayPeriod"`
		Hour                   NumericStyle       `json:"hour"`
		Minute                 NumericStyle       `json:"minute"`
		Second                 NumericStyle       `json:"second"`
		HourCycle              HourCycle          `json:"hourCycle"`
		Hour12                 *bool              `json:"hour12"`
		DateStyle              Style              `json:"dateStyle"`
		TimeStyle              Style              `json:"timeStyle"`
		FractionalSecondDigits int                `json:"fractionalSecondDigits"`
	}
	if err := json.Unmarshal(fixture.Options, &options); err != nil {
		t.Fatal(err)
	}
	var calendar string
	if raw, ok := fixture.OptionFields(t)["calendar"]; ok {
		calendar = testcontract.StringOption(t, fixture.ID, "calendar", raw)
	}
	return Options{
		Calendar:               calendar,
		NumberingSystem:        options.NumberingSystem,
		LocaleMatcher:          options.LocaleMatcher,
		FormatMatcher:          options.FormatMatcher,
		TimeZone:               options.TimeZone,
		TimeZoneName:           options.TimeZoneName,
		Weekday:                options.Weekday,
		Era:                    options.Era,
		Year:                   options.Year,
		Month:                  options.Month,
		Day:                    options.Day,
		DayPeriod:              options.DayPeriod,
		Hour:                   options.Hour,
		Minute:                 options.Minute,
		Second:                 options.Second,
		HourCycle:              options.HourCycle,
		Hour12:                 options.Hour12,
		DateStyle:              options.DateStyle,
		TimeStyle:              options.TimeStyle,
		FractionalSecondDigits: options.FractionalSecondDigits,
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
