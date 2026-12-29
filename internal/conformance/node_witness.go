package conformance

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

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
		requiredNodeTopic("locale", "smoke canonicalization/maximize", nodeWitnessHasExpected(nodeSourceLocale)),
		requiredNodeTopic("locale", "Unicode extension canonicalization", nodeWitnessHasExpectedForFeature(nodeSourceLocaleCanonicalization, nodeFeatureCanonicalize)),
		requiredNodeTopic("locale", "rg week-info override", mondayWeekInfo("en-US-u-rg-gbzzzz")),
		requiredNodeTopic("locale", "sd week-info region", mondayWeekInfo("und-u-sd-gbeng")),
		requiredNodeTopic("locale", "fw week-info override", mondayWeekInfo("en-US-u-fw-mon")),
		requiredNodeTopic("locale", "constructor error/refusal", nodeWitnessHasError(nodeSourceLocaleErrors)),
		requiredNodeTopic("numberformat", "smoke format", nodeWitnessHasExpected(nodeSourceNumberFormat)),
		requiredNodeTopic("numberformat", "resolved-options branches", nodeWitnessHasResolved(nodeSourceNumberFormatResolvedOptions)),
		requiredNodeTopic("numberformat", "constructor error/refusal", nodeWitnessHasError(nodeSourceNumberFormatErrors)),
		requiredNodeTopic("numberformat", "unit casing rejection", nodeWitnessFixtureMatcher(nodeSourceNumberFormatErrors, unitCasingRejection)),
		requiredNodeTopic("numberformat", "negative zero edge", nodeWitnessFixtureMatcher(nodeSourceNumberFormatEdge, negativeZeroSign)),
		requiredNodeTopic("numberformat", "rounding increment edge", numberEdgeExpected("rounding-increment")),
		requiredNodeTopic("numberformat", "rounding priority edge", numberEdgeExpected("rounding-priority")),
		requiredNodeTopic("numberformat", "compact plural edge", numberEdgeExpected("compact-plural")),
		requiredNodeTopic("numberformat", "range collapse edge", nodeWitnessHasExpectedRangePartsForID(nodeSourceNumberFormatEdge, "range-collapse")),
		requiredNodeTopic("numberformat", "Czech plural-range unit", nodeWitnessHasExpectedRangePartsResolvedForID(nodeSourceNumberFormatEdge, "czech-plural-range-unit")),
		requiredNodeTopic("numberformat", "Czech plural-range currency name", nodeWitnessHasExpectedRangePartsResolvedForID(nodeSourceNumberFormatEdge, "czech-plural-range-currency-name")),
		requiredNodeTopic("numberformat", "negative percent range affixes", nodeWitnessHasExpectedRangePartsResolvedForID(nodeSourceNumberFormatEdge, "negative-percent-range-affixes")),
		requiredNodeTopic("datetimeformat", "smoke format", nodeWitnessHasExpected(nodeSourceDateTimeFormat)),
		requiredNodeTopic("datetimeformat", "constructor error/refusal", nodeWitnessHasError(nodeSourceDateTimeFormatErrors)),
		requiredNodeTopic("datetimeformat", "calendar option rejection", nodeWitnessHasErrorForID(nodeSourceDateTimeFormatErrors, "calendar")),
		requiredNodeTopic("datetimeformat", "offset timezone edge", offsetTimeZoneExpected("offsetTimeZone", "+05:30")),
		requiredNodeTopic("datetimeformat", "offset timezone boundary", offsetTimeZoneExpected("offsetTimeZoneBoundary", "+23:59")),
		requiredNodeTopic("datetimeformat", "day-period time-zone-name spacing", dateTimeEdgeExpected("day-period-time-zone-name-spacing")),
		requiredNodeTopic("datetimeformat", "hour12/hourCycle precedence", nodeWitnessFixtureMatcher(nodeSourceDateTimeFormatEdge, hourCyclePrecedence)),
		requiredNodeTopic("datetimeformat", "dateStyle/timeStyle range parts", nodeWitnessHasExpectedRangePartsResolvedForID(nodeSourceDateTimeFormatEdge, "date-time-style-range-parts")),
		requiredNodeTopic("datetimeformat", "range parts", nodeWitnessHasRangePartsResolved(nodeSourceDateTimeFormatDeepContract)),
		requiredNodeTopic("datetimeformat", "time-zone name parts", nodeWitnessHasPartsResolvedForFeature(nodeSourceDateTimeFormatDeepContract, nodeFeatureTimeZoneName)),
		requiredNodeTopic("pluralrules", "smoke select", nodeWitnessHasExpectedForFeature(nodeSourcePluralRules, nodeFeatureSelect)),
		requiredNodeTopic("pluralrules", "constructor error/refusal", nodeWitnessHasError(nodeSourcePluralRulesErrors)),
		requiredNodeTopic("listformat", "smoke format", nodeWitnessHasExpected(nodeSourceListFormat)),
		requiredNodeTopic("listformat", "constructor error/refusal", nodeWitnessHasError(nodeSourceListFormatErrors)),
		requiredNodeTopic("listformat", "contextual spanish conjunction", contextualConjunction(nodeSourceListFormatSpanish, "es", "iglesia", " e ")),
		requiredNodeTopic("listformat", "contextual hebrew conjunction", contextualConjunction(nodeSourceListFormatHebrew, "he", "B", " ו-")),
		requiredNodeTopic("relativetimeformat", "numeric auto literal", nodeWitnessFixtureMatcher(nodeSourceRelativeTimeFormat, relativeAutoLiteral)),
		requiredNodeTopic("relativetimeformat", "constructor error/refusal", nodeWitnessHasError(nodeSourceRelativeTimeFormatErrors)),
		requiredNodeTopic("durationformat", "smoke format", nodeWitnessHasExpected(nodeSourceDurationFormat)),
		requiredNodeTopic("durationformat", "constructor error/refusal", nodeWitnessHasError(nodeSourceDurationFormatErrors)),
		requiredNodeTopic("durationformat", "digital parts and resolved options", nodeWitnessHasPartsResolved(nodeSourceDurationFormatDigital)),
		requiredNodeTopic("displaynames", "smoke display name lookup", nodeWitnessHasDisplayNameLookup(nodeSourceDisplayNames)),
		requiredNodeTopic("displaynames", "constructor error/refusal", nodeWitnessHasError(nodeSourceDisplayNamesErrors)),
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

