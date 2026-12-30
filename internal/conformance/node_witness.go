package conformance

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/agentable/go-intl/internal/localeid"
	"github.com/agentable/go-intl/internal/unitid"
)

var errMissingNodeWitnessCoverage = errors.New("missing node witness coverage")

const (
	ActiveNodeWitnessMajor = "v26"
	nodeWitnessMajorPrefix = "node:" + ActiveNodeWitnessMajor + "."
)

type nodeWitnessCoverageStatus string

const (
	nodeWitnessRequired       nodeWitnessCoverageStatus = "required"
	nodeWitnessIntentionalGap nodeWitnessCoverageStatus = "intentional-gap"
)

type nodeWitnessSourceSuffix string

const (
	nodeSourceLocale                      nodeWitnessSourceSuffix = "locale"
	nodeSourceLocaleCanonicalization      nodeWitnessSourceSuffix = "locale:canonicalization"
	nodeSourceLocaleInfo                  nodeWitnessSourceSuffix = "locale:info"
	nodeSourceLocaleErrors                nodeWitnessSourceSuffix = "locale:errors"
	nodeSourceNumberFormat                nodeWitnessSourceSuffix = "numberformat"
	nodeSourceNumberFormatResolvedOptions nodeWitnessSourceSuffix = "numberformat:resolved-options"
	nodeSourceNumberFormatErrors          nodeWitnessSourceSuffix = "numberformat:errors"
	nodeSourceNumberFormatEdge            nodeWitnessSourceSuffix = "numberformat:edge"
	nodeSourceDateTimeFormat              nodeWitnessSourceSuffix = "datetimeformat"
	nodeSourceDateTimeFormatErrors        nodeWitnessSourceSuffix = "datetimeformat:errors"
	nodeSourceDateTimeFormatEdge          nodeWitnessSourceSuffix = "datetimeformat:edge"
	nodeSourceDateTimeFormatDeepContract  nodeWitnessSourceSuffix = "datetimeformat:p4-deep-contract"
	nodeSourcePluralRules                 nodeWitnessSourceSuffix = "pluralrules"
	nodeSourcePluralRulesErrors           nodeWitnessSourceSuffix = "pluralrules:errors"
	nodeSourceListFormat                  nodeWitnessSourceSuffix = "listformat"
	nodeSourceListFormatErrors            nodeWitnessSourceSuffix = "listformat:errors"
	nodeSourceListFormatSpanish           nodeWitnessSourceSuffix = "listformat:contextual-spanish"
	nodeSourceListFormatHebrew            nodeWitnessSourceSuffix = "listformat:contextual-hebrew"
	nodeSourceRelativeTimeFormat          nodeWitnessSourceSuffix = "relativetimeformat"
	nodeSourceRelativeTimeFormatErrors    nodeWitnessSourceSuffix = "relativetimeformat:errors"
	nodeSourceDurationFormat              nodeWitnessSourceSuffix = "durationformat"
	nodeSourceDurationFormatErrors        nodeWitnessSourceSuffix = "durationformat:errors"
	nodeSourceDurationFormatDigital       nodeWitnessSourceSuffix = "durationformat:digital"
	nodeSourceDisplayNames                nodeWitnessSourceSuffix = "displaynames"
	nodeSourceDisplayNamesErrors          nodeWitnessSourceSuffix = "displaynames:errors"
)

type nodeFixtureFeature string

const (
	nodeFeatureCanonicalize nodeFixtureFeature = "canonicalize"
	nodeFeatureSelect       nodeFixtureFeature = "select"
	nodeFeatureTimeZoneName nodeFixtureFeature = "timeZoneName"
	nodeFeatureWeekInfo     nodeFixtureFeature = "weekInfo"
)

type nodeWitnessCoverageTopic struct {
	Package string
	Topic   string
	Status  nodeWitnessCoverageStatus
	Reason  string
	Match   func(Fixture) bool
}

