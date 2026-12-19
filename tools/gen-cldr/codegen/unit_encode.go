package codegen

import (
	"fmt"
	"maps"
	"slices"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
	"github.com/agentable/go-intl/tools/gen-cldr/extract"
)

const (
	unitPatternUnitShift    = 8
	unitPatternWidthShift   = 4
	unitPatternUnitIDMax    = 1<<8 - 1
	unitPatternLocaleTagMax = 1 << 16
	unitPatternLocaleIDMax  = unitPatternLocaleTagMax - 1
)

// encodeUnits renders the embedded payload for the unit domain with per-locale
// deduplicated lazy tables for unit patterns and per-unit patterns. Unit names
// and supported locales store strings inline so narrow queries never inflate _data.
func encodeUnits(input RuntimeInput, table *StringTable) (payloadOutput, error) {
	data := input.Units
	localeIndex := localeIndexMap(input.Locales)
	locales := sortedLocaleKeys(data)
	unitNames := sortedUnitPatternNames(data)
	unitIDs := unitPatternIDs(unitNames)

	if n := len(unitNames); n > unitPatternUnitIDMax {
		return payloadOutput{}, fmt.Errorf("unit name ID table has %d entries; the 8-bit unit field holds at most %d", n, unitPatternUnitIDMax)
	}
	if n := len(input.Locales.Tags); n > unitPatternLocaleTagMax {
		return payloadOutput{}, fmt.Errorf("locale table has %d tags; the 16-bit locale field holds at most %d", n, unitPatternLocaleTagMax)
	}

	var patternErr error
	patternIndex, patternData, err := appendDeduplicatedLocaleBlobs(locales, localeIndex, func(e *blobEncoder, locale string) {
		rows := unitPatternRowsForLocale(data[locale])
		if err := appendUint32DeltaSlice(e, rows, func(row unitPatternRow) (uint32, error) {
			return localUnitPatternKey(unitIDs, row)
		}, func(row unitPatternRow) {
			e.appendStringRef(table.Add(row.pattern))
		}); err != nil && patternErr == nil {
			patternErr = err
		}
	})
	if err != nil {
		return payloadOutput{}, err
	}
	if patternErr != nil {
		return payloadOutput{}, patternErr
	}

	var compound blobEncoder
	compoundRows := compoundUnitPatternRows(data)
	if err := appendUint32DeltaSlice(&compound, compoundRows, func(row compoundUnitPatternRow) (uint32, error) {
		return compoundUnitKeyValue(localeIndex, row)
	}, func(row compoundUnitPatternRow) {
		compound.appendStringRef(table.Add(row.pattern))
	}); err != nil {
		return payloadOutput{}, err
	}

	var perUnitErr error
	perUnitIndex, perUnitData, err := appendDeduplicatedLocaleBlobs(locales, localeIndex, func(e *blobEncoder, locale string) {
		rows := perUnitPatternRowsForLocale(data[locale])
		if err := appendUint32DeltaSlice(e, rows, func(row perUnitPatternRow) (uint32, error) {
			return localPerUnitPatternKey(unitIDs, row)
		}, func(row perUnitPatternRow) {
			e.appendStringRef(table.Add(row.pattern))
		}); err != nil && perUnitErr == nil {
			perUnitErr = err
		}
	})
	if err != nil {
		return payloadOutput{}, err
	}
	if perUnitErr != nil {
		return payloadOutput{}, perUnitErr
	}

	var names blobEncoder
	names.appendInlineStringSlice(unitNames)

	var supported blobEncoder
	supported.appendInlineStringSlice(locales)

	return renderPayloadFiles("unit", table, true,
		payloadBlob{name: "_unitPatternIndexBlob", bytes: patternIndex},
		payloadBlob{name: "_unitPatternBlob", bytes: patternData, flate: true},
		payloadBlob{name: "_compoundUnitBlob", bytes: compound.bytes()},
		payloadBlob{name: "_perUnitPatternIndexBlob", bytes: perUnitIndex},
		payloadBlob{name: "_perUnitPatternBlob", bytes: perUnitData, flate: true},
		payloadBlob{name: "_unitNameBlob", bytes: names.bytes()},
		payloadBlob{name: "_unitSupportedBlob", bytes: supported.bytes()},
	)
}

func localeIndexMap(locales extract.Locales) map[string]uint64 {
	idx := make(map[string]uint64, len(locales.Tags))
	for i, tag := range locales.Tags {
		idx[tag] = uint64(i)
	}
	return idx
}

