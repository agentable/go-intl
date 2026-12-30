package pluralrules

import (
	"encoding/json/jsontext"
	"testing"

	"github.com/agentable/go-intl/internal/conformance"
	"github.com/agentable/go-intl/internal/testcontract"
)

func TestPluralConformanceObservations(t *testing.T) {
	t.Parallel()

	resolved := jsontext.Value(`{"locale":"en","type":"cardinal","notation":"standard","minimumIntegerDigits":1,"minimumFractionDigits":0,"maximumFractionDigits":3,"pluralCategories":["one","other"],"roundingIncrement":1,"roundingMode":"halfExpand","roundingPriority":"auto","trailingZeroDisplay":"auto"}`)
	tests := []struct {
		name    string
		fixture conformance.Fixture
		failure string
	}{
		{"empty type", conformance.Fixture{Options: jsontext.Value(`{"type":""}`), Expected: new("one")}, "options.type"},
		{"null rounding mode", conformance.Fixture{Options: jsontext.Value(`{"roundingMode":null}`), Expected: new("one")}, "options.roundingMode"},
		{"null value", conformance.Fixture{Locale: "ar", Input: jsontext.Value(`null`), Expected: new("zero")}, ""},
		{"null start", conformance.Fixture{Locale: "ar", Feature: "selectRange", Input: jsontext.Value(`{"start":null,"end":1}`), Expected: new("zero")}, ""},
		{"missing start", conformance.Fixture{Feature: "selectRange", Input: jsontext.Value(`{"end":1}`), Expected: new("one")}, "input.start is missing"},

		{"integer digits zero", conformance.Fixture{Options: jsontext.Value(`{"minimumIntegerDigits":0}`), Expected: new("one")}, "fixture observation: options.minimumIntegerDigits"},
		{"integer digits null", conformance.Fixture{Options: jsontext.Value(`{"minimumIntegerDigits":null}`), Expected: new("one")}, "fixture observation: options.minimumIntegerDigits"},
		{"null fraction limit", conformance.Fixture{Options: jsontext.Value(`{"maximumFractionDigits":null}`), Expected: new("one")}, "options.maximumFractionDigits"},
		{"integer and fraction digits", conformance.Fixture{Options: jsontext.Value(`{"minimumIntegerDigits":1,"maximumFractionDigits":0}`), Expected: new("one")}, ""},
		{"significant digits zero", conformance.Fixture{Options: jsontext.Value(`{"maximumSignificantDigits":0}`), Expected: new("one")}, "options.maximumSignificantDigits"},
		{"zero increment with error", conformance.Fixture{Options: jsontext.Value(`{"type":"bad","roundingIncrement":0}`), ErrorCode: "invalid_option"}, "options.roundingIncrement"},
		{"constructor error and text", conformance.Fixture{Options: jsontext.Value(`{"type":"bad"}`), ErrorCode: "invalid_option", Expected: new("IMPOSSIBLE")}, "unsupported pluralrules observation"},
		{"constructor error and resolved", conformance.Fixture{Options: jsontext.Value(`{"type":"bad"}`), ErrorCode: "invalid_option", ExpectedResolved: resolved}, "unsupported pluralrules observation"},
		{"method error and category", conformance.Fixture{Feature: "selectRange", Input: jsontext.Value(`{"start":"NaN","end":1}`), ErrorCode: "invalid_value", Expected: new("IMPOSSIBLE")}, "unsupported pluralrules observation"},
		{"unknown operation and constructor error", conformance.Fixture{Feature: "unknown", Options: jsontext.Value(`{"type":"bad"}`), ErrorCode: "invalid_option"}, "unsupported pluralrules feature"},
		{"unknown operation and resolved", conformance.Fixture{Feature: "unknown", ExpectedResolved: resolved}, "unsupported pluralrules feature"},
		{"resolved only", conformance.Fixture{Input: jsontext.Value(`null`), ExpectedResolved: resolved}, ""},
		{"category and resolved", conformance.Fixture{Expected: new("one"), ExpectedResolved: resolved}, ""},
		{"wrong resolved", conformance.Fixture{Expected: new("one"), ExpectedResolved: jsontext.Value(`{"locale":"wrong"}`)}, "ResolvedOptions"},
		{"missing resolved", conformance.Fixture{Expected: new("one"), ExpectedResolved: jsontext.Value(`{}`)}, "ResolvedOptions"},
		{"extra resolved", conformance.Fixture{Expected: new("one"), ExpectedResolved: jsontext.Value(`{"locale":"en","type":"cardinal","notation":"standard","minimumIntegerDigits":1,"minimumFractionDigits":0,"maximumFractionDigits":3,"pluralCategories":["one","other"],"roundingIncrement":1,"roundingMode":"halfExpand","roundingPriority":"auto","trailingZeroDisplay":"auto","extra":true}`)}, "ResolvedOptions"},
		{"range missing end", conformance.Fixture{Feature: "selectRange", Input: jsontext.Value(`{"start":1}`), ErrorCode: "invalid_value"}, "fixture observation: input.end is missing"},
		{"range boolean start", conformance.Fixture{Feature: "selectRange", Input: jsontext.Value(`{"start":false,"end":2}`), ErrorCode: "invalid_value"}, "fixture observation: input.start must be a number or numeric string, got bool"},
		{"range array", conformance.Fixture{Feature: "selectRange", Input: jsontext.Value(`[1,2]`), ErrorCode: "invalid_value"}, "fixture observation: input must be an object"},
		{"range invalid decimal after NaN", conformance.Fixture{Feature: "selectRange", Input: jsontext.Value(`{"start":"NaN","end":"bad"}`), ErrorCode: "invalid_value"}, "fixture observation: input.end"},
		{"range valid but expects error", conformance.Fixture{Feature: "selectRange", Input: jsontext.Value(`{"start":1,"end":2}`), ErrorCode: "invalid_value"}, "SelectRange() error"},
		{"range start NaN", conformance.Fixture{Feature: "selectRange", Input: jsontext.Value(`{"start":"NaN","end":1}`), ErrorCode: "invalid_value"}, ""},
		{"range end NaN", conformance.Fixture{Feature: "selectRange", Input: jsontext.Value(`{"start":1,"end":"NaN"}`), ErrorCode: "invalid_value"}, ""},
		{"range start infinity", conformance.Fixture{Feature: "selectRange", Input: jsontext.Value(`{"start":"Infinity","end":1}`), Expected: new("other")}, ""},
		{"range end infinity", conformance.Fixture{Feature: "selectRange", Input: jsontext.Value(`{"start":1,"end":"-Infinity"}`), Expected: new("other")}, ""},
		{"range error and resolved", conformance.Fixture{Feature: "selectRange", Input: jsontext.Value(`{"start":"NaN","end":1}`), ErrorCode: "invalid_value", ExpectedResolved: resolved}, ""},
		{"range error and wrong resolved", conformance.Fixture{Feature: "selectRange", Input: jsontext.Value(`{"start":"NaN","end":1}`), ErrorCode: "invalid_value", ExpectedResolved: jsontext.Value(`{"locale":"wrong"}`)}, "ResolvedOptions"},
		{"select has no error lane", conformance.Fixture{Feature: "select", Input: jsontext.Value(`"NaN"`), ErrorCode: "invalid_value"}, "unsupported pluralrules runtime feature"},
		{"unsupported parts", conformance.Fixture{Expected: new("one"), ExpectedParts: []conformance.Part{}}, "unsupported pluralrules observation"},
		{"unsupported range parts", conformance.Fixture{Expected: new("one"), ExpectedRangeParts: []conformance.RangePart{}}, "unsupported pluralrules observation"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := tc.fixture
			f.ID, f.Source = "observation", "manual:adapter"
			if f.Locale == "" {
				f.Locale = "en"
			}
			if f.Options == nil {
				f.Options = jsontext.Value(`{}`)
			}
			if f.Input == nil {
				f.Input = jsontext.Value(`1`)
			}
			testcontract.AssertFixture(t, "pluralrules", f, runPluralConformanceFixture, tc.failure)
		})
	}
}