func nodeWitnessFixtureMatcherForID(suffix nodeWitnessSourceSuffix, idPart string, match nodeWitnessFixturePredicate) func(Fixture) bool {
	return func(f Fixture) bool {
		return nodeWitnessSourceMatches(f.Source, suffix) && strings.Contains(f.ID, idPart) && match(f)
	}
}

func nodeWitnessHasExpected(suffix nodeWitnessSourceSuffix) func(Fixture) bool {
	return nodeWitnessFixtureMatcher(suffix, nodeWitnessFixtureHasExpected)
}

func nodeWitnessHasExpectedForFeature(suffix nodeWitnessSourceSuffix, feature nodeFixtureFeature) func(Fixture) bool {
	return nodeWitnessFixtureMatcherForFeature(suffix, feature, nodeWitnessFixtureHasExpected)
}

func nodeWitnessHasError(suffix nodeWitnessSourceSuffix) func(Fixture) bool {
	return nodeWitnessFixtureMatcher(suffix, nodeWitnessFixtureHasError)
}

func nodeWitnessHasErrorForID(suffix nodeWitnessSourceSuffix, idPart string) func(Fixture) bool {
	return nodeWitnessFixtureMatcherForID(suffix, idPart, nodeWitnessFixtureHasError)
}

func nodeWitnessHasDisplayNameLookup(suffix nodeWitnessSourceSuffix) func(Fixture) bool {
	return nodeWitnessFixtureMatcher(suffix, nodeWitnessFixtureHasDisplayNameLookup)
}

