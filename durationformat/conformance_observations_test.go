package durationformat

import (
	"encoding/json/jsontext"
	"strings"
	"testing"

	"github.com/agentable/go-intl/internal/conformance"
	"github.com/agentable/go-intl/internal/testcontract"
)

func TestDurationConformanceObservations(t *testing.T) {
	t.Parallel()

	resolved := jsontext.Value(`{"locale":"en","numberingSystem":"latn","style":"long","years":"long","yearsDisplay":"auto","months":"long","monthsDisplay":"auto","weeks":"long","weeksDisplay":"auto","days":"long","daysDisplay":"auto","hours":"long","hoursDisplay":"auto","minutes":"long","minutesDisplay":"auto","seconds":"long","secondsDisplay":"auto","milliseconds":"long","millisecondsDisplay":"auto","microseconds":"long","microsecondsDisplay":"auto","nanoseconds":"long","nanosecondsDisplay":"auto"}`)
	parts := []conformance.Part{{Type: "integer", Value: "1", Unit: "second"}, {Type: "literal", Value: " ", Unit: "second"}, {Type: "unit", Value: "second", Unit: "second"}}
	mixedSign := jsontext.Value(`{"seconds":1,"minutes":-1}`)
	tests := []struct {
		name    string
		fixture conformance.Fixture
		failure string
	}{
		{"constructor error and text", conformance.Fixture{Options: jsontext.Value(`{"style":"bad"}`), ErrorCode: "invalid_option", Expected: new("IMPOSSIBLE")}, "unsupported durationformat observation"},
		{"constructor error and resolved", conformance.Fixture{Options: jsontext.Value(`{"style":"bad"}`), ErrorCode: "invalid_option", ExpectedResolved: jsontext.Value(`{}`)}, "unsupported durationformat observation"},
		{"format error and text", conformance.Fixture{Feature: "format", Input: mixedSign, ErrorCode: "invalid_value", Expected: new("IMPOSSIBLE")}, "unsupported durationformat observation"},
		{"parts error and parts", conformance.Fixture{Feature: "formatToParts", Input: mixedSign, ErrorCode: "invalid_value", ExpectedParts: []conformance.Part{}}, "unsupported durationformat observation"},
		{"format error and resolved", conformance.Fixture{Feature: "format", Input: mixedSign, ErrorCode: "invalid_value", ExpectedResolved: resolved}, ""},
		{"parts error and resolved", conformance.Fixture{Feature: "formatToParts", Input: mixedSign, ErrorCode: "invalid_value", ExpectedResolved: resolved}, ""},
		{"format error and wrong resolved", conformance.Fixture{Feature: "format", Input: mixedSign, ErrorCode: "invalid_value", ExpectedResolved: jsontext.Value(`{"locale":"wrong"}`)}, "ResolvedOptions"},
		{"invalid constructor feature", conformance.Fixture{Feature: "select", Options: jsontext.Value(`{"style":"bad"}`), ErrorCode: "invalid_option"}, "unsupported durationformat feature"},
		{"resolved only", conformance.Fixture{Input: jsontext.Value(`"not a duration"`), ExpectedResolved: resolved}, ""},
		{"empty duration", conformance.Fixture{Input: jsontext.Value(`{}`), Expected: new("")}, ""},
		{"null duration", conformance.Fixture{Input: jsontext.Value(`null`), Expected: new("")}, "input must be an object"},
		{"misspelled unit", conformance.Fixture{Input: jsontext.Value(`{"minutess":1}`), Expected: new("")}, "minutess"},
		{"unsupported success method", conformance.Fixture{Feature: "select", Expected: new("1 second")}, "unsupported durationformat feature"},
		{"format mixed sign", conformance.Fixture{Feature: "format", Input: mixedSign, ErrorCode: "invalid_value"}, ""},
		{"parts mixed sign", conformance.Fixture{Feature: "formatToParts", Input: mixedSign, ErrorCode: "invalid_value"}, ""},
		{"format normalized limit", conformance.Fixture{Feature: "format", Input: jsontext.Value(`{"seconds":9007199254740992}`), ErrorCode: "invalid_value"}, ""},
		{"parts normalized limit", conformance.Fixture{Feature: "formatToParts", Input: jsontext.Value(`{"seconds":9007199254740992}`), ErrorCode: "invalid_value"}, ""},
		{"constructor option", conformance.Fixture{Options: jsontext.Value(`{"style":"invalid"}`), ErrorCode: "invalid_option"}, ""},
		{"nonnumeric precision", conformance.Fixture{Options: jsontext.Value(`{"fractionalDigits":"0"}`), ErrorCode: "invalid_option"}, "fractionalDigits must be a number"},
		{"empty style", conformance.Fixture{Options: jsontext.Value(`{"style":""}`), Expected: new("1 sec")}, "style"},
		{"negative fraction", conformance.Fixture{Options: jsontext.Value(`{"style":"digital","fractionalDigits":-0.5}`), Expected: new("0:00:01")}, "fractionalDigits"},
		{"excess fraction", conformance.Fixture{Options: jsontext.Value(`{"style":"digital","fractionalDigits":9.5}`), Expected: new("0:00:01.000000000")}, "fractionalDigits"},
		{"invalid integer", conformance.Fixture{Options: jsontext.Value(`{"fractionalDigits":10}`), ErrorCode: "invalid_option"}, ""},
		{"omitted precision for negative fraction", conformance.Fixture{Options: jsontext.Value(`{"style":"digital"}`), Input: jsontext.Value(`{"nanoseconds":-123456789}`), Expected: new("-0:00:00.123456789")}, ""},
		{"zero precision for negative fraction", conformance.Fixture{Options: jsontext.Value(`{"style":"digital","fractionalDigits":0}`), Input: jsontext.Value(`{"nanoseconds":-123456789}`), Expected: new("-0:00:00")}, ""},
		{"zero precision", conformance.Fixture{Options: jsontext.Value(`{"style":"digital","fractionalDigits":0}`), Input: jsontext.Value(`{"milliseconds":555}`), Expected: new("0:00:00")}, ""},
		{"fraction in range", conformance.Fixture{Options: jsontext.Value(`{"style":"digital","fractionalDigits":1.5}`), Expected: new("0:00:01.0")}, ""},
		{"maximum precision", conformance.Fixture{Options: jsontext.Value(`{"style":"digital","fractionalDigits":9}`), Expected: new("0:00:01.000000000")}, ""},
		{"unsupported error method", conformance.Fixture{Feature: "select", Input: mixedSign, ErrorCode: "invalid_value"}, "unsupported durationformat feature"},
		{"unsupported range", conformance.Fixture{ExpectedRange: new("wrong")}, "unsupported durationformat observation"},
		{"supported locales", conformance.Fixture{Feature: "supportedLocalesOf", Input: jsontext.Value(`["en"]`), ExpectedLocales: []string{"en"}}, ""},
		{"supported empty", conformance.Fixture{Feature: "supportedLocalesOf", Input: jsontext.Value(`[]`), ExpectedLocales: []string{}}, ""},
		{"supported wrong", conformance.Fixture{Feature: "supportedLocalesOf", Input: jsontext.Value(`["en"]`), ExpectedLocales: []string{"fr"}}, "SupportedLocalesOf"},
		{"supported ignores formatting options", conformance.Fixture{Feature: "supportedLocalesOf", Options: jsontext.Value(`{"style":"","fractionalDigits":-0.5}`), Input: jsontext.Value(`["en"]`), ExpectedLocales: []string{"en"}}, ""},
		{"supported matcher error", conformance.Fixture{Feature: "supportedLocalesOf", Options: jsontext.Value(`{"localeMatcher":"invalid"}`), Input: jsontext.Value(`["en"]`), ErrorCode: "invalid_option"}, ""},
		{"parts only", conformance.Fixture{ExpectedParts: parts}, ""},
		{"empty parts only", conformance.Fixture{Input: jsontext.Value(`{"seconds":0}`), ExpectedParts: []conformance.Part{}}, ""},
		{"observations", conformance.Fixture{Expected: new("1 second"), ExpectedParts: parts, ExpectedResolved: resolved}, ""},
		{"wrong text", conformance.Fixture{Expected: new("wrong"), ExpectedParts: parts}, "Format("},
		{"wrong parts", conformance.Fixture{Expected: new("1 second"), ExpectedParts: []conformance.Part{{Type: "unit", Value: "minute", Unit: "minute"}}}, "FormatToParts"},
		{"empty expected parts", conformance.Fixture{Expected: new("1 second"), ExpectedParts: []conformance.Part{}}, "FormatToParts"},
		{"wrong resolved", conformance.Fixture{Expected: new("1 second"), ExpectedResolved: jsontext.Value(`{"locale":"fr"}`)}, "ResolvedOptions"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			f := durationObservationFixture(tc.fixture)
			testcontract.AssertFixture(t, "durationformat", f, runDurationConformanceFixture, tc.failure)
		})
	}
}