func ValidateNodeWitnessCoverage(packageRoots []string) error {
	rootsByPackage := make(map[string]string, len(packageRoots))
	for _, root := range packageRoots {
		absolute, err := filepath.Abs(root)
		if err != nil {
			return err
		}
		rootsByPackage[filepath.Base(absolute)] = absolute
	}
	suites := make(map[string]runSuite, len(rootsByPackage))

	for _, topic := range nodeWitnessCoverageMatrix() {
		if topic.Status == nodeWitnessIntentionalGap {
			if topic.Reason == "" {
				return fmt.Errorf("%s %s: intentional node witness gap missing reason: %w", topic.Package, topic.Topic, errMissingNodeWitnessCoverage)
			}
			continue
		}
		root, ok := rootsByPackage[topic.Package]
		if !ok {
			continue
		}
		suite, ok := suites[topic.Package]
		if !ok {
			var err error
			suite, err = loadRunSuite(root)
			if err != nil {
				return err
			}
			suites[topic.Package] = suite
		}
		var eligible []Fixture
		var skipped []string
		for _, f := range suite.fixtures {
			if reason, ok := suite.skipReasons[f.ID]; ok {
				if topic.Match(f) {
					skipped = append(skipped, f.ID+": "+reason)
				}
			} else {
				eligible = append(eligible, f)
			}
		}
		if nodeWitnessTopicCovered(eligible, topic) {
			continue
		}
		return fmt.Errorf("%s: missing required node witness topic %q (skipped candidates: %v): %w", topic.Package, topic.Topic, skipped, errMissingNodeWitnessCoverage)
	}
	return nil
}

func nodeWitnessTopicCovered(fixtures []Fixture, topic nodeWitnessCoverageTopic) bool {
	for _, fixture := range fixtures {
		if fixtureSourceKindOf(fixture.Source) != fixtureSourceNode {
			continue
		}
		if topic.Match(fixture) {
			return true
		}
	}
	return false
}

