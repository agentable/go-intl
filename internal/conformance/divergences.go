package conformance

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

var (
	errUnknownDivergence           = errors.New("unknown divergence id")
	errMissingPackageRoot          = errors.New("missing package root")
	errDuplicateDivergenceID       = errors.New("duplicate divergence id")
	errDuplicateDivergenceField    = errors.New("duplicate divergence field")
	errUnknownDivergenceField      = errors.New("unknown divergence field")
	errMalformedDivergenceLine     = errors.New("malformed divergence line")
	errMissingDivergenceField      = errors.New("missing divergence field")
	errInvalidDivergenceStatus     = errors.New("invalid divergence status")
	errInvalidDivergenceReviewDate = errors.New("invalid divergence review date")
	errDivergenceOwnerMismatch     = errors.New("divergence owner mismatch")
	errDivergenceSourceMismatch    = errors.New("divergence source mismatch")
	errMissingDivergenceWitness    = errors.New("missing divergence witness")
	errUnknownDivergenceWitness    = errors.New("unknown divergence witness")
	errInvalidDivergenceWitness    = errors.New("invalid divergence witness")
)

type missingDivergenceFieldError struct {
	Path  string
	ID    string
	Field divergenceField
}

func (e *missingDivergenceFieldError) Error() string {
	return fmt.Sprintf("%s: divergence id %q missing %s: %v", e.Path, e.ID, e.Field, errMissingDivergenceField)
}

func (e *missingDivergenceFieldError) Unwrap() error {
	return errMissingDivergenceField
}

type divergenceField string

const (
	divergenceFieldID             divergenceField = "id"
	divergenceFieldStatus         divergenceField = "status"
	divergenceFieldSource         divergenceField = "source"
	divergenceFieldOwner          divergenceField = "owner"
	divergenceFieldReason         divergenceField = "reason"
	divergenceFieldNativeWitness  divergenceField = "native_witness"
	divergenceFieldAdoptedFixture divergenceField = "adopted_fixture"
	divergenceFieldReviewAfter    divergenceField = "review_after"
	divergenceFieldRemovalPath    divergenceField = "removal_path"
)

type divergenceStatus string

const (
	divergenceStatusAccepted divergenceStatus = "accepted"
	divergenceStatusResolved divergenceStatus = "resolved"
)

func loadDivergenceIDs(path string) (map[string]struct{}, error) {
	entries, err := loadActiveDivergences(path)
	if err != nil {
		return nil, err
	}
	ids := make(map[string]struct{}, len(entries))
	for id := range entries {
		ids[id] = struct{}{}
	}
	return ids, nil
}

func loadActiveDivergences(path string) (map[string]divergenceEntry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]divergenceEntry{}, nil
		}
		return nil, err
	}
	entries := map[string]divergenceEntry{}
	seen := map[string]struct{}{}
	current := divergenceEntry{}
	currentFields := map[divergenceField]struct{}{}
	started := false
	flush := func() error {
		if !started {
			current = divergenceEntry{}
			return nil
		}
		if err := addActiveDivergence(path, entries, seen, current); err != nil {
			return err
		}
		current = divergenceEntry{}
		currentFields = map[divergenceField]struct{}{}
		started = false
		return nil
	}
	lineNumber := 0
	for line := range strings.SplitSeq(string(data), "\n") {
		lineNumber++
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			return nil, fmt.Errorf("%s:%d: %q: %w", path, lineNumber, line, errMalformedDivergenceLine)
		}
		field := divergenceField(strings.TrimSpace(key))
		if !knownDivergenceField(field) {
			return nil, fmt.Errorf("%s:%d: field %q: %w", path, lineNumber, key, errUnknownDivergenceField)
		}
		value = strings.TrimSpace(value)
		if field == divergenceFieldID && started {
			if err := flush(); err != nil {
				return nil, err
			}
		}
		if _, ok := currentFields[field]; ok {
			return nil, fmt.Errorf("%s:%d: divergence id %q field %q: %w", path, lineNumber, current.ID, field, errDuplicateDivergenceField)
		}
		if field != divergenceFieldID && !started {
			return nil, &missingDivergenceFieldError{Path: path, Field: divergenceFieldID}
		}
		started = true
		currentFields[field] = struct{}{}
		switch field {
		case divergenceFieldID:
			current.ID = value
		case divergenceFieldStatus:
			current.Status = divergenceStatus(value)
		case divergenceFieldSource:
			current.Source = value
		case divergenceFieldOwner:
			current.Owner = value
		case divergenceFieldReason:
			current.Reason = value
		case divergenceFieldNativeWitness:
			current.NativeWitness = value
		case divergenceFieldAdoptedFixture:
			current.AdoptedFixture = value
		case divergenceFieldReviewAfter:
			current.ReviewAfter = value
		case divergenceFieldRemovalPath:
			current.RemovalPath = value
		}
	}
	if err := flush(); err != nil {
		return nil, err
	}
	return entries, nil
}

