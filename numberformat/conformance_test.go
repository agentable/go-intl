package numberformat

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"testing"

	intl "github.com/agentable/go-intl"
	pubdecimal "github.com/agentable/go-intl/decimal"
	"github.com/agentable/go-intl/internal/conformance"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/internal/testcontract"
	"github.com/agentable/go-intl/locale"
)

func TestUnifiedConformanceFixtures(t *testing.T) {
	t.Parallel()

	conformance.RunFixtures(t, ".", runNumberConformanceFixture)
}

func runNumberConformanceFixture(t testing.TB, fixture conformance.Fixture) {
	t.Helper()

	hasSingle := fixture.Expected != nil || fixture.ExpectedParts != nil
	hasRange := fixture.ExpectedRange != nil || fixture.ExpectedRangeParts != nil
	if hasRange {
		if fixture.Feature != "" && fixture.Feature != "formatRange" && fixture.Feature != "formatRangeToParts" {
			t.Fatalf("fixture %s: unsupported numberformat feature %q", fixture.ID, fixture.Feature)
		}
	} else {
		testcontract.AssertFormatFeature(t, "numberformat", fixture)
	}
	if fixture.ExpectedOK != nil || fixture.ExpectedLocales != nil || hasSingle && hasRange ||
		fixture.ErrorCode != "" && (hasSingle || hasRange || fixture.ExpectedResolved != nil) {
		t.Fatalf("fixture %s: unsupported numberformat observation", fixture.ID)
	}

	loc := intltest.Locale(t, fixture.Locale)
	format, err := NewForLocales(locale.List{loc}, conformanceNumberOptions(t, fixture))
	if testcontract.AssertErrorCode(t, "NewForLocales()", err, fixture.ErrorCode, func(code string) error {
		return conformanceNumberError(t, code)
	}) {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if fixture.ExpectedResolved != nil {
		testcontract.AssertResolvedOptionsJSON(t, format.ResolvedOptions(), fixture.ExpectedResolved)
	}
	if hasRange {
		rangeInput := conformanceNumberRangeInput(t, fixture)
		if fixture.ExpectedRange != nil {
			got, err := format.FormatRange(rangeInput.Start, rangeInput.End)
			if err != nil {
				t.Fatalf("FormatRange() error = %v", err)
			}
			testcontract.AssertExpectedRange(t, "FormatRange", got, fixture.ExpectedRange)
		}
		if fixture.ExpectedRangeParts != nil {
			parts, err := format.FormatRangeToParts(rangeInput.Start, rangeInput.End)
			if err != nil {
				t.Fatalf("FormatRangeToParts() error = %v", err)
			}
			testcontract.AssertRangeParts(t, "FormatRangeToParts", parts, fixture.ExpectedRangeParts, conformanceNumberRangePart)
		}
		return
	}
	if !hasSingle {
		return
	}
	input := conformanceNumberInput(t, fixture.Input)
	if fixture.Expected != nil {
		if got := format.Format(input); got != *fixture.Expected {
			t.Fatalf("Format() = %q, want %q", got, *fixture.Expected)
		}
	}
	if fixture.ExpectedParts != nil {
		parts := format.FormatToParts(input)
		testcontract.AssertParts(t, "FormatToParts", parts, fixture.ExpectedParts, conformanceNumberPart)
	}
}

func conformanceNumberPart(part Part) conformance.Part {
	return conformance.Part{Type: string(part.Type), Value: part.Value}
}

func conformanceNumberRangePart(part RangePart) conformance.RangePart {
	return conformance.RangePart{Type: string(part.Type), Value: part.Value, Source: string(part.Source)}
}

func conformanceNumberError(t testing.TB, code string) error {
	t.Helper()

	return testcontract.IntlErrorCode(t, "numberformat", code, "invalid_option")
}

type conformanceNumberRange struct {
	Start pubdecimal.Value
	End   pubdecimal.Value
}

func TestConformanceNumberNull(t *testing.T) {
	t.Parallel()
	r := conformanceNumberRangeInput(t, conformance.Fixture{Input: jsontext.Value(`{"start":null,"end":"NaN"}`)})
	if r.Start.String() != "0" || r.End.String() != "NaN" || conformanceNumberInput(t, jsontext.Value("null")).String() != "0" {
		t.Errorf("null must coerce to zero, got %s to %s", r.Start, r.End)
	}
}

func conformanceNumberRangeInput(t testing.TB, fixture conformance.Fixture) conformanceNumberRange {
	t.Helper()

	var input struct {
		Start jsontext.Value `json:"start"`
		End   jsontext.Value `json:"end"`
	}
	if err := json.Unmarshal(fixture.Input, &input); err != nil {
		t.Fatal(err)
	}
	return conformanceNumberRange{
		Start: conformanceNumberInput(t, input.Start),
		End:   conformanceNumberInput(t, input.End),
	}
}

func conformanceNumberInput(t testing.TB, raw jsontext.Value) pubdecimal.Value {
	t.Helper()

	raw = bytes.TrimSpace(raw)
	if bytes.Equal(raw, []byte("null")) {
		return pubdecimal.Int(0)
	}
	if len(raw) > 0 && raw[0] == '"' {
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			t.Fatal(err)
		}
		input, err := pubdecimal.Parse(value)
		if err != nil {
			t.Fatal(err)
		}
		return input
	}
	var value float64
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("number input %s: %v", raw, err)
	}
	return pubdecimal.Float(value)
}

