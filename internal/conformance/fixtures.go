package conformance

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var (
	errMixedFixtureSources  = errors.New("mixed fixture sources")
	errMissingFixtureField  = errors.New("missing fixture field")
	errInvalidDateTimeInput = errors.New("invalid datetime input")
	errDuplicateFixtureID   = errors.New("duplicate fixture id")
	errInvalidErrorFixture  = errors.New("invalid error fixture file")
	errFixtureSourceDir     = errors.New("fixture source directory mismatch")
	errInvalidFixtureShape  = errors.New("invalid fixture shape")
)

type Fixture struct {
	ID                 string         `json:"id"`
	Source             string         `json:"source"`
	Locale             string         `json:"locale"`
	Feature            string         `json:"feature,omitempty"`
	Options            jsontext.Value `json:"options"`
	Input              jsontext.Value `json:"input"`
	Expected           *string        `json:"expected,omitzero"`
	ExpectedOK         *bool          `json:"expectedOk,omitempty"`
	ExpectedLocales    []string       `json:"expectedLocales,omitzero"`
	ExpectedParts      []Part         `json:"expectedParts,omitzero"`
	ExpectedRange      *string        `json:"expectedRange,omitzero"`
	ExpectedRangeParts []RangePart    `json:"expectedRangeParts,omitzero"`
	ExpectedResolved   jsontext.Value `json:"expectedResolvedOptions,omitzero"`
	ErrorCode          string         `json:"errorCode,omitempty"`
}

// FeatureSupportedLocalesOf is the conformance fixture feature for
// Intl.<Constructor>.supportedLocalesOf behavior.
const FeatureSupportedLocalesOf = "supportedLocalesOf"

// IsSupportedLocalesOf reports whether the fixture exercises supportedLocalesOf.
func (f Fixture) IsSupportedLocalesOf() bool {
	return f.Feature == FeatureSupportedLocalesOf
}

func (f Fixture) hasDisplayNameLookup() bool {
	return (f.Feature == "" || f.Feature == "of") && f.Expected != nil && f.ExpectedOK != nil && f.ErrorCode == ""
}

// OptionFields returns the options consumed by this operation, preserving null and zero.
func (f Fixture) OptionFields(t testing.TB) map[string]jsontext.Value {
	t.Helper()

	var fields map[string]jsontext.Value
	if err := json.Unmarshal(f.Options, &fields); err != nil {
		t.Fatalf("fixture %s: options: %v", f.ID, err)
	}
	if f.IsSupportedLocalesOf() {
		maps.DeleteFunc(fields, func(key string, _ jsontext.Value) bool { return key != "localeMatcher" })
	}
	return fields
}

// DigitOptions holds the integer options shared by NumberFormat and PluralRules.
type DigitOptions struct {
	MinimumIntegerDigits     int
	MinimumFractionDigits    *int
	MaximumFractionDigits    *int
	MinimumSignificantDigits int
	MaximumSignificantDigits int
	RoundingIncrement        int
}

// DigitOptions rejects explicit values the constructors would treat as omitted.
func (f Fixture) DigitOptions(t testing.TB, fields map[string]jsontext.Value) DigitOptions {
	t.Helper()
	integer := func(key string) *int {
		t.Helper()
		raw, ok := fields[key]
		if !ok {
			return nil
		}
		var n int
		if raw.Kind() != jsontext.KindNumber || json.Unmarshal(raw, &n) != nil {
			t.Fatalf("fixture %s: options.%s must be an integer, got %s", f.ID, key, raw)
		}
		return &n
	}
	nonzero := func(key string) int {
		t.Helper()
		n := integer(key)
		if n == nil {
			return 0
		}
		if *n == 0 {
			t.Fatalf("fixture %s: options.%s must be a nonzero integer", f.ID, key)
		}
		return *n
	}
	return DigitOptions{
		MinimumIntegerDigits:     nonzero("minimumIntegerDigits"),
		MinimumFractionDigits:    integer("minimumFractionDigits"),
		MaximumFractionDigits:    integer("maximumFractionDigits"),
		MinimumSignificantDigits: nonzero("minimumSignificantDigits"),
		MaximumSignificantDigits: nonzero("maximumSignificantDigits"),
		RoundingIncrement:        nonzero("roundingIncrement"),
	}
}

