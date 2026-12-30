package conformance

import (
	"encoding/json/jsontext"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateNodeWitnessCoverageRequiresMatrixTopics(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	packageDir := filepath.Join(root, "numberformat")
	writeCoverageFixtureFile(t, packageDir, "node-v26/smoke.json", `[
		{"id":"numberformat-node-v26-smoke","source":"node:v26.0.0:numberformat","locale":"en-US","options":{},"input":1,"expected":"1.0"}
	]`)

	err := ValidateNodeWitnessCoverage([]string{packageDir})
	if !errors.Is(err, errMissingNodeWitnessCoverage) {
		t.Fatalf("ValidateNodeWitnessCoverage() error = %v, want missing node witness coverage", err)
	}

	writeCoverageFixtureFile(t, packageDir, "node-v26/resolved-options.json", `[
		{"id":"numberformat-node-v26-resolved","source":"node:v26.0.0:numberformat:resolved-options","locale":"en-US","options":{},"input":1,"expected":"1","expectedResolvedOptions":{"locale":"en-US"}}
	]`)
	writeCoverageFixtureFile(t, packageDir, "node-v26/errors.json", `[
		{"id":"numberformat-node-v26-invalid-style","source":"node:v26.0.0:numberformat:errors","locale":"en-US","options":{"style":"invalid"},"input":1,"errorCode":"invalid_option"},
		{"id":"numberformat-node-v26-unit-casing-rejected","source":"node:v26.0.0:numberformat:errors","locale":"en-US","options":{"style":"unit","unit":"METER"},"input":1,"errorCode":"invalid_option"}
	]`)
	if err := ValidateNodeWitnessCoverage([]string{packageDir}); !errors.Is(err, errMissingNodeWitnessCoverage) {
		t.Fatalf("ValidateNodeWitnessCoverage() error = %v, want missing edge coverage", err)
	}

	const edges = `[
		{"id":"numberformat-node-v26-negative-zero-sign","source":"node:v26.0.0:numberformat:edge","locale":"en-US","options":{"signDisplay":"auto"},"input":"-0","expected":"-0","expectedParts":[{"type":"minusSign","value":"-"},{"type":"integer","value":"0"}],"expectedResolvedOptions":{"locale":"en-US"}},
		{"id":"numberformat-node-v26-rounding-increment","source":"node:v26.0.0:numberformat:edge","locale":"en-US","options":{"minimumFractionDigits":2,"maximumFractionDigits":2,"roundingIncrement":5},"input":1.234,"expected":"1.25","expectedParts":[{"type":"integer","value":"1"}],"expectedResolvedOptions":{"locale":"en-US"}},
		{"id":"numberformat-node-v26-rounding-priority-more-precision","source":"node:v26.0.0:numberformat:edge","locale":"en-US","options":{"minimumSignificantDigits":2,"maximumFractionDigits":0,"roundingPriority":"morePrecision"},"input":1.234,"expected":"1.234","expectedParts":[{"type":"integer","value":"1"},{"type":"decimal","value":"."},{"type":"fraction","value":"234"}],"expectedResolvedOptions":{"locale":"en-US"}},
		{"id":"numberformat-node-v26-compact-plural-few","source":"node:v26.0.0:numberformat:edge","locale":"ru","options":{"notation":"compact","compactDisplay":"long"},"input":2000,"expected":"2 тысячи","expectedParts":[{"type":"integer","value":"2"},{"type":"compact","value":"тысячи"}],"expectedResolvedOptions":{"locale":"ru"}},
		{"id":"numberformat-node-v26-range-collapse","source":"node:v26.0.0:numberformat:edge","locale":"en-US","options":{"maximumFractionDigits":0},"input":{"start":1.2,"end":1.4},"expectedRange":"~1","expectedRangeParts":[{"type":"approximatelySign","value":"~","source":"shared"},{"type":"integer","value":"1","source":"shared"}],"expectedResolvedOptions":{"locale":"en-US"}},
		{"id":"numberformat-node-v26-czech-plural-range-unit","source":"node:v26.0.0:numberformat:edge","locale":"cs","options":{"style":"unit","unit":"meter","unitDisplay":"long"},"input":{"start":2,"end":1},"expectedRange":"2–1 metrů","expectedRangeParts":[{"type":"integer","value":"2","source":"startRange"},{"type":"literal","value":"–","source":"shared"},{"type":"integer","value":"1","source":"endRange"},{"type":"literal","value":" ","source":"shared"},{"type":"unit","value":"metrů","source":"shared"}],"expectedResolvedOptions":{"locale":"cs"}},
		{"id":"numberformat-node-v26-czech-plural-range-currency-name","source":"node:v26.0.0:numberformat:edge","locale":"cs","options":{"style":"currency","currency":"USD","currencyDisplay":"name","maximumFractionDigits":0},"input":{"start":2,"end":1},"expectedRange":"2–1 amerických dolarů","expectedRangeParts":[{"type":"integer","value":"2","source":"startRange"},{"type":"literal","value":"–","source":"shared"},{"type":"integer","value":"1","source":"endRange"},{"type":"literal","value":" ","source":"shared"},{"type":"currency","value":"amerických dolarů","source":"shared"}],"expectedResolvedOptions":{"locale":"cs"}},
		{"id":"numberformat-node-v26-negative-percent-range-affixes","source":"node:v26.0.0:numberformat:edge","locale":"en","options":{"style":"percent","maximumFractionDigits":0},"input":{"start":-0.01,"end":-0.02},"expectedRange":"-1–2%","expectedRangeParts":[{"type":"minusSign","value":"-","source":"shared"},{"type":"integer","value":"1","source":"startRange"},{"type":"literal","value":"–","source":"shared"},{"type":"integer","value":"2","source":"endRange"},{"type":"percentSign","value":"%","source":"shared"}],"expectedResolvedOptions":{"locale":"en"}}
	]`
	for _, tc := range []struct{ topic, before, after string }{
		{"rounding increment edge", `"input":1.234`, `"input":1.249`},
		{"rounding increment edge", `"roundingIncrement":5`, `"roundingIncrement":1`},
		{"rounding priority edge", `"morePrecision"`, `"auto"`},
		{"rounding priority edge", `"maximumFractionDigits":0`, `"maximumFractionDigits":3`},
		{"rounding priority edge", `"expected":"1.234"`, `"expected":"1"`},
		{"compact plural edge", `"input":2000`, `"input":1`},
		{"range collapse edge", `"end":1.4`, `"end":1.2`},
		{"range collapse edge", `"approximatelySign"`, `"literal"`},
		{"Czech plural-range unit", `"unitDisplay":"long"`, `"unitDisplay":"short"`},
		{"Czech plural-range currency name", `"currencyDisplay":"name"`, `"currencyDisplay":"code"`},
		{"negative percent range affixes", `"end":-0.02`, `"end":0.02`},
	} {
		writeCoverageFixtureFile(t, packageDir, "node-v26/edge.json", strings.Replace(edges, tc.before, tc.after, 1))
		err := ValidateNodeWitnessCoverage([]string{packageDir})
		if !errors.Is(err, errMissingNodeWitnessCoverage) || !strings.Contains(err.Error(), tc.topic) {
			t.Errorf("replacing %s with %s: got %v, want missing %s", tc.before, tc.after, err, tc.topic)
		}
	}
	writeCoverageFixtureFile(t, packageDir, "node-v26/edge.json", edges)
	if err := ValidateNodeWitnessCoverage([]string{packageDir}); err != nil {
		t.Fatalf("ValidateNodeWitnessCoverage() error = %v, want nil", err)
	}
	writeCoverageFixtureFile(t, packageDir, "manual/adopted.json", `[
		{"id":"adopted","source":"manual","locale":"en-US","options":{},"input":1,"expected":"1","expectedParts":[{"type":"integer","value":"1"}],"expectedResolvedOptions":{"locale":"en-US"}}
	]`)
	writeDivergenceFile(t, packageDir, "id: numberformat-node-v26-smoke\nsource: node:v26.0.0:numberformat\nowner: numberformat\nstatus: accepted\nreason: broken smoke\nadopted_fixture: adopted\nreview_after: 2999-01-01\nremoval_path: test\n")
	if err := ValidateNodeWitnessCoverage([]string{packageDir}); !errors.Is(err, errMissingNodeWitnessCoverage) {
		t.Fatalf("skipped smoke counts as witness: %v", err)
	}
	writeCoverageFixtureFile(t, packageDir, "node-v26/alternate.json", `[{"id":"numberformat-node-v26-alternate","source":"node:v26.15.0:numberformat","locale":"en","options":{},"input":2,"expected":"2"}]`)
	if err := ValidateNodeWitnessCoverage([]string{packageDir}); err != nil {
		t.Fatal(err)
	}
}

func TestValidateNodeWitnessCoverageRequiresNumberFormatErrorWitness(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	packageDir := filepath.Join(root, "numberformat")
	writeCoverageFixtureFile(t, packageDir, "node-v26/smoke.json", `[
		{"id":"numberformat-node-v26-smoke","source":"node:v26.0.0:numberformat","locale":"en-US","options":{},"input":1,"expected":"1"}
	]`)
	writeCoverageFixtureFile(t, packageDir, "node-v26/resolved-options.json", `[
		{"id":"numberformat-node-v26-resolved","source":"node:v26.0.0:numberformat:resolved-options","locale":"en-US","options":{},"input":1,"expected":"1","expectedResolvedOptions":{"locale":"en-US"}}
	]`)

	err := ValidateNodeWitnessCoverage([]string{packageDir})
	if !errors.Is(err, errMissingNodeWitnessCoverage) {
		t.Fatalf("ValidateNodeWitnessCoverage() error = %v, want missing node witness coverage", err)
	}
}

func TestNodeWitnessTopicCoveredIgnoresNonNodeSources(t *testing.T) {
	t.Parallel()

	topic := requiredNodeTopic("numberformat", "unconstrained matcher", func(Fixture) bool { return true })
	if nodeWitnessTopicCovered([]Fixture{{Source: "manual"}}, topic) {
		t.Fatal("nodeWitnessTopicCovered(manual) = true, want false")
	}
	if !nodeWitnessTopicCovered([]Fixture{{Source: nodeWitnessSource(nodeSourceNumberFormat)}}, topic) {
		t.Fatal("nodeWitnessTopicCovered(node) = false, want true")
	}
}

func TestNodeWitnessSourceHelpersUseActiveVersion(t *testing.T) {
	t.Parallel()

	if got := nodeWitnessSource(nodeSourceNumberFormat); got != "node:v26.0.0:numberformat" {
		t.Fatalf("nodeWitnessSource(numberformat) = %q, want active Node v26 source", got)
	}
	if got := nodeWitnessFixtureID("numberformat", "negative-zero-sign"); got != "numberformat-node-v26-negative-zero-sign" {
		t.Fatalf("nodeWitnessFixtureID() = %q, want active Node v26 fixture ID", got)
	}
}

func TestNodeWitnessPredicateHelpersRequireObservableFields(t *testing.T) {
	t.Parallel()

	expected := "ok"
	expectedOK := false
	resolved := jsontext.Value(`{"locale":"en-US"}`)
	parts := []Part{{Type: "integer", Value: "1"}}
	rangeParts := []RangePart{{Type: "integer", Value: "1", Source: "shared"}}
	edge := nodeWitnessSource(nodeSourceDateTimeFormatEdge)
	spaced := []Part{{Type: "dayPeriod", Value: "AM"}, {Type: "literal", Value: " "}, {Type: "timeZoneName", Value: "GMT"}}
	zone := Fixture{
		Source: nodeWitnessSource(nodeSourceDateTimeFormatDeepContract), Feature: string(nodeFeatureTimeZoneName),
		Options: jsontext.Value(`{"timeZoneName":"short"}`), ExpectedParts: spaced, ExpectedResolved: resolved,
	}
	yearOnly := zone
	yearOnly.Options = jsontext.Value(`{"timeZone":"UTC","year":"numeric"}`)
	yearOnly.ExpectedParts = []Part{{Type: "year", Value: "2020"}}
	missingName := zone
	missingName.ExpectedParts = yearOnly.ExpectedParts
	emptyName := zone
	emptyName.ExpectedParts = []Part{{Type: "timeZoneName"}}
	noOption := zone
	noOption.Options = yearOnly.Options
	noResolved := zone
	noResolved.ExpectedResolved = nil
	wrongFeature := zone
	wrongFeature.Feature = string(nodeFeatureWeekInfo)
	failed := zone
	failed.ErrorCode = "invalid_option"
	styles := jsontext.Value(`{"dateStyle":"medium","timeStyle":"short"}`)
	dated := []RangePart{{Type: "year", Value: "2021", Source: "shared"}, {Type: "hour", Value: "12", Source: "startRange"}, {Type: "hour", Value: "3", Source: "endRange"}}
	collapsedInput := jsontext.Value(`{"start":1.2,"end":1.4}`)
	collapsedParts := []RangePart{{Type: "approximatelySign", Value: "~", Source: "shared"}, rangeParts[0]}

	digital := jsontext.Value(`{"style":"digital"}`)
	short := jsontext.Value(`{"style":"short"}`)
	clock := []Part{{Type: "integer", Value: "03", Unit: "minute"}, {Type: "literal", Value: "."}, {Type: "integer", Value: "04", Unit: "second"}}
	digitalSource := nodeWitnessSource(nodeSourceDurationFormatDigital)

	tests := []struct {
		name     string
		match    func(Fixture) bool
		valid    Fixture
		invalids []Fixture
	}{
		{
			name:  "expected",
			match: nodeWitnessHasExpected(nodeSourceNumberFormat),
			valid: Fixture{Source: nodeWitnessSource(nodeSourceNumberFormat), Expected: &expected},
			invalids: []Fixture{
				{Source: "formatjs:packages/intl-numberformat/tests/basic.test.ts", Expected: &expected},
				{Source: nodeWitnessSource(nodeSourceNumberFormat)},
			},
		},
		{
			name:  "expected feature",
			match: nodeWitnessHasExpectedForFeature(nodeSourceLocaleCanonicalization, nodeFeatureCanonicalize),
			valid: Fixture{Source: nodeWitnessSource(nodeSourceLocaleCanonicalization), Feature: string(nodeFeatureCanonicalize), Expected: &expected},
			invalids: []Fixture{
				{Source: "manual", Feature: string(nodeFeatureCanonicalize), Expected: &expected},
				{Source: nodeWitnessSource(nodeSourceLocaleCanonicalization), Feature: string(nodeFeatureSelect), Expected: &expected},
				{Source: nodeWitnessSource(nodeSourceLocaleCanonicalization), Feature: string(nodeFeatureCanonicalize)},
			},
		},
		{
			name:  "error",
			match: constructorErrorWitness(nodeSourceNumberFormatErrors),
			valid: Fixture{Source: nodeWitnessSource(nodeSourceNumberFormatErrors), ErrorCode: "invalid_option"},
			invalids: []Fixture{
				{Source: "manual:errors", ErrorCode: "invalid_option"},
				{Source: nodeWitnessSource(nodeSourceNumberFormatErrors)},
				{Source: nodeWitnessSource(nodeSourceNumberFormatErrors), ErrorCode: "invalid_value"},
				{Source: nodeWitnessSource(nodeSourceNumberFormatErrors), ErrorCode: "invalid_option", Feature: "supportedLocalesOf"},
			},
		},
		{
			name:  "error id",
			match: nodeWitnessTopicMatch(t, "datetimeformat", "calendar option rejection"),
			valid: Fixture{ID: "datetimeformat-node-v26-invalid-calendar", Source: nodeWitnessSource(nodeSourceDateTimeFormatErrors), ErrorCode: "invalid_option", Options: jsontext.Value(`{"calendar":"bad!"}`)},
			invalids: []Fixture{
				{ID: "datetimeformat-node-v26-invalid-calendar", Source: nodeWitnessSource(nodeSourceDateTimeFormatErrors), ErrorCode: "invalid_option", Options: jsontext.Value(`{}`)},
				{ID: "datetimeformat-node-v26-invalid-calendar", Source: nodeWitnessSource(nodeSourceDateTimeFormatErrors), ErrorCode: "invalid_option", Options: jsontext.Value(`{"calendar":"","dateStyle":"bad"}`)},
				{ID: "datetimeformat-node-v26-invalid-calendar", Source: nodeWitnessSource(nodeSourceDateTimeFormatErrors), ErrorCode: "invalid_option", Options: jsontext.Value(`{"calendar":"gregory","dateStyle":"bad"}`)},
				{ID: "datetimeformat-node-v26-invalid-calendar", Source: nodeWitnessSource(nodeSourceDateTimeFormatErrors), ErrorCode: "invalid_option", Options: jsontext.Value(`{"calendar":"bad!","dateStyle":"bad"}`)},
				{ID: "datetimeformat-node-v26-invalid-calendar", Source: nodeWitnessSource(nodeSourceDateTimeFormatErrors), ErrorCode: "invalid_option", Options: jsontext.Value(`{"calendar":"gregory"}`)},
				{ID: "datetimeformat-node-v26-invalid-calendar", Source: "manual:errors", ErrorCode: "invalid_option"},
				{ID: "datetimeformat-node-v26-invalid-date-style", Source: nodeWitnessSource(nodeSourceDateTimeFormatErrors), ErrorCode: "invalid_option"},
				{ID: "datetimeformat-node-v26-invalid-calendar", Source: nodeWitnessSource(nodeSourceDateTimeFormatErrors)},
			},
		},
		{
			name:  "display name lookup",
			match: nodeWitnessHasDisplayNameLookup(nodeSourceDisplayNames),
			valid: Fixture{Source: nodeWitnessSource(nodeSourceDisplayNames), Expected: &expected, ExpectedOK: &expectedOK},
			invalids: []Fixture{
				{Source: "manual", Expected: &expected, ExpectedOK: &expectedOK},
				{Source: "NODE:V26.0.0:DISPLAYNAMES", Expected: &expected, ExpectedOK: &expectedOK},
				{Source: nodeWitnessSource(nodeSourceDisplayNames), ExpectedOK: &expectedOK},
				{Source: nodeWitnessSource(nodeSourceDisplayNames), Expected: &expected},
			},
		},
		{
			name:  "resolved",
			match: nodeWitnessHasResolved(nodeSourceNumberFormatResolvedOptions),
			valid: Fixture{Source: nodeWitnessSource(nodeSourceNumberFormatResolvedOptions), ExpectedResolved: resolved},
			invalids: []Fixture{
				{Source: "manual", ExpectedResolved: resolved},
				{Source: nodeWitnessSource(nodeSourceNumberFormatResolvedOptions)},
			},
		},
		{
			name:  "datetime edge",
			match: nodeWitnessTopicMatch(t, "datetimeformat", "day-period time-zone-name spacing"),
			valid: Fixture{Source: edge, Expected: &expected, ExpectedParts: spaced, ExpectedResolved: resolved},
			invalids: []Fixture{
				{ID: "day-period-time-zone-name-spacing", Source: edge, Expected: &expected, ExpectedParts: parts, ExpectedResolved: resolved},
				{Source: edge, Expected: &expected, ExpectedParts: spaced[:2], ExpectedResolved: resolved},
				{Source: edge, Expected: &expected, ExpectedParts: []Part{spaced[0], {Type: "literal", Value: "-"}, spaced[2]}, ExpectedResolved: resolved},
				{Source: edge, ExpectedParts: spaced, ExpectedResolved: resolved},
				{Source: edge, Expected: &expected, ExpectedParts: spaced},
			},
		},
		{
			name:  "number range edge",
			match: nodeWitnessTopicMatch(t, "numberformat", "range collapse edge"),
			valid: Fixture{Source: nodeWitnessSource(nodeSourceNumberFormatEdge), Input: collapsedInput, ExpectedRange: new("~1"), ExpectedRangeParts: collapsedParts},
			invalids: []Fixture{
				{Source: "manual", Input: collapsedInput, ExpectedRange: new("~1"), ExpectedRangeParts: collapsedParts},
				{Source: nodeWitnessSource(nodeSourceNumberFormatEdge), Input: collapsedInput, ExpectedRangeParts: collapsedParts},
				{Source: nodeWitnessSource(nodeSourceNumberFormatEdge), Input: collapsedInput, ExpectedRange: new("~1")},
			},
		},
		{
			name:  "datetime range resolved edge",
			match: nodeWitnessTopicMatch(t, "datetimeformat", "dateStyle/timeStyle range parts"),
			valid: Fixture{Source: edge, Options: styles, ExpectedRange: &expected, ExpectedRangeParts: dated, ExpectedResolved: styles},
			invalids: []Fixture{
				{ID: "date-time-style-range-parts", Source: edge, Options: styles, ExpectedRange: &expected, ExpectedRangeParts: dated[:1], ExpectedResolved: styles},
				{Source: edge, Options: styles, ExpectedRange: &expected, ExpectedRangeParts: dated[1:], ExpectedResolved: styles},
				{Source: edge, Options: styles, ExpectedRange: &expected, ExpectedRangeParts: dated[:2], ExpectedResolved: styles},
				{Source: edge, ExpectedRange: &expected, ExpectedRangeParts: dated, ExpectedResolved: styles},
				{Source: edge, Options: styles, ExpectedRange: &expected, ExpectedRangeParts: dated, ExpectedResolved: resolved},
				{Source: edge, Options: styles, ExpectedRangeParts: dated, ExpectedResolved: styles},
			},
		},
		{
			name:  "digital duration",
			match: nodeWitnessTopicMatch(t, "durationformat", "digital parts and resolved options"),
			valid: Fixture{Source: digitalSource, Options: digital, ExpectedParts: clock, ExpectedResolved: digital},
			invalids: []Fixture{
				{Source: "manual", Options: digital, ExpectedParts: clock, ExpectedResolved: digital},
				{Source: digitalSource, Options: short, ExpectedParts: clock, ExpectedResolved: short},
				{Source: digitalSource, Options: short, ExpectedParts: clock, ExpectedResolved: digital},
				{Source: digitalSource, Options: digital, ExpectedParts: clock, ExpectedResolved: short},
				{Source: digitalSource, Options: digital, ExpectedParts: clock[:2], ExpectedResolved: digital},
				{Source: digitalSource, Options: digital, ExpectedParts: []Part{clock[0], clock[2]}, ExpectedResolved: digital},
				{Source: digitalSource, Options: digital, ExpectedParts: []Part{clock[2], clock[1], clock[0]}, ExpectedResolved: digital},
			},
		},
		{
			name:     "time-zone name parts",
			match:    nodeWitnessTopicMatch(t, "datetimeformat", "time-zone name parts"),
			valid:    zone,
			invalids: []Fixture{yearOnly, missingName, emptyName, noOption, noResolved, wrongFeature, failed},
		},
		{
			name:  "range parts resolved",
			match: nodeWitnessHasRangePartsResolved(nodeSourceDateTimeFormatDeepContract),
			valid: Fixture{Source: nodeWitnessSource(nodeSourceDateTimeFormatDeepContract), ExpectedRangeParts: rangeParts, ExpectedResolved: resolved},
			invalids: []Fixture{
				{Source: "manual", ExpectedRangeParts: rangeParts, ExpectedResolved: resolved},
				{Source: nodeWitnessSource(nodeSourceDateTimeFormatDeepContract), ExpectedResolved: resolved},
				{Source: nodeWitnessSource(nodeSourceDateTimeFormatDeepContract), ExpectedRangeParts: rangeParts},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if !tc.match(tc.valid) {
				t.Fatalf("%s matcher rejected valid fixture", tc.name)
			}
			for _, invalid := range tc.invalids {
				if tc.match(invalid) {
					t.Fatalf("%s matcher accepted invalid fixture: %+v", tc.name, invalid)
				}
			}
		})
	}
}

func nodeWitnessTopicMatch(t *testing.T, packageName, topicName string) func(Fixture) bool {
	t.Helper()

	for _, topic := range nodeWitnessCoverageMatrix() {
		if topic.Package == packageName && topic.Topic == topicName {
			return topic.Match
		}
	}
	t.Fatalf("node witness topic %s/%s not found", packageName, topicName)
	return nil
}

func TestNodeWitnessCoverageIntentionalGapsHaveReasons(t *testing.T) {
	t.Parallel()

	for _, topic := range nodeWitnessCoverageMatrix() {
		if topic.Status != nodeWitnessIntentionalGap {
			continue
		}
		if topic.Reason == "" {
			t.Fatalf("%s %s intentional gap missing reason", topic.Package, topic.Topic)
		}
	}
}

func TestNodeWitnessCoverageChecksRequestedBehavior(t *testing.T) {
	t.Parallel()

	root := filepath.Join(t.TempDir(), "datetimeformat")
	writeCoverageFixtureFile(t, root, "node-v26/smoke.json", `[
		{"id":"test-node-v26-date","source":"node:v26.0.0:datetimeformat","locale":"en","options":{},"input":"2021-01-10T00:00:00Z","expected":"1/10/2021"}
	]`)
	writeCoverageFixtureFile(t, root, "node-v26/errors.json", `[
		{"id":"test-node-v26-invalid-calendar","source":"node:v26.0.0:datetimeformat:errors","locale":"en","options":{"calendar":"bad!"},"input":"2021-01-10T00:00:00Z","errorCode":"invalid_option"}
	]`)
	const boundary = `[{"id":"datetimeformat-node-v26-offset-timezone-boundary","source":"node:v26.15.0:datetimeformat:edge","locale":"en-US",
		"feature":"offsetTimeZoneBoundary","options":{"timeZone":"+23:59"},"input":"2021-01-10T00:00:00Z","expected":"23:59",
		"expectedParts":[{"type":"hour","value":"23"}],"expectedResolvedOptions":{"timeZone":"+23:59"}}]`
	ordinary := strings.NewReplacer("offset-timezone-boundary", "any-id", "offsetTimeZoneBoundary", "offsetTimeZone", "+23:59", "+05:30").Replace(boundary)
	check := func(root, topic string) {
		t.Helper()

		err := ValidateNodeWitnessCoverage([]string{root})
		if !errors.Is(err, errMissingNodeWitnessCoverage) || !strings.Contains(err.Error(), topic) {
			t.Errorf("ValidateNodeWitnessCoverage() = %v, want missing %q", err, topic)
		}
	}
	writeCoverageFixtureFile(t, root, "node-v26/edge.json", boundary)
	check(root, "offset timezone edge")
	writeCoverageFixtureFile(t, root, "node-v26/edge.json", strings.ReplaceAll(ordinary, "+05:30", "+23:59"))
	check(root, "offset timezone edge")
	writeCoverageFixtureFile(t, root, "node-v26/edge.json", ordinary)
	check(root, "offset timezone boundary")

	relative := filepath.Join(t.TempDir(), "relativetimeformat")
	const literal = `[{"id":"test-node-v26-any-id","source":"node:v26.15.0:relativetimeformat","locale":"en-US",
		"options":{"numeric":"auto"},"input":{"unit":"day","value":-1},"expected":"yesterday"}]`
	for _, data := range []string{
		strings.NewReplacer("auto", "always", "yesterday", "1 day ago").Replace(literal),
		strings.NewReplacer("-1", "-7", "yesterday", "7 days ago").Replace(literal),
	} {
		writeCoverageFixtureFile(t, relative, "node-v26/smoke.json", data)
		check(relative, "numeric auto literal")
	}
	writeCoverageFixtureFile(t, relative, "node-v26/smoke.json", literal)
	check(relative, "constructor error/refusal")
}

func TestNodeWitnessOptionConflicts(t *testing.T) {
	t.Parallel()

	casing := nodeWitnessTopicMatch(t, "numberformat", "unit casing rejection")
	for _, tc := range []struct {
		id, unit string
		want     bool
	}{
		{"unit-casing", "METER", true},
		{"alternate", "Mile-per-hour", true},
		{"unit-casing", "meter", false},
		{"unit-casing", "not-a-unit", false},
		{"unit-casing", "UNKNOWN", false},
	} {
		f := Fixture{
			ID: tc.id, Source: nodeWitnessSource(nodeSourceNumberFormatErrors),
			Options: jsontext.Value(`{"style":"unit","unit":"` + tc.unit + `"}`), ErrorCode: "invalid_option",
		}
		if got := casing(f); got != tc.want {
			t.Errorf("unit casing witness for %q = %v, want %v", tc.unit, got, tc.want)
		}
	}

	if casing(Fixture{Source: nodeWitnessSource(nodeSourceNumberFormatErrors), Options: jsontext.Value(`{"style":"unit","unit":"METER","currency":"!"}`), ErrorCode: "invalid_option"}) {
		t.Error("currency rejection masks unit casing")
	}

	precedence := nodeWitnessTopicMatch(t, "datetimeformat", "hour12/hourCycle precedence")
	const h12 = `{"hour12":true,"hourCycle":"h12"}`
	const id = "hour12-overrides-hour-cycle"
	for _, tc := range []struct {
		id, options, resolved string
		want                  bool
	}{
		{id, `{"hour12":true,"hourCycle":"h11"}`, h12, true},
		{"alternate", `{"hour12":false,"hourCycle":"h12"}`, `{"hour12":false,"hourCycle":"h23"}`, true},
		{id, `{"hour12":true}`, h12, false},
		{id, `{"hourCycle":"h11"}`, h12, false},
		{id, `{"hour12":true,"hourCycle":"bad"}`, h12, false},
		{id, h12, h12, false},
		{id, `{"hour12":false,"hourCycle":"h11"}`, h12, false},
	} {
		f := Fixture{
			ID: tc.id, Source: nodeWitnessSource(nodeSourceDateTimeFormatEdge),
			Options: jsontext.Value(tc.options), ExpectedResolved: jsontext.Value(tc.resolved),
			Expected: new("12 AM"), ExpectedParts: []Part{{Type: "hour", Value: "12"}},
		}
		if got := precedence(f); got != tc.want {
			t.Errorf("hour cycle witness for %s with %s = %v, want %v", tc.options, tc.resolved, got, tc.want)
		}
	}
}

func TestNodeWitnessBoundaryInputs(t *testing.T) {
	t.Parallel()

	maximize := nodeWitnessTopicMatch(t, "locale", "maximize missing subtags")
	locale := Fixture{ID: "renamed", Feature: "maximize", Source: nodeWitnessSource(nodeSourceLocale), Locale: "en", Options: jsontext.Value(`{}`), Input: jsontext.Value(`"en"`), Expected: new("en-Latn-US")}
	if !maximize(locale) {
		t.Error("missing-subtag input rejected")
	}
	locale.Input, locale.Locale = jsontext.Value(`"en-Latn-US"`), "en-Latn-US"
	if maximize(locale) {
		t.Error("already maximized input counted")
	}

	canonicalize := nodeWitnessTopicMatch(t, "locale", "Unicode extension canonicalization")
	for _, tc := range []struct {
		input, want string
		covered     bool
	}{
		{"en-u-ca-buddhist-ca-gregory", "en-u-ca-buddhist", true},
		{"en-u-ca-buddhist-ca-gregory", "en-u-ca-gregory", false},
		{"en-x-u-ca-buddhist-ca-gregory", "en-x-u-ca-buddhist-ca-gregory", false},
		{"en", "en", false},
	} {
		obs := Fixture{ID: "renamed", Feature: "canonicalize", Source: "node:v26.15.0:locale:canonicalization",
			Options: jsontext.Value(`{}`), Input: jsontext.Value(`"` + tc.input + `"`), Expected: &tc.want}
		if canonicalize(obs) != tc.covered {
			t.Errorf("extension witness for %s -> %s, want coverage %v", tc.input, tc.want, tc.covered)
		}
	}

	negativeZero := nodeWitnessTopicMatch(t, "numberformat", "negative zero edge")
	f := Fixture{ID: "renamed", Source: nodeWitnessSource(nodeSourceNumberFormatEdge), Options: jsontext.Value(`{"signDisplay":"auto"}`),
		Input: jsontext.Value(`"-0"`), Expected: new("-0"), ExpectedResolved: jsontext.Value(`{"signDisplay":"auto"}`),
		ExpectedParts: []Part{{Type: "minusSign", Value: "-"}, {Type: "integer", Value: "0"}}}
	if !negativeZero(f) {
		t.Error("renamed negative zero was not counted")
	}
	f.ID = "numberformat-node-v26-negative-zero-sign"
	f.Input, f.Expected, f.ExpectedParts = jsontext.Value(`"0"`), new("0"), f.ExpectedParts[1:]
	if negativeZero(f) {
		t.Error("positive zero counted as negative zero")
	}

	for _, tc := range []struct{ topic, key, input string }{
		{"rg week-info override", "rg", "en-US-u-rg-gbzzzz"},
		{"sd week-info region", "sd", "und-u-sd-gbeng"},
		{"fw week-info override", "fw", "en-US-u-fw-mon"},
	} {
		match := nodeWitnessTopicMatch(t, "locale", tc.topic)
		fixture := Fixture{ID: "renamed", Source: nodeWitnessSource(nodeSourceLocaleInfo), Locale: tc.input,
			Feature: "weekInfo", Options: jsontext.Value(`{}`), Input: jsontext.Value(`"` + tc.input + `"`),
			ExpectedResolved: jsontext.Value(`{"firstDay":1,"weekend":[6,7]}`)}
		if !match(fixture) {
			t.Errorf("%s rejected a matching extension", tc.topic)
		}
		fixture.ID = "locale-node-v26-week-info-" + tc.key
		fixture.Input = jsontext.Value(`"en-GB"`)
		if match(fixture) {
			t.Errorf("%s accepted a tag without an extension", tc.topic)
		}
	}
}

func TestNodeWitnessListContext(t *testing.T) {
	t.Parallel()

	root := filepath.Join(t.TempDir(), "listformat")
	writeCoverageFixtureFile(t, root, "node-v26/smoke.json", `[{"id":"test-node-v26-list","source":"node:v26.0.0:listformat","locale":"en","options":{},"input":["a"],"expected":"a"}]`)
	writeCoverageFixtureFile(t, root, "node-v26/errors.json", `[{"id":"test-node-v26-invalid","source":"node:v26.0.0:listformat:errors","locale":"en","options":{"style":"bad"},"input":[],"errorCode":"invalid_option"}]`)
	for _, tc := range []struct{ topic, input, row string }{
		{"spanish", `["uno","iglesia"]`, `[{"id":"test-node-v26-es","source":"node:v26.15.0:listformat:contextual-spanish","locale":"es","feature":"format",
			"options":{"type":"conjunction"},"input":["uno","iglesia"],"expected":"uno e iglesia",
			"expectedParts":[{"type":"element","value":"uno"},{"type":"literal","value":" e "},{"type":"element","value":"iglesia"}]}]`},
		{"hebrew", `["א","B"]`, `[{"id":"test-node-v26-he","source":"node:v26.15.0:listformat:contextual-hebrew","locale":"he","feature":"format",
			"options":{"type":"conjunction"},"input":["א","B"],"expected":"א ו-B",
			"expectedParts":[{"type":"element","value":"א"},{"type":"literal","value":" ו-"},{"type":"element","value":"B"}]}]`},
	} {
		path := "node-v26/" + tc.topic + ".json"
		writeCoverageFixtureFile(t, root, path, strings.Replace(tc.row, tc.input, `["a","ב"]`, 1))
		if err := ValidateNodeWitnessCoverage([]string{root}); !errors.Is(err, errMissingNodeWitnessCoverage) || !strings.Contains(err.Error(), tc.topic) {
			t.Errorf("unrelated input covered %s: %v", tc.topic, err)
		}
		writeCoverageFixtureFile(t, root, path, tc.row)
	}
	if err := ValidateNodeWitnessCoverage([]string{root}); err != nil {
		t.Fatal(err)
	}
}

func TestNodeWitnessConstructorError(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		pkg     string
		suffix  nodeWitnessSourceSuffix
		feature string
	}{
		{"pluralrules", nodeSourcePluralRulesErrors, "selectRange"},
		{"durationformat", nodeSourceDurationFormatErrors, "format"},
		{"displaynames", nodeSourceDisplayNamesErrors, "of"},
		{"relativetimeformat", nodeSourceRelativeTimeFormatErrors, "format"},
	} {
		match := nodeWitnessTopicMatch(t, tc.pkg, "constructor error/refusal")
		if match(Fixture{Source: nodeWitnessSource(tc.suffix), Feature: tc.feature, ErrorCode: "invalid_value"}) {
			t.Errorf("%s runtime error counted as constructor rejection", tc.pkg)
		}
	}
}
