package numberformat

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"testing"

	"github.com/agentable/go-intl/internal/intlerr"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/internal/testcontract"
	"github.com/agentable/go-intl/tools/conformance"
)

func TestNumberResolvedGroupingFromJSON(t *testing.T) {
	t.Parallel()
	locales := intltest.LocaleList(t, "en-US")
	for _, tc := range []struct {
		options, standard, compact, text, compactText string
	}{
		{`{}`, `"auto"`, `"min2"`, "1,000", "10,000T"},
		{`{"useGrouping":"false"}`, `"auto"`, `"min2"`, "1,000", "10,000T"},
		{`{"useGrouping":"true"}`, `"auto"`, `"min2"`, "1,000", "10,000T"},
		{`{"useGrouping":true}`, `"always"`, `"always"`, "1,000", "10,000T"},
		{`{"useGrouping":false}`, `false`, `false`, "1000", "10000T"},
		{`{"useGrouping":null}`, `false`, `false`, "1000", "10000T"},
		{`{"useGrouping":""}`, `false`, `false`, "1000", "10000T"},
		{`{"useGrouping":"min2"}`, `"min2"`, `"min2"`, "1000", "10,000T"},
		{`{"useGrouping":"auto"}`, `"auto"`, `"auto"`, "1,000", "10,000T"},
		{`{"useGrouping":"always"}`, `"always"`, `"always"`, "1,000", "10,000T"},
	} {
		t.Run(tc.options, func(t *testing.T) {
			t.Parallel()
			opts := conformanceNumberOptions(t, conformance.Fixture{Options: jsontext.Value(tc.options)})
			for _, mode := range []struct {
				notation, want, text string
				input                int64
			}{
				{"standard", tc.standard, tc.text, 1000},
				{"compact", tc.compact, tc.compactText, 1e16},
			} {
				opts.Notation = &mode.notation
				f, err := New(locales, opts)
				if err != nil {
					t.Fatal(err)
				}
				if got, err := json.Marshal(f.ResolvedOptions().UseGrouping); err != nil || string(got) != mode.want {
					t.Errorf("%s useGrouping = %s, %v, want %s", mode.notation, got, err, mode.want)
				}
				if got := f.Format(Int(mode.input)); got != mode.text {
					t.Errorf("%s Format(%d) = %q, want %q", mode.notation, mode.input, got, mode.text)
				}
			}
		})
	}
	_, err := New(locales, conformanceNumberOptions(t, conformance.Fixture{Options: jsontext.Value(`{"useGrouping":"sometimes"}`)}))
	testcontract.AssertOptionError(t, err, "numberformat", intlerr.InvalidOption, "useGrouping", "sometimes", "en-US")
}

func TestNumberResolvedSnapshots(t *testing.T) {
	if testcontract.FixtureRunnerChild(t, runNumberConformanceFixture) {
		return
	}
	t.Parallel()

	defaults := `{"locale":"en","numberingSystem":"latn","style":"decimal","minimumIntegerDigits":1,"minimumFractionDigits":0,"maximumFractionDigits":3,"useGrouping":"auto","notation":"standard","signDisplay":"auto","roundingIncrement":1,"roundingMode":"halfExpand","roundingPriority":"auto","trailingZeroDisplay":"auto"}`
	tests := []struct {
		name    string
		options string
		remove  string
		key     string
		value   any
		failure string
	}{
		{name: "complete", options: "{}"},
		{name: "missing required key", options: "{}", remove: "roundingMode", failure: "ResolvedOptions"},
		{name: "extra currency", options: "{}", key: "currency", value: "USD", failure: "ResolvedOptions"},
		{name: "unknown key", options: "{}", key: "unknown", value: true, failure: "ResolvedOptions"},
		{name: "disabled boolean", options: `{"useGrouping":false}`, key: "useGrouping", value: false},
		{name: "disabled string is wrong", options: `{"useGrouping":false}`, key: "useGrouping", value: "false", failure: "ResolvedOptions"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var record map[string]any
			if err := json.Unmarshal([]byte(defaults), &record); err != nil {
				t.Fatal(err)
			}
			delete(record, tc.remove)
			if tc.key != "" {
				record[tc.key] = tc.value
			}
			want, err := json.Marshal(record)
			if err != nil {
				t.Fatal(err)
			}
			f := conformance.Fixture{
				ID: "snapshot", Source: "manual:adapter", Locale: "en",
				Options: jsontext.Value(tc.options), Input: jsontext.Value(`{}`),
				ExpectedResolved: want,
			}
			testcontract.AssertFixtureRunner(t, "numberformat", "TestNumberResolvedSnapshots", f, tc.failure)
		})
	}
}