func conformanceNumberOptions(t testing.TB, fixture conformance.Fixture) Options {
	t.Helper()
	fields := fixture.OptionFields(t)
	str := testcontract.StringOptions(t, fixture.ID, fields)
	digits := fixture.DigitOptions(t, fields)
	return Options{
		Style:                    Style(str("style")),
		Currency:                 str("currency"),
		CurrencyDisplay:          CurrencyDisplay(str("currencyDisplay")),
		CurrencySign:             CurrencySign(str("currencySign")),
		Unit:                     str("unit"),
		UnitDisplay:              UnitDisplay(str("unitDisplay")),
		MinimumIntegerDigits:     digits.MinimumIntegerDigits,
		MinimumFractionDigits:    digits.MinimumFractionDigits,
		MaximumFractionDigits:    digits.MaximumFractionDigits,
		MinimumSignificantDigits: digits.MinimumSignificantDigits,
		MaximumSignificantDigits: digits.MaximumSignificantDigits,
		RoundingIncrement:        digits.RoundingIncrement,
		RoundingPriority:         RoundingPriority(str("roundingPriority")),
		RoundingMode:             RoundingMode(str("roundingMode")),
		TrailingZeroDisplay:      TrailingZeroDisplay(str("trailingZeroDisplay")),
		Notation:                 Notation(str("notation")),
		CompactDisplay:           CompactDisplay(str("compactDisplay")),
		UseGrouping:              conformanceUseGroupingOption(t, fields["useGrouping"]),
		SignDisplay:              SignDisplay(str("signDisplay")),
		LocaleMatcher:            intl.LocaleMatcher(str("localeMatcher")),
		NumberingSystem:          str("numberingSystem"),
	}
}

func conformanceUseGroupingOption(t testing.TB, raw jsontext.Value) UseGrouping {
	t.Helper()

	switch raw.Kind() {
	case jsontext.KindInvalid:
		return ""
	case jsontext.KindTrue:
		return UseGroupingAlways
	case jsontext.KindFalse, jsontext.KindNull:
		return UseGroupingFalse
	case jsontext.KindString:
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			t.Fatal(err)
		}
		switch value {
		case "true", "false":
			// Legacy strings select the notation's default grouping.
			return ""
		case "":
			return UseGroupingFalse
		}
		return UseGrouping(value)
	default:
		t.Fatalf("useGrouping option must be a string, boolean or null, got %s", raw)
		return ""
	}
}