// RequiredExpected returns the fixture's expected string output.
func (f Fixture) RequiredExpected(t testing.TB) string {
	t.Helper()

	if f.Expected == nil {
		t.Fatal("fixture expected is required")
	}
	return *f.Expected
}

type Part struct {
	Type  string `json:"type"`
	Value string `json:"value"`
	Unit  string `json:"unit,omitempty"`
}

type RangePart struct {
	Type   string `json:"type"`
	Value  string `json:"value"`
	Source string `json:"source"`
}

type fixtureField string

const (
	fixtureFieldID      fixtureField = "id"
	fixtureFieldSource  fixtureField = "source"
	fixtureFieldLocale  fixtureField = "locale"
	fixtureFieldOptions fixtureField = "options"
	fixtureFieldInput   fixtureField = "input"
)

type fixtureSourceKind string

const (
	fixtureSourceUnknown  fixtureSourceKind = ""
	fixtureSourceManual   fixtureSourceKind = "manual"
	fixtureSourceFormatJS fixtureSourceKind = "formatjs"
	fixtureSourceNode     fixtureSourceKind = "node"
)

const (
	nodeFixtureDirPrefix    = "node-v"
	nodeFixtureSourcePrefix = "node:v"
)

func LoadFixtures(root string) ([]Fixture, error) {
	var fixtures []Fixture
	seen := make(map[string]string)
	base := conformanceFixturesPath(root)
	validateDateTimeInputs := filepath.Base(filepath.Clean(root)) == "datetimeformat"
	if _, err := os.Stat(base); err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	fixtureFS := os.DirFS(base)
	err := fs.WalkDir(fixtureFS, ".", func(rel string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(rel) != ".json" {
			return nil
		}
		path := filepath.Join(base, rel)
		data, err := fs.ReadFile(fixtureFS, rel)
		if err != nil {
			return err
		}
		fileFixtures, err := decodeFixtures(path, data)
		if err != nil {
			return err
		}
		if err := validateFixtureFile(path, rel, fileFixtures, validateDateTimeInputs); err != nil {
			return err
		}
		for _, fixture := range fileFixtures {
			if previous, ok := seen[fixture.ID]; ok {
				return fmt.Errorf("fixture %q in %s and %s: %w", fixture.ID, previous, path, errDuplicateFixtureID)
			}
			seen[fixture.ID] = path
		}
		fixtures = append(fixtures, fileFixtures...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return fixtures, nil
}

func decodeFixtures(path string, data []byte) ([]Fixture, error) {
	if jsontext.Value(data).Kind() != '[' {
		return nil, fmt.Errorf("%s: fixtures must be an array: %w", path, errInvalidFixtureShape)
	}
	var fixtures []Fixture
	if err := json.Unmarshal(data, &fixtures, json.RejectUnknownMembers(true)); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	// Typed pointers and slices preserve empty values, but null and omission
	// both decode to nil. Check explicit nulls before using typed presence.
	var records []map[string]jsontext.Value
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for i, record := range records {
		for field, value := range record {
			if field != "input" && value.Kind() == 'n' {
				return nil, fmt.Errorf("%s: fixture %q field %q must not be null: %w", path, fixtures[i].ID, field, errInvalidFixtureShape)
			}
			if field == "expectedParts" || field == "expectedRangeParts" {
				if err := validatePartFields(field, value); err != nil {
					return nil, fmt.Errorf("%s: fixture %q: %w", path, fixtures[i].ID, err)
				}
			}
		}
	}
	return fixtures, nil
}

// An empty element still requires an explicit string value.
func validatePartFields(field string, value jsontext.Value) error {
	var parts []map[string]*string
	if err := json.Unmarshal(value, &parts); err != nil {
		return err
	}
	required := []string{"type", "value"}
	if field == "expectedRangeParts" {
		required = append(required, "source")
	}
	for i, part := range parts {
		for _, key := range required {
			if part[key] == nil {
				return fmt.Errorf("%s[%d].%s must be a string: %w", field, i, key, errInvalidFixtureShape)
			}
		}
	}
	return nil
}

func fixturesByID(fixtures []Fixture) map[string]Fixture {
	byID := make(map[string]Fixture, len(fixtures))
	for _, fixture := range fixtures {
		byID[fixture.ID] = fixture
	}
	return byID
}

func validateFixtureFile(path, rel string, fixtures []Fixture, validateDateTimeInputs bool) error {
	fileSource := ""
	inErrorsFile := filepath.Base(path) == "errors.json"
	for _, fixture := range fixtures {
		if err := validateFixture(path, rel, fixture, inErrorsFile, validateDateTimeInputs); err != nil {
			return err
		}
		if fileSource == "" {
			fileSource = fixture.Source
			continue
		}
		if fixture.Source != fileSource {
			return fmt.Errorf("%s: mixed sources %q and %q: %w", path, fileSource, fixture.Source, errMixedFixtureSources)
		}
	}
	return nil
}

func validateFixture(path, rel string, fixture Fixture, inErrorsFile bool, validateDateTimeInputs bool) error {
	if err := validateFixtureShape(path, fixture); err != nil {
		return err
	}
	if err := validateFixtureSourceDirectory(path, rel, fixture); err != nil {
		return err
	}
	if err := validateErrorFixtureFile(path, fixture, inErrorsFile); err != nil {
		return err
	}
	if !validateDateTimeInputs {
		return nil
	}
	return validateDateTimeInput(path, fixture)
}

func validateFixtureShape(path string, fixture Fixture) error {
	if field := missingFixtureField(fixture); field != "" {
		return fmt.Errorf("%s: missing required field %q: %w", path, field, errMissingFixtureField)
	}
	if fixture.Options.Kind() != '{' {
		return fmt.Errorf("%s: fixture %q options must be an object: %w", path, fixture.ID, errInvalidFixtureShape)
	}
	if fixture.ExpectedResolved != nil && fixture.ExpectedResolved.Kind() != '{' {
		return fmt.Errorf("%s: fixture %q expectedResolvedOptions must be an object: %w", path, fixture.ID, errInvalidFixtureShape)
	}
	if fixture.ErrorCode == "" {
		var missing string
		switch {
		case (fixture.Feature == "format" || fixture.Feature == "select" || fixture.Feature == "selectRange") && fixture.Expected == nil:
			missing = "expected"
		case fixture.Feature == "formatRange" && fixture.ExpectedRange == nil:
			missing = "expectedRange"
		case fixture.Feature == "formatToParts" && fixture.ExpectedParts == nil:
			missing = "expectedParts"
		case fixture.Feature == "formatRangeToParts" && fixture.ExpectedRangeParts == nil:
			missing = "expectedRangeParts"
		}
		if missing != "" {
			return fmt.Errorf("%s: fixture %q requires %s: %w", path, fixture.ID, missing, errInvalidFixtureShape)
		}
	}
	if !fixtureHasExpectation(fixture) {
		return fmt.Errorf("%s: fixture %q has no expectation or errorCode: %w", path, fixture.ID, errInvalidFixtureShape)
	}
	return nil
}

func missingFixtureField(fixture Fixture) fixtureField {
	switch {
	case fixture.ID == "":
		return fixtureFieldID
	case fixture.Source == "":
		return fixtureFieldSource
	case fixture.Locale == "":
		return fixtureFieldLocale
	case fixture.Options == nil:
		return fixtureFieldOptions
	case fixture.Input == nil:
		return fixtureFieldInput
	default:
		return ""
	}
}

func validateFixtureSourceDirectory(path, rel string, fixture Fixture) error {
	sourceDir, _, _ := strings.Cut(filepath.ToSlash(rel), "/")
	if fixtureSourceMatchesDirectory(sourceDir, fixture) {
		return nil
	}
	return fmt.Errorf("%s: fixture %q source %q does not match conformance source directory %q: %w", path, fixture.ID, fixture.Source, sourceDir, errFixtureSourceDir)
}

func fixtureSourceMatchesDirectory(sourceDir string, fixture Fixture) bool {
	kind := fixtureSourceKindOf(fixture.Source)
	switch {
	case sourceDir == string(fixtureSourceManual):
		return kind == fixtureSourceManual
	case sourceDir == string(fixtureSourceFormatJS):
		return kind == fixtureSourceFormatJS
	case kind == fixtureSourceNode:
		return strings.HasPrefix(sourceDir, nodeFixtureDirPrefix) && nodeFixtureMatchesDirectory(sourceDir, fixture)
	case sourceDir == string(fixtureSourceNode) || strings.HasPrefix(sourceDir, nodeFixtureDirPrefix):
		return false
	default:
		return true
	}
}

func nodeFixtureMatchesDirectory(sourceDir string, fixture Fixture) bool {
	version := strings.TrimPrefix(sourceDir, nodeFixtureDirPrefix)
	if version == "" || strings.Trim(version, "0123456789") != "" {
		return false
	}
	sourcePrefix := nodeFixtureSourcePrefix + version
	return strings.Contains(fixture.ID, "-"+sourceDir+"-") &&
		(strings.HasPrefix(fixture.Source, sourcePrefix+".") || strings.HasPrefix(fixture.Source, sourcePrefix+":"))
}

func fixtureSourceKindOf(source string) fixtureSourceKind {
	switch {
	case source == string(fixtureSourceManual) || strings.HasPrefix(source, string(fixtureSourceManual)+":"):
		return fixtureSourceManual
	case strings.HasPrefix(source, string(fixtureSourceFormatJS)+":"):
		return fixtureSourceFormatJS
	case strings.HasPrefix(source, string(fixtureSourceNode)+":"):
		return fixtureSourceNode
	default:
		return fixtureSourceUnknown
	}
}

func fixtureHasExpectation(fixture Fixture) bool {
	return fixture.Expected != nil ||
		fixture.ExpectedOK != nil ||
		fixture.ExpectedLocales != nil ||
		fixture.ExpectedParts != nil ||
		fixture.ExpectedRange != nil ||
		fixture.ExpectedRangeParts != nil ||
		len(fixture.ExpectedResolved) > 0 ||
		fixture.ErrorCode != ""
}

func validateErrorFixtureFile(path string, fixture Fixture, inErrorsFile bool) error {
	if fixture.ErrorCode != "" && !inErrorsFile {
		return fmt.Errorf("%s: fixture %q has errorCode outside errors.json: %w", path, fixture.ID, errInvalidErrorFixture)
	}
	if inErrorsFile && fixture.ErrorCode == "" {
		return fmt.Errorf("%s: fixture %q in errors.json missing errorCode: %w", path, fixture.ID, errInvalidErrorFixture)
	}
	return nil
}

func validateDateTimeInput(path string, fixture Fixture) error {
	var value any
	if err := json.Unmarshal(fixture.Input, &value); err != nil {
		return fmt.Errorf("%s: fixture %q input: %w", path, fixture.ID, err)
	}
	switch input := value.(type) {
	case string:
		if isRFC3339String(input) {
			return nil
		}
	case map[string]any:
		if isRFC3339Range(input) {
			return nil
		}
	}
	return fmt.Errorf("%s: fixture %q datetime input must be an ISO-8601 string: %w", path, fixture.ID, errInvalidDateTimeInput)
}

func isRFC3339String(value string) bool {
	_, err := time.Parse(time.RFC3339, value)
	return err == nil
}

func isRFC3339Range(input map[string]any) bool {
	start, hasStart := input["start"].(string)
	end, hasEnd := input["end"].(string)
	return hasStart && hasEnd && isRFC3339String(start) && isRFC3339String(end)
}

func ValidateFixtureRoots(roots []string) error {
	seen := map[string]string{}
	for _, root := range roots {
		suite, err := loadRunSuite(root)
		if err != nil {
			return err
		}
		for _, fixture := range suite.fixtures {
			if previous := seen[fixture.ID]; previous != "" {
				return fmt.Errorf("duplicate fixture id %q in %s and %s: %w", fixture.ID, previous, root, errDuplicateFixtureID)
			}
			seen[fixture.ID] = root
		}
	}
	return nil
}