func nodeWitnessCoverageMatrix() []nodeWitnessCoverageTopic {
	return []nodeWitnessCoverageTopic{
		requiredNodeTopic("locale", "smoke canonicalization", nodeWitnessHasExpectedForFeature(nodeSourceLocale, nodeFeatureCanonicalize)),
		requiredNodeTopic("locale", "maximize missing subtags", localeTransform(nodeSourceLocale, "maximize", "en", "en-Latn-US")),
		requiredNodeTopic("locale", "Unicode extension canonicalization",
			localeTransform(nodeSourceLocaleCanonicalization, nodeFeatureCanonicalize, "en-u-ca-buddhist-ca-gregory", "en-u-ca-buddhist")),
		requiredNodeTopic("locale", "rg week-info override", mondayWeekInfo("en-US-u-rg-gbzzzz")),
		requiredNodeTopic("locale", "sd week-info region", mondayWeekInfo("und-u-sd-gbeng")),
		requiredNodeTopic("locale", "fw week-info override", mondayWeekInfo("en-US-u-fw-mon")),
		requiredNodeTopic("locale", "constructor error/refusal", constructorErrorWitness(nodeSourceLocaleErrors)),
		requiredNodeTopic("numberformat", "smoke format", nodeWitnessHasExpected(nodeSourceNumberFormat)),
		requiredNodeTopic("numberformat", "resolved-options branches", nodeWitnessHasResolved(nodeSourceNumberFormatResolvedOptions)),
		requiredNodeTopic("numberformat", "constructor error/refusal", constructorErrorWitness(nodeSourceNumberFormatErrors)),
		requiredNodeTopic("numberformat", "unit casing rejection", nodeWitnessFixtureMatcher(nodeSourceNumberFormatErrors, unitCasingRejection)),
		requiredNodeTopic("numberformat", "negative zero edge", numberEdge(negativeZeroSign)),
		requiredNodeTopic("numberformat", "rounding increment edge", numberEdge(roundingIncrement)),
		requiredNodeTopic("numberformat", "rounding priority edge", numberEdge(roundingPriority)),
		requiredNodeTopic("numberformat", "compact plural edge", numberEdge(compactPlural)),
		requiredNodeTopic("numberformat", "range collapse edge", numberRangeEdge(collapsedRange)),
		requiredNodeTopic("numberformat", "Czech plural-range unit", numberRangeEdge(czechPluralRange("unit"))),
		requiredNodeTopic("numberformat", "Czech plural-range currency name", numberRangeEdge(czechPluralRange("currency"))),
		requiredNodeTopic("numberformat", "negative percent range affixes", numberRangeEdge(negativePercentRange)),
		requiredNodeTopic("datetimeformat", "smoke format", nodeWitnessHasExpected(nodeSourceDateTimeFormat)),
		requiredNodeTopic("datetimeformat", "constructor error/refusal", constructorErrorWitness(nodeSourceDateTimeFormatErrors)),
		requiredNodeTopic("datetimeformat", "calendar option rejection", nodeWitnessFixtureMatcher(nodeSourceDateTimeFormatErrors, invalidCalendar)),
		requiredNodeTopic("datetimeformat", "offset timezone edge", offsetTimeZoneExpected("offsetTimeZone", "+05:30")),
		requiredNodeTopic("datetimeformat", "offset timezone boundary", offsetTimeZoneExpected("offsetTimeZoneBoundary", "+23:59")),
		requiredNodeTopic("datetimeformat", "day-period time-zone-name spacing", nodeWitnessFixtureMatcher(nodeSourceDateTimeFormatEdge, dayPeriodZoneSpacing)),
		requiredNodeTopic("datetimeformat", "hour12/hourCycle precedence", nodeWitnessFixtureMatcher(nodeSourceDateTimeFormatEdge, hourCyclePrecedence)),
		requiredNodeTopic("datetimeformat", "dateStyle/timeStyle range parts", nodeWitnessFixtureMatcher(nodeSourceDateTimeFormatEdge, dateTimeStyleRange)),
		requiredNodeTopic("datetimeformat", "range parts", nodeWitnessHasRangePartsResolved(nodeSourceDateTimeFormatDeepContract)),
		requiredNodeTopic("datetimeformat", "time-zone name parts", nodeWitnessFixtureMatcherForFeature(nodeSourceDateTimeFormatDeepContract, nodeFeatureTimeZoneName, timeZoneNameParts)),
		requiredNodeTopic("pluralrules", "smoke select", nodeWitnessHasExpectedForFeature(nodeSourcePluralRules, nodeFeatureSelect)),
		requiredNodeTopic("pluralrules", "constructor error/refusal", constructorErrorWitness(nodeSourcePluralRulesErrors)),
		requiredNodeTopic("listformat", "smoke format", nodeWitnessHasExpected(nodeSourceListFormat)),
		requiredNodeTopic("listformat", "constructor error/refusal", constructorErrorWitness(nodeSourceListFormatErrors)),
		requiredNodeTopic("listformat", "contextual spanish conjunction", contextualConjunction(nodeSourceListFormatSpanish, "es", "iglesia", " e ")),
		requiredNodeTopic("listformat", "contextual hebrew conjunction", contextualConjunction(nodeSourceListFormatHebrew, "he", "B", " ו-")),
		requiredNodeTopic("relativetimeformat", "numeric auto literal", nodeWitnessFixtureMatcher(nodeSourceRelativeTimeFormat, relativeAutoLiteral)),
		requiredNodeTopic("relativetimeformat", "constructor error/refusal", constructorErrorWitness(nodeSourceRelativeTimeFormatErrors)),
		requiredNodeTopic("durationformat", "smoke format", nodeWitnessHasExpected(nodeSourceDurationFormat)),
		requiredNodeTopic("durationformat", "constructor error/refusal", constructorErrorWitness(nodeSourceDurationFormatErrors)),
		requiredNodeTopic("durationformat", "digital parts and resolved options", nodeWitnessFixtureMatcher(nodeSourceDurationFormatDigital, digitalDurationParts)),
		requiredNodeTopic("displaynames", "smoke display name lookup", nodeWitnessHasDisplayNameLookup(nodeSourceDisplayNames)),
		requiredNodeTopic("displaynames", "constructor error/refusal", constructorErrorWitness(nodeSourceDisplayNamesErrors)),
	}
}