func localUnitPatternKey(unitIDs map[string]int, row unitPatternRow) (uint32, error) {
	unitID, ok := unitIDs[row.unit]
	if !ok {
		return 0, fmt.Errorf("unit %q missing from unit ID table", row.unit)
	}
	width, ok := unitWidthOrdinal(row.width)
	if !ok {
		return 0, fmt.Errorf("unknown unit width %q", row.width)
	}
	plural, ok := unitPluralOrdinal(row.plural)
	if !ok {
		return 0, fmt.Errorf("unknown unit plural %q", row.plural)
	}
	return uint32(uint64(unitID)<<unitPatternUnitShift | width<<unitPatternWidthShift | plural), nil
}

func compoundUnitKeyValue(localeIndex map[string]uint64, row compoundUnitPatternRow) (uint32, error) {
	loc, err := localeIndexValue(localeIndex, row.locale)
	if err != nil {
		return 0, err
	}
	width, ok := unitWidthOrdinal(row.width)
	if !ok {
		return 0, fmt.Errorf("unknown unit width %q", row.width)
	}
	return uint32(loc<<unitPatternWidthShift | width), nil
}

func localPerUnitPatternKey(unitIDs map[string]int, row perUnitPatternRow) (uint32, error) {
	unitID, ok := unitIDs[row.unit]
	if !ok {
		return 0, fmt.Errorf("unit %q missing from unit ID table", row.unit)
	}
	width, ok := unitWidthOrdinal(row.width)
	if !ok {
		return 0, fmt.Errorf("unknown unit width %q", row.width)
	}
	return uint32(uint64(unitID)<<unitPatternUnitShift | width<<unitPatternWidthShift), nil
}

func unitWidthOrdinal(width string) (uint64, bool) {
	return ordinalIn(unitWidthOrder[:], width)
}

func unitPluralOrdinal(plural string) (uint64, bool) {
	return ordinalIn(unitPluralOrder[:], plural)
}

func ordinalIn(values []string, value string) (uint64, bool) {
	idx := slices.Index(values, value)
	if idx < 0 {
		return 0, false
	}
	return uint64(idx + 1), true
}

type unitPatternRow struct {
	unit    string
	width   string
	plural  string
	pattern string
}

type compoundUnitPatternRow struct {
	locale  string
	width   string
	pattern string
}

type perUnitPatternRow struct {
	unit    string
	width   string
	pattern string
}

func sortedUnitPatternNames(data extract.Units) []string {
	seen := map[string]bool{}
	for _, units := range data {
		for unit := range units {
			seen[unit] = true
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

func unitPatternIDs(names []string) map[string]int {
	ids := map[string]int{}
	for i, unit := range names {
		ids[unit] = i + 1
	}
	return ids
}

func unitPatternRowsForLocale(units cldr.Units) []unitPatternRow {
	var rows []unitPatternRow
	for _, unit := range slices.Sorted(maps.Keys(units)) {
		unitData := units[unit]
		for _, width := range unitWidthOrder[:] {
			widthPatterns := unitData.Patterns[width]
			if len(widthPatterns) == 0 {
				continue
			}
			patterns := widthPatterns[unit]
			for _, plural := range unitPluralOrder[:] {
				if pattern := patterns[plural]; pattern != "" {
					rows = append(rows, unitPatternRow{unit: unit, width: width, plural: plural, pattern: pattern})
				}
			}
		}
	}
	return rows
}

func compoundUnitPatternRows(data extract.Units) []compoundUnitPatternRow {
	var rows []compoundUnitPatternRow
	for _, locale := range sortedLocaleKeys(data) {
		compounds := compoundPatternsForLocale(data[locale])
		for _, width := range unitWidthOrder[:] {
			if pattern := compounds[width]; pattern != "" {
				rows = append(rows, compoundUnitPatternRow{locale: locale, width: width, pattern: pattern})
			}
		}
	}
	return rows
}

func perUnitPatternRowsForLocale(units cldr.Units) []perUnitPatternRow {
	var rows []perUnitPatternRow
	for _, unit := range slices.Sorted(maps.Keys(units)) {
		for _, width := range unitWidthOrder[:] {
			if pattern := units[unit].PerUnit[width]; pattern != "" {
				rows = append(rows, perUnitPatternRow{unit: unit, width: width, pattern: pattern})
			}
		}
	}
	return rows
}

func compoundPatternsForLocale(units cldr.Units) map[string]string {
	out := map[string]string{}
	for _, unit := range slices.Sorted(maps.Keys(units)) {
		for _, width := range unitWidthOrder[:] {
			if out[width] == "" {
				out[width] = units[unit].Compound[width]
			}
		}
	}
	return out
}

var unitWidthOrder = [...]string{"long", "narrow", "short"}

var unitPluralOrder = [...]string{"few", "many", "one", "other", "two", "zero"}