func TestDurationConformanceSuiteLedgers(t *testing.T) {
	t.Parallel()

	const ledger = `id: observation
source: manual:adapter
owner: durationformat
status: accepted
reason: reference output differs
review_after: 2999-01-01
removal_path: refresh reference
`
	const adoption = ledger + "adopted_fixture: adopted\n"
	tests := []struct {
		name, content, expected, failure string
	}{
		{"malformed divergence", "malformed divergence line\n", "wrong", "malformed divergence line"},
		{"missing adoption", ledger, "wrong", "missing adopted_fixture"},
		{"matching observations", adoption, "1 second", "resolved"},
		{"valid divergence", adoption, "wrong", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			f := durationObservationFixture(conformance.Fixture{Expected: &tc.expected})
			if tc.content != adoption {
				// A callback would report this option, making premature execution visible.
				f.Options = jsontext.Value(`{"callback-marker":"must not execute"}`)
			}
			files := map[string]string{
				"divergences.md": tc.content,
				"conformance/manual/adopted.json": `[{"id":"adopted","source":"manual","locale":"en",
					"options":{"style":"long"},"input":{"seconds":1},"expected":"1 second",
					"expectedParts":[{"type":"integer","value":"1","unit":"second"},{"type":"literal","value":" ","unit":"second"},{"type":"unit","value":"second","unit":"second"}]}]`,
			}
			output := testcontract.AssertFixtureSuite(t, "durationformat", f, files, runDurationConformanceFixture, tc.failure)
			if strings.Contains(output, "unsupported option") {
				t.Fatalf("fixture callback ran before ledger rejection:\n%s", output)
			}
		})
	}
}

func durationObservationFixture(f conformance.Fixture) conformance.Fixture {
	f.ID = "observation"
	f.Source = "manual:adapter"
	f.Locale = "en"
	if f.Options == nil {
		f.Options = jsontext.Value(`{"style":"long"}`)
	}
	if f.Input == nil {
		f.Input = jsontext.Value(`{"seconds":1}`)
	}
	return f
}