func requiredNodeTopic(packageName, topic string, match func(Fixture) bool) nodeWitnessCoverageTopic {
	return nodeWitnessCoverageTopic{Package: packageName, Topic: topic, Status: nodeWitnessRequired, Match: match}
}

func nodeWitnessSourceMatches(source string, suffix nodeWitnessSourceSuffix) bool {
	if !strings.HasPrefix(source, nodeWitnessMajorPrefix) {
		return false
	}
	rest := source[len(nodeWitnessMajorPrefix):]
	_, tail, ok := strings.Cut(rest, ":")
	return ok && tail == string(suffix)
}

func nodeWitnessSource(suffix nodeWitnessSourceSuffix) string {
	return "node:" + ActiveNodeWitnessMajor + ".0.0:" + string(suffix)
}

func nodeWitnessFixtureID(surface, topic string) string {
	return surface + "-" + nodeFixtureDirPrefix + strings.TrimPrefix(ActiveNodeWitnessMajor, "v") + "-" + topic
}

func fixtureHasNodeFeature(f Fixture, feature nodeFixtureFeature) bool {
	return f.Feature == string(feature)
}

type nodeWitnessFixturePredicate func(Fixture) bool

func nodeWitnessFixtureMatcher(suffix nodeWitnessSourceSuffix, match nodeWitnessFixturePredicate) func(Fixture) bool {
	return func(f Fixture) bool {
		return nodeWitnessSourceMatches(f.Source, suffix) && match(f)
	}
}

func nodeWitnessFixtureMatcherForFeature(suffix nodeWitnessSourceSuffix, feature nodeFixtureFeature, match nodeWitnessFixturePredicate) func(Fixture) bool {
	return func(f Fixture) bool {
		return nodeWitnessSourceMatches(f.Source, suffix) && fixtureHasNodeFeature(f, feature) && match(f)
	}
}

func nodeWitnessHasExpected(suffix nodeWitnessSourceSuffix) func(Fixture) bool {
	return nodeWitnessFixtureMatcher(suffix, nodeWitnessFixtureHasExpected)
}

func nodeWitnessHasExpectedForFeature(suffix nodeWitnessSourceSuffix, feature nodeFixtureFeature) func(Fixture) bool {
	return nodeWitnessFixtureMatcherForFeature(suffix, feature, nodeWitnessFixtureHasExpected)
}

func constructorErrorWitness(suffix nodeWitnessSourceSuffix) func(Fixture) bool {
	code := "invalid_option"
	if suffix == nodeSourceLocaleErrors {
		code = "invalid_value"
	}
	return nodeWitnessFixtureMatcher(suffix, func(f Fixture) bool {
		return !f.IsSupportedLocalesOf() && f.ErrorCode == code
	})
}

func invalidCalendar(f Fixture) bool {
	var options map[string]string
	if f.IsSupportedLocalesOf() || f.ErrorCode != "invalid_option" || json.Unmarshal(f.Options, &options) != nil || len(options) != 1 {
		return false
	}
	calendar := options["calendar"]
	return calendar != "" && !localeid.IsUnicodeType(calendar)
}

func nodeWitnessHasDisplayNameLookup(suffix nodeWitnessSourceSuffix) func(Fixture) bool {
	return nodeWitnessFixtureMatcher(suffix, Fixture.hasDisplayNameLookup)
}

func nodeWitnessHasResolved(suffix nodeWitnessSourceSuffix) func(Fixture) bool {
	return nodeWitnessFixtureMatcher(suffix, nodeWitnessFixtureHasResolved)
}

func digitalDurationParts(f Fixture) bool {
	var options, resolved struct {
		Style string `json:"style"`
	}
	if f.ErrorCode != "" || json.Unmarshal(f.Options, &options) != nil || options.Style != "digital" ||
		json.Unmarshal(f.ExpectedResolved, &resolved) != nil || resolved != options {
		return false
	}
	parts := f.ExpectedParts
	for i := 1; i+1 < len(parts); i++ {
		minute, separator, second := parts[i-1], parts[i], parts[i+1]
		if minute.Type == "integer" && minute.Unit == "minute" && minute.Value != "" &&
			separator.Type == "literal" && separator.Value != "" &&
			second.Type == "integer" && second.Unit == "second" && second.Value != "" {
			return true
		}
	}
	return false
}