func knownDivergenceField(field divergenceField) bool {
	switch field {
	case divergenceFieldID,
		divergenceFieldStatus,
		divergenceFieldSource,
		divergenceFieldOwner,
		divergenceFieldReason,
		divergenceFieldNativeWitness,
		divergenceFieldAdoptedFixture,
		divergenceFieldReviewAfter,
		divergenceFieldRemovalPath:
		return true
	default:
		return false
	}
}

func addActiveDivergence(path string, entries map[string]divergenceEntry, seen map[string]struct{}, entry divergenceEntry) error {
	if _, ok := seen[entry.ID]; ok {
		return fmt.Errorf("%s: duplicate divergence id %q: %w", path, entry.ID, errDuplicateDivergenceID)
	}
	seen[entry.ID] = struct{}{}
	if field := missingDivergenceField(entry); field != "" {
		return &missingDivergenceFieldError{Path: path, ID: entry.ID, Field: field}
	}
	if entry.Status != divergenceStatusAccepted && entry.Status != divergenceStatusResolved {
		return fmt.Errorf("%s: divergence id %q status %q: %w", path, entry.ID, entry.Status, errInvalidDivergenceStatus)
	}
	if _, err := time.Parse(time.DateOnly, entry.ReviewAfter); err != nil {
		return fmt.Errorf("%s: divergence id %q review_after %q: %w", path, entry.ID, entry.ReviewAfter, errInvalidDivergenceReviewDate)
	}
	if entry.Status == divergenceStatusResolved {
		return nil
	}
	entries[entry.ID] = entry
	return nil
}

func missingDivergenceField(entry divergenceEntry) divergenceField {
	switch {
	case entry.ID == "":
		return divergenceFieldID
	case entry.Status == "":
		return divergenceFieldStatus
	case entry.Source == "":
		return divergenceFieldSource
	case entry.Owner == "":
		return divergenceFieldOwner
	case entry.Reason == "":
		return divergenceFieldReason
	case entry.ReviewAfter == "":
		return divergenceFieldReviewAfter
	case entry.RemovalPath == "":
		return divergenceFieldRemovalPath
	default:
		return ""
	}
}

type divergenceEntry struct {
	ID             string
	Source         string
	Owner          string
	Status         divergenceStatus
	Reason         string
	NativeWitness  string
	AdoptedFixture string
	ReviewAfter    string
	RemovalPath    string
}

func ValidateDivergences(root string) error {
	_, err := loadRunSuite(root)
	return err
}

func validatePackageRoot(root string) error {
	// The conformance command intentionally validates a maintainer-selected package root.
	info, err := os.Stat(root) // #nosec G703 -- inspecting the selected package root is the API contract.
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%s: %w", root, errMissingPackageRoot)
		}
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s: %w", root, errMissingPackageRoot)
	}
	return nil
}

func validateDivergenceEntries(root string, fixtures []Fixture, divergences map[string]divergenceEntry) error {
	if len(divergences) == 0 {
		return nil
	}
	path := divergenceLedgerPath(root)
	pkg := filepath.Base(root)
	index := fixturesByID(fixtures)
	var errs []error
	for _, id := range slices.Sorted(maps.Keys(divergences)) {
		entry := divergences[id]
		original, ok := index[id]
		if !ok {
			return fmt.Errorf("%s: divergence id %q does not match any fixture: %w", path, id, errUnknownDivergence)
		}
		if entry.Source != original.Source {
			return fmt.Errorf("%s: divergence id %q source %q does not match fixture source %q: %w", path, id, entry.Source, original.Source, errDivergenceSourceMismatch)
		}
		if entry.Owner != pkg {
			return fmt.Errorf("%s: divergence id %q owner %q does not match package %q: %w", path, id, entry.Owner, pkg, errDivergenceOwnerMismatch)
		}
		if err := validateDivergenceWitness(entry, original, index, divergences); err != nil {
			errs = append(errs, fmt.Errorf("%s: divergence id %q: %w", path, id, err))
		}
	}
	return errors.Join(errs...)
}