func nodeWitnessHasResolved(suffix nodeWitnessSourceSuffix) func(Fixture) bool {
	return nodeWitnessFixtureMatcher(suffix, nodeWitnessFixtureHasResolved)
}

func nodeWitnessHasExpectedRangePartsForID(suffix nodeWitnessSourceSuffix, idPart string) func(Fixture) bool {
	return nodeWitnessFixtureMatcherForID(suffix, idPart, nodeWitnessFixtureHasExpectedRangeParts)
}

func nodeWitnessHasExpectedRangePartsResolvedForID(suffix nodeWitnessSourceSuffix, idPart string) func(Fixture) bool {
	return nodeWitnessFixtureMatcherForID(suffix, idPart, nodeWitnessFixtureHasExpectedRangePartsResolved)
}

func nodeWitnessHasPartsResolved(suffix nodeWitnessSourceSuffix) func(Fixture) bool {
	return nodeWitnessFixtureMatcher(suffix, nodeWitnessFixtureHasPartsResolved)
}

func nodeWitnessHasPartsResolvedForFeature(suffix nodeWitnessSourceSuffix, feature nodeFixtureFeature) func(Fixture) bool {
	return nodeWitnessFixtureMatcherForFeature(suffix, feature, nodeWitnessFixtureHasPartsResolved)
}

func nodeWitnessHasRangePartsResolved(suffix nodeWitnessSourceSuffix) func(Fixture) bool {
	return nodeWitnessFixtureMatcher(suffix, nodeWitnessFixtureHasRangePartsResolved)
}

func numberEdgeExpected(idPart string) func(Fixture) bool {
	return nodeWitnessHasExpectedPartsResolved(nodeSourceNumberFormatEdge, idPart)
}

func negativeZeroSign(f Fixture) bool {
	var options struct {
		SignDisplay string `json:"signDisplay"`
	}
	return nodeWitnessFixtureHasExpectedPartsResolved(f) && f.ErrorCode == "" &&
		(string(f.Input) == `"-0"` || string(f.Input) == "-0") &&
		json.Unmarshal(f.Options, &options) == nil && options.SignDisplay == "auto" &&
		slices.ContainsFunc(f.ExpectedParts, func(p Part) bool { return p.Type == "minusSign" && p.Value != "" })
}

func unitCasingRejection(f Fixture) bool {
	var options struct {
		Style string `json:"style"`
		Unit  string `json:"unit"`
	}
	if f.ErrorCode != "invalid_option" || json.Unmarshal(f.Options, &options) != nil || options.Style != "unit" {
		return false
	}
	lower := strings.ToLower(options.Unit)
	return options.Unit != lower && unitid.IsWellFormedUnitIdentifier(lower)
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

func dateTimeEdgeExpected(idPart string) func(Fixture) bool {
	return nodeWitnessHasExpectedPartsResolved(nodeSourceDateTimeFormatEdge, idPart)
}

func nodeWitnessHasExpectedPartsResolved(suffix nodeWitnessSourceSuffix, idPart string) func(Fixture) bool {
	return nodeWitnessFixtureMatcherForID(suffix, idPart, nodeWitnessFixtureHasExpectedPartsResolved)
}

func nodeWitnessFixtureHasExpected(f Fixture) bool {
	return f.Expected != nil
}

func nodeWitnessFixtureHasError(f Fixture) bool {
	return f.ErrorCode != ""
}

func nodeWitnessFixtureHasDisplayNameLookup(f Fixture) bool {
	return f.Expected != nil && f.ExpectedOK != nil
}

func nodeWitnessFixtureHasPartsResolved(f Fixture) bool {
	return len(f.ExpectedParts) > 0 && nodeWitnessFixtureHasResolved(f)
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

func nodeWitnessFixtureHasExpectedRangePartsResolved(f Fixture) bool {
	return nodeWitnessFixtureHasExpectedRangeParts(f) && nodeWitnessFixtureHasResolved(f)
}

func nodeWitnessFixtureHasResolved(f Fixture) bool {
	return len(f.ExpectedResolved) > 0
}