func timeZoneNameParts(f Fixture) bool {
	var options struct {
		Name string `json:"timeZoneName"`
	}
	return f.ErrorCode == "" && nodeWitnessFixtureHasResolved(f) &&
		json.Unmarshal(f.Options, &options) == nil && options.Name != "" &&
		slices.ContainsFunc(f.ExpectedParts, func(p Part) bool { return p.Type == "timeZoneName" && p.Value != "" })
}

func nodeWitnessHasRangePartsResolved(suffix nodeWitnessSourceSuffix) func(Fixture) bool {
	return nodeWitnessFixtureMatcher(suffix, nodeWitnessFixtureHasRangePartsResolved)
}

func numberEdge(match nodeWitnessFixturePredicate) func(Fixture) bool {
	return nodeWitnessFixtureMatcher(nodeSourceNumberFormatEdge, func(f Fixture) bool {
		return f.ErrorCode == "" && nodeWitnessFixtureHasExpectedPartsResolved(f) && match(f)
	})
}

func negativeZeroSign(f Fixture) bool {
	var options struct {
		SignDisplay string `json:"signDisplay"`
	}
	return (string(f.Input) == `"-0"` || string(f.Input) == "-0") &&
		json.Unmarshal(f.Options, &options) == nil && options.SignDisplay == "auto" &&
		slices.ContainsFunc(f.ExpectedParts, func(p Part) bool { return p.Type == "minusSign" && p.Value != "" })
}

func localeTransform(source nodeWitnessSourceSuffix, feature nodeFixtureFeature, tag, want string) func(Fixture) bool {
	return nodeWitnessFixtureMatcherForFeature(source, feature, func(f Fixture) bool {
		var input string
		var options map[string]any
		return f.ErrorCode == "" && json.Unmarshal(f.Input, &input) == nil && input == tag &&
			json.Unmarshal(f.Options, &options) == nil && len(options) == 0 &&
			f.Expected != nil && *f.Expected == want
	})
}

func roundingIncrement(f Fixture) bool {
	// At two decimal places, 1.234 rounds to 1.25 in steps of 0.05
	// and to 1.23 if the increment is ignored.
	var options map[string]int
	var input float64
	return json.Unmarshal(f.Options, &options) == nil && len(options) == 3 &&
		options["roundingIncrement"] == 5 && options["minimumFractionDigits"] == 2 && options["maximumFractionDigits"] == 2 &&
		json.Unmarshal(f.Input, &input) == nil && input == 1.234 && f.Expected != nil && *f.Expected == "1.25"
}

func roundingPriority(f Fixture) bool {
	// With these bounds lessPrecision would round the same input to 1.
	const options = `{"minimumSignificantDigits":2,"maximumFractionDigits":0,"roundingPriority":"morePrecision"}`
	var input float64
	return sameFixtureJSON(f.Options, jsontext.Value(options)) &&
		json.Unmarshal(f.Input, &input) == nil && input == 1.234 && f.Expected != nil && *f.Expected == "1.234"
}

func compactPlural(f Fixture) bool {
	var options struct {
		Notation string `json:"notation"`
		Display  string `json:"compactDisplay"`
	}
	// Russian 2000 selects few for the scaled mantissa 2.
	var input float64
	return f.Locale == "ru" && json.Unmarshal(f.Input, &input) == nil && input == 2000 &&
		json.Unmarshal(f.Options, &options) == nil && options.Notation == "compact" && options.Display == "long" &&
		slices.ContainsFunc(f.ExpectedParts, func(p Part) bool { return p.Type == "compact" && p.Value != "" })
}

func numberRangeEdge(match func(f Fixture, start, end float64) bool) func(Fixture) bool {
	return nodeWitnessFixtureMatcher(nodeSourceNumberFormatEdge, func(f Fixture) bool {
		var input struct {
			Start *float64 `json:"start"`
			End   *float64 `json:"end"`
		}
		return f.ErrorCode == "" && nodeWitnessFixtureHasExpectedRangeParts(f) &&
			json.Unmarshal(f.Input, &input) == nil && input.Start != nil && input.End != nil &&
			match(f, *input.Start, *input.End)
	})
}