func validateDivergenceWitness(entry divergenceEntry, original Fixture, index map[string]Fixture, skipped map[string]divergenceEntry) error {
	field, id, source := divergenceFieldAdoptedFixture, entry.AdoptedFixture, fixtureSourceManual
	switch entry.Owner {
	case "datetimeformat":
		// FormatJS differences require a native observation. When Node itself
		// differs, require a manual fixture for the adopted behavior.
		if fixtureSourceKindOf(original.Source) != fixtureSourceNode {
			field, id, source = divergenceFieldNativeWitness, entry.NativeWitness, fixtureSourceNode
		}
	case "pluralrules":
		if fixtureSourceKindOf(original.Source) != fixtureSourceNode || original.Feature != "selectRange" {
			return fmt.Errorf("expected Node selectRange observation: %w", errInvalidDivergenceWitness)
		}
	case "numberformat", "relativetimeformat", "durationformat", "listformat", "locale", "displaynames":
		// These packages record the adopted behavior in independent manual fixtures.
	default:
		return fmt.Errorf("no witness rule for %s: %w", entry.Owner, errInvalidDivergenceWitness)
	}
	if id == "" {
		return fmt.Errorf("missing %s: %w", field, errMissingDivergenceWitness)
	}
	witness, ok := index[id]
	if !ok {
		return fmt.Errorf("%s %q does not match any fixture: %w", field, id, errUnknownDivergenceWitness)
	}
	if _, ok := skipped[id]; ok {
		return fmt.Errorf("%s %q is skipped: %w", field, id, errInvalidDivergenceWitness)
	}
	if fixtureSourceKindOf(witness.Source) != source {
		return fmt.Errorf("%s %q requires %s source: %w", field, id, source, errInvalidDivergenceWitness)
	}
	if original.Locale != witness.Locale || original.Feature != witness.Feature ||
		!sameFixtureJSON(original.Input, witness.Input) || !sameFixtureOptions(entry.Owner, original.Options, witness.Options) {
		return fmt.Errorf("%s %q must match the original locale, feature, input and options: %w", field, id, errInvalidDivergenceWitness)
	}
	if witness.ErrorCode != "" || !coversOperation(entry.Owner, original, witness) {
		return fmt.Errorf("%s %q must cover the original operation: %w", field, id, errInvalidDivergenceWitness)
	}
	if (entry.Owner == "numberformat" || original.ExpectedResolved != nil) && witness.ExpectedResolved == nil {
		return fmt.Errorf("%s %q requires expectedResolvedOptions: %w", field, id, errInvalidDivergenceWitness)
	}
	if matchesOriginalExpectations(original, witness) {
		return fmt.Errorf("%s %q agrees with all original expectations, review and mark the divergence resolved: %w", field, id, errInvalidDivergenceWitness)
	}
	return nil
}

// A witness may include more observations than the original reference.
func matchesOriginalExpectations(original, witness Fixture) bool {
	return (original.Expected == nil || witness.Expected != nil && *original.Expected == *witness.Expected) &&
		(original.ExpectedOK == nil || witness.ExpectedOK != nil && *original.ExpectedOK == *witness.ExpectedOK) &&
		(original.ExpectedParts == nil || slices.Equal(original.ExpectedParts, witness.ExpectedParts)) &&
		(original.ExpectedRange == nil || witness.ExpectedRange != nil && *original.ExpectedRange == *witness.ExpectedRange) &&
		(original.ExpectedRangeParts == nil || slices.Equal(original.ExpectedRangeParts, witness.ExpectedRangeParts)) &&
		(original.ExpectedResolved == nil || sameFixtureJSON(original.ExpectedResolved, witness.ExpectedResolved))
}

func coversOperation(owner string, original, witness Fixture) bool {
	if owner == "pluralrules" {
		return original.Expected != nil && witness.Expected != nil
	}
	if owner == "displaynames" {
		return original.hasDisplayNameLookup() && witness.hasDisplayNameLookup()
	}
	if owner == "locale" {
		return original.Expected != nil && witness.Expected != nil &&
			slices.Contains([]string{"canonicalize", "maximize", "minimize"}, original.Feature)
	}
	if original.ExpectedRange != nil || original.ExpectedRangeParts != nil {
		return witness.ExpectedRange != nil && len(witness.ExpectedRangeParts) > 0
	}
	// An empty list yields an explicit empty parts array.
	if owner == "listformat" && witness.Expected != nil && *witness.Expected == "" {
		return (original.Expected != nil || original.ExpectedParts != nil) && witness.ExpectedParts != nil
	}
	return (original.Expected != nil || original.ExpectedParts != nil) &&
		witness.Expected != nil && len(witness.ExpectedParts) > 0
}

func sameFixtureOptions(owner string, a, b jsontext.Value) bool {
	if owner != "datetimeformat" {
		return sameFixtureJSON(a, b)
	}
	// The DateTimeFormat suite sets the default zone to UTC.
	var left, right map[string]jsontext.Value
	if json.Unmarshal(a, &left) != nil || json.Unmarshal(b, &right) != nil {
		return false
	}
	for _, options := range []map[string]jsontext.Value{left, right} {
		if options["timeZone"] == nil {
			options["timeZone"] = jsontext.Value(`"UTC"`)
		}
	}
	return maps.EqualFunc(left, right, sameFixtureJSON)
}

func sameFixtureJSON(a, b jsontext.Value) bool {
	// Keep exact numbers and signed zero when ordering object members.
	a, b = a.Clone(), b.Clone()
	order := jsontext.ReorderRawObjects(true)
	return a.Format(order) == nil && b.Format(order) == nil && bytes.Equal(a, b)
}
