package pluralrules

import (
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

	conformance.RunFixtures(t, ".", runPluralConformanceFixture)
}

func runPluralConformanceFixture(t testing.TB, fixture conformance.Fixture) {
	t.Helper()

	switch fixture.Feature {
	case "", "select", "selectRange":
	default:
		t.Fatalf("fixture %s: unsupported pluralrules feature %q", fixture.ID, fixture.Feature)
	}
	if fixture.ExpectedParts != nil || fixture.ExpectedRange != nil || fixture.ExpectedRangeParts != nil || fixture.ExpectedOK != nil || fixture.ExpectedLocales != nil ||
		fixture.ErrorCode != "" && fixture.Expected != nil ||
		fixture.ErrorCode == "invalid_option" && fixture.ExpectedResolved != nil {
		t.Fatalf("fixture %s: unsupported pluralrules observation", fixture.ID)
	}
	rules, err := NewForLocales(locale.List{intltest.Locale(t, fixture.Locale)}, conformancePluralOptions(t, fixture))
	if fixture.ErrorCode == "invalid_option" {
		testcontract.AssertErrorCode(t, "NewForLocales()", err, fixture.ErrorCode, func(code string) error {
			return conformancePluralError(t, code)
		})
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if fixture.ExpectedResolved != nil {
		testcontract.AssertResolvedOptionsJSON(t, rules.ResolvedOptions(), fixture.ExpectedResolved)
	}
	if fixture.ErrorCode == "" && fixture.Expected == nil {
		return
	}
	var input any
	if err := json.Unmarshal(fixture.Input, &input); err != nil {
		t.Fatalf("fixture %s: input: %v", fixture.ID, err)
	}
	var got Category
	if fixture.Feature == "selectRange" {
		values, ok := input.(map[string]any)
		if !ok {
			t.Fatalf("fixture %s: input must be an object, got %T", fixture.ID, input)
		}
		endpoint := func(key string) pubdecimal.Value {
			t.Helper()
			v, ok := values[key]
			if !ok {
				t.Fatalf("fixture %s: input.%s is missing", fixture.ID, key)
			}
			return decimalFixtureValue(t, fixture.ID, "input."+key, v)
		}
		start, end := endpoint("start"), endpoint("end")
		got, err = rules.SelectRange(start, end)
		if testcontract.AssertErrorCode(t, "SelectRange()", err, fixture.ErrorCode, func(code string) error {
			return testcontract.IntlErrorCode(t, "pluralrules runtime", code, "invalid_value")
		}) {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
	} else {
		if fixture.ErrorCode != "" {
			t.Fatalf("unsupported pluralrules runtime feature %q", fixture.Feature)
		}
		got = rules.Select(decimalFixtureValue(t, fixture.ID, "input", input))
	}
	want := fixture.RequiredExpected(t)
	if got.String() != want {
		t.Fatalf("Select(%v) = %q, want %q", input, got.String(), want)
	}
}

func conformancePluralError(t testing.TB, code string) error {
	t.Helper()

	return testcontract.IntlErrorCode(t, "pluralrules", code, "invalid_option")
}

func decimalFixtureValue(t testing.TB, id, field string, value any) pubdecimal.Value {
	t.Helper()

	switch value := value.(type) {
	case nil:
		return pubdecimal.Int(0)
	case float64:
		return pubdecimal.Float(value)
	case string:
		v, err := pubdecimal.Parse(value)
		if err != nil {
			t.Fatalf("fixture %s: %s: %v", id, field, err)
		}
		return v
	default:
		t.Fatalf("fixture %s: %s must be a number or numeric string, got %T", id, field, value)
	}
	return pubdecimal.Value{}
}

func conformancePluralOptions(t testing.TB, fixture conformance.Fixture) Options {
	t.Helper()
	fields := fixture.OptionFields(t)
	str := testcontract.StringOptions(t, fixture.ID, fields)
	digits := fixture.DigitOptions(t, fields)
	return Options{
		LocaleMatcher:            intl.LocaleMatcher(str("localeMatcher")),
		Type:                     Type(str("type")),
		MinimumIntegerDigits:     digits.MinimumIntegerDigits,
		MinimumFractionDigits:    digits.MinimumFractionDigits,
		MaximumFractionDigits:    digits.MaximumFractionDigits,
		MinimumSignificantDigits: digits.MinimumSignificantDigits,
		MaximumSignificantDigits: digits.MaximumSignificantDigits,
		RoundingIncrement:        digits.RoundingIncrement,
		RoundingMode:             RoundingMode(str("roundingMode")),
		RoundingPriority:         RoundingPriority(str("roundingPriority")),
		TrailingZeroDisplay:      TrailingZeroDisplay(str("trailingZeroDisplay")),
		Notation:                 Notation(str("notation")),
		CompactDisplay:           CompactDisplay(str("compactDisplay")),
	}
}