func sharedRangePart(f Fixture, kind string) bool {
	return slices.ContainsFunc(f.ExpectedRangeParts, func(p RangePart) bool {
		return p.Type == kind && p.Source == "shared" && p.Value != ""
	})
}

func collapsedRange(f Fixture, start, end float64) bool {
	return start != end && sharedRangePart(f, "approximatelySign") &&
		!slices.ContainsFunc(f.ExpectedRangeParts, func(p RangePart) bool { return p.Source != "shared" })
}

func czechPluralRange(style string) func(Fixture, float64, float64) bool {
	return func(f Fixture, start, end float64) bool {
		var options struct {
			Style           string `json:"style"`
			UnitDisplay     string `json:"unitDisplay"`
			CurrencyDisplay string `json:"currencyDisplay"`
		}
		// The 2–1 plural form differs from either endpoint.
		return f.Locale == "cs" && start == 2 && end == 1 && nodeWitnessFixtureHasResolved(f) &&
			json.Unmarshal(f.Options, &options) == nil && options.Style == style && sharedRangePart(f, style) &&
			(style == "unit" && options.UnitDisplay == "long" || style == "currency" && options.CurrencyDisplay == "name")
	}
}

func negativePercentRange(f Fixture, start, end float64) bool {
	var options struct {
		Style string `json:"style"`
	}
	return start < 0 && end < 0 && start != end && nodeWitnessFixtureHasResolved(f) &&
		json.Unmarshal(f.Options, &options) == nil && options.Style == "percent" &&
		sharedRangePart(f, "minusSign") && sharedRangePart(f, "percentSign")
}

func unitCasingRejection(f Fixture) bool {
	var options map[string]string
	if f.IsSupportedLocalesOf() || f.ErrorCode != "invalid_option" || json.Unmarshal(f.Options, &options) != nil || len(options) != 2 || options["style"] != "unit" {
		return false
	}
	unit := options["unit"]
	lower := strings.ToLower(unit)
	return unit != lower && unitid.IsWellFormedUnitIdentifier(lower)
}

func dayPeriodZoneSpacing(f Fixture) bool {
	if !nodeWitnessFixtureHasExpectedPartsResolved(f) || f.ErrorCode != "" {
		return false
	}
	parts := f.ExpectedParts
	for i := 1; i+1 < len(parts); i++ {
		p := parts[i]
		if p.Type == "literal" && p.Value != "" && strings.TrimSpace(p.Value) == "" &&
			parts[i-1].Type == "dayPeriod" && parts[i-1].Value != "" && parts[i+1].Type == "timeZoneName" && parts[i+1].Value != "" {
			return true
		}
	}
	return false
}

func dateTimeStyleRange(f Fixture) bool {
	var options, resolved struct {
		Date string `json:"dateStyle"`
		Time string `json:"timeStyle"`
	}
	if f.ErrorCode != "" || f.ExpectedRange == nil || json.Unmarshal(f.Options, &options) != nil ||
		options.Date == "" || options.Time == "" || json.Unmarshal(f.ExpectedResolved, &resolved) != nil || resolved != options {
		return false
	}
	var start, end, date bool
	for _, p := range f.ExpectedRangeParts {
		if p.Value == "" {
			continue
		}
		switch p.Type {
		case "year", "month", "day":
			date = date || p.Source == "shared"
		case "hour", "minute", "second":
			start = start || p.Source == "startRange"
			end = end || p.Source == "endRange"
		}
	}
	return date && start && end
}

