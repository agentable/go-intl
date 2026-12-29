package listformat

import (
	"encoding/json/jsontext"
	"testing"

	"github.com/agentable/go-intl/internal/conformance"
	"github.com/agentable/go-intl/internal/testcontract"
)

func TestListConformanceObservations(t *testing.T) {
	t.Parallel()

	parts := []conformance.Part{
		{Type: "element", Value: "A"},
		{Type: "literal", Value: " and "},
		{Type: "element", Value: "B"},
	}
	tests := []struct {
		name    string
		fixture conformance.Fixture
		failure string
	}{
		{"invalid constructor feature", conformance.Fixture{Feature: "select", Options: jsontext.Value(`{"style":"bad"}`), ErrorCode: "invalid_option"}, "unsupported listformat feature"},
		{"resolved only", conformance.Fixture{Input: jsontext.Value(`null`), ExpectedResolved: jsontext.Value(`{"locale":"en","type":"conjunction","style":"long"}`)}, ""},
		{"wrong resolved", conformance.Fixture{ExpectedResolved: jsontext.Value(`{"locale":"wrong","type":"conjunction","style":"long"}`)}, "ResolvedOptions"},
		{"missing resolved field", conformance.Fixture{ExpectedResolved: jsontext.Value(`{"locale":"en","style":"long"}`)}, "ResolvedOptions"},
		{"extra resolved field", conformance.Fixture{ExpectedResolved: jsontext.Value(`{"locale":"en","type":"conjunction","style":"long","extra":true}`)}, "ResolvedOptions"},
		{"text and wrong resolved", conformance.Fixture{Expected: new("A and B"), ExpectedResolved: jsontext.Value(`{"locale":"wrong"}`)}, "ResolvedOptions"},
		{"unsupported range", conformance.Fixture{ExpectedRange: new("wrong")}, "unsupported listformat observation"},
		{"unsupported range parts", conformance.Fixture{ExpectedRangeParts: []conformance.RangePart{}}, "unsupported listformat observation"},
		{"parts only", conformance.Fixture{ExpectedParts: parts}, ""},
		{"empty parts only", conformance.Fixture{Input: jsontext.Value(`[]`), ExpectedParts: []conformance.Part{}}, ""},
		{"text and parts", conformance.Fixture{Expected: new("A and B"), ExpectedParts: parts}, ""},
		{"empty text and parts", conformance.Fixture{Input: jsontext.Value(`[]`), Expected: new(""), ExpectedParts: []conformance.Part{}}, ""},
		{"null list", conformance.Fixture{Input: jsontext.Value(`null`), Expected: new("")}, "fixture observation: input must be an array"},
		{"null element", conformance.Fixture{Input: jsontext.Value(`[null]`), ExpectedParts: []conformance.Part{{Type: "element", Value: ""}}}, "fixture observation: input[0] must be a string"},
		{"null last element", conformance.Fixture{Input: jsontext.Value(`["A",null]`), Expected: new("A and ")}, "fixture observation: input[1] must be a string"},
		{"empty last element", conformance.Fixture{Input: jsontext.Value(`["A",""]`), Expected: new("A and ")}, ""},
		{"wrong text", conformance.Fixture{Expected: new("wrong"), ExpectedParts: parts}, "Format("},
		{"wrong element", conformance.Fixture{Expected: new("A and B"), ExpectedParts: []conformance.Part{{Type: "element", Value: "wrong"}}}, "FormatToParts"},
		{"wrong literal", conformance.Fixture{Expected: new("A and B"), ExpectedParts: []conformance.Part{{Type: "literal", Value: "A and B"}}}, "FormatToParts"},
		{"empty expected parts", conformance.Fixture{Expected: new("A and B"), ExpectedParts: []conformance.Part{}}, "FormatToParts"},
		{"empty style", conformance.Fixture{Options: jsontext.Value(`{"style":""}`), Expected: new("A and B")}, "fixture observation: options.style"},
		{"unknown option", conformance.Fixture{Options: jsontext.Value(`{"styles":"short"}`), Expected: new("A and B")}, "fixture observation: unknown option"},
		{"null style", conformance.Fixture{Options: jsontext.Value(`{"style":null}`), Expected: new("A and B")}, "fixture observation: options.style"},
		{"empty list type", conformance.Fixture{Options: jsontext.Value(`{"type":""}`), Expected: new("A and B")}, "fixture observation: options.type"},
		{"empty matcher", conformance.Fixture{Options: jsontext.Value(`{"localeMatcher":""}`), Expected: new("A and B")}, "fixture observation: options.localeMatcher"},
		{"empty option cannot prove constructor error", conformance.Fixture{Options: jsontext.Value(`{"style":""}`), ErrorCode: "invalid_option"}, "fixture observation: options.style"},
		{"constructor error and text", conformance.Fixture{Options: jsontext.Value(`{"style":"invalid"}`), ErrorCode: "invalid_option", Expected: new("IMPOSSIBLE")}, "unsupported listformat observation"},
		{"constructor error and resolved", conformance.Fixture{Options: jsontext.Value(`{"style":"invalid"}`), ErrorCode: "invalid_option", ExpectedResolved: jsontext.Value(`{}`)}, "unsupported listformat observation"},
		{"static and instance text", conformance.Fixture{Feature: "supportedLocalesOf", Input: jsontext.Value(`["en"]`), ExpectedLocales: []string{"en"}, Expected: new("IMPOSSIBLE")}, "unsupported supportedLocalesOf observation"},
		{"static error and locales", conformance.Fixture{Feature: "supportedLocalesOf", Options: jsontext.Value(`{"localeMatcher":"bad"}`), Input: jsontext.Value(`["en"]`), ErrorCode: "invalid_option", ExpectedLocales: []string{}}, "unsupported supportedLocalesOf observation"},
		{"static ignores instance options", conformance.Fixture{Feature: "supportedLocalesOf", Options: jsontext.Value(`{"style":"invalid"}`), Input: jsontext.Value(`["en"]`), ExpectedLocales: []string{"en"}}, ""},
		{"static ignores empty style", conformance.Fixture{Feature: "supportedLocalesOf", Options: jsontext.Value(`{"style":""}`), Input: jsontext.Value(`["en"]`), ExpectedLocales: []string{"en"}}, ""},
		{"static null matcher", conformance.Fixture{Feature: "supportedLocalesOf", Options: jsontext.Value(`{"localeMatcher":null}`), Input: jsontext.Value(`["en"]`), ExpectedLocales: []string{"en"}}, "fixture observation: options.localeMatcher"},
		{"static error only", conformance.Fixture{Feature: "supportedLocalesOf", Options: jsontext.Value(`{"localeMatcher":"bad"}`), Input: jsontext.Value(`["en"]`), ErrorCode: "invalid_option"}, ""},
		{"supported empty", conformance.Fixture{Feature: "supportedLocalesOf", Input: jsontext.Value(`[]`), ExpectedLocales: []string{}}, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			f := tc.fixture
			f.ID = "observation"
			f.Source = "manual:adapter"
			f.Locale = "en"
			if f.Options == nil {
				f.Options = jsontext.Value(`{}`)
			}
			if f.Input == nil {
				f.Input = jsontext.Value(`["A","B"]`)
			}
			testcontract.AssertFixture(t, "listformat", f, runListConformanceFixture, tc.failure)
		})
	}
}