func hourCyclePrecedence(f Fixture) bool {
	if !nodeWitnessFixtureHasExpectedPartsResolved(f) || f.ErrorCode != "" {
		return false
	}
	var options, resolved struct {
		Hour12    *bool  `json:"hour12"`
		HourCycle string `json:"hourCycle"`
	}
	if json.Unmarshal(f.Options, &options) != nil || json.Unmarshal(f.ExpectedResolved, &resolved) != nil {
		return false
	}
	if options.Hour12 == nil || resolved.Hour12 == nil || *options.Hour12 != *resolved.Hour12 {
		return false
	}
	// The requested cycle must be valid and visibly overridden.
	if options.HourCycle == resolved.HourCycle || !slices.Contains([]string{"h11", "h12", "h23", "h24"}, options.HourCycle) {
		return false
	}
	if *options.Hour12 {
		return resolved.HourCycle == "h11" || resolved.HourCycle == "h12"
	}
	return resolved.HourCycle == "h23" || resolved.HourCycle == "h24"
}

// The locale runner passes input to the constructor. A firstDayOfWeek option
// would mask the extension, so these witnesses must use the tag alone.
func mondayWeekInfo(tag string) func(Fixture) bool {
	return nodeWitnessFixtureMatcherForFeature(nodeSourceLocaleInfo, nodeFeatureWeekInfo, func(f Fixture) bool {
		var input string
		var options map[string]any
		var week struct {
			FirstDay int `json:"firstDay"`
		}
		return f.ErrorCode == "" && json.Unmarshal(f.Input, &input) == nil && strings.EqualFold(input, tag) &&
			json.Unmarshal(f.Options, &options) == nil && len(options) == 0 &&
			json.Unmarshal(f.ExpectedResolved, &week) == nil && week.FirstDay == 1
	})
}

func contextualConjunction(source nodeWitnessSourceSuffix, locale, next, connector string) func(Fixture) bool {
	return nodeWitnessFixtureMatcher(source, func(f Fixture) bool {
		var input []string
		var options struct {
			Type string `json:"type"`
		}
		return f.Locale == locale && f.Expected != nil && f.ErrorCode == "" &&
			json.Unmarshal(f.Options, &options) == nil && options.Type == "conjunction" &&
			json.Unmarshal(f.Input, &input) == nil && len(input) == 2 && strings.EqualFold(input[1], next) &&
			slices.Contains(f.ExpectedParts, Part{Type: "literal", Value: connector})
	})
}

func offsetTimeZoneExpected(feature nodeFixtureFeature, zone string) func(Fixture) bool {
	return nodeWitnessFixtureMatcherForFeature(nodeSourceDateTimeFormatEdge, feature, func(f Fixture) bool {
		var options, resolved struct {
			TimeZone string `json:"timeZone"`
		}
		return nodeWitnessFixtureHasExpectedPartsResolved(f) && f.ErrorCode == "" &&
			json.Unmarshal(f.Options, &options) == nil && options.TimeZone == zone &&
			json.Unmarshal(f.ExpectedResolved, &resolved) == nil && resolved.TimeZone == zone
	})
}

func relativeAutoLiteral(f Fixture) bool {
	var options struct {
		Numeric string `json:"numeric"`
	}
	var input struct {
		Unit  string  `json:"unit"`
		Value float64 `json:"value"`
	}
	// This locale has a direct literal for yesterday. Other auto inputs can
	// fall through to the same numeric pattern as numeric=always.
	return f.Expected != nil && f.ErrorCode == "" && f.Locale == "en-US" &&
		json.Unmarshal(f.Options, &options) == nil && options.Numeric == "auto" &&
		json.Unmarshal(f.Input, &input) == nil && input.Unit == "day" && input.Value == -1
}

func nodeWitnessFixtureHasExpected(f Fixture) bool {
	return f.Expected != nil
}

func nodeWitnessFixtureHasExpectedPartsResolved(f Fixture) bool {
	return nodeWitnessFixtureHasExpected(f) &&
		len(f.ExpectedParts) > 0 &&
		nodeWitnessFixtureHasResolved(f)
}

func nodeWitnessFixtureHasRangePartsResolved(f Fixture) bool {
	return len(f.ExpectedRangeParts) > 0 && nodeWitnessFixtureHasResolved(f)
}

func nodeWitnessFixtureHasExpectedRangeParts(f Fixture) bool {
	return f.ExpectedRange != nil && len(f.ExpectedRangeParts) > 0
}

func nodeWitnessFixtureHasResolved(f Fixture) bool {
	return len(f.ExpectedResolved) > 0
}
