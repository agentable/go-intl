package cldr

import (
	"encoding/json/v2"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/agentable/go-intl/internal/localeid"
)

const worldRegion = "001"

type PreferenceData struct {
	HourCycle map[string][]string
	Week      map[string]WeekData
	Calendar  map[string][]string
}

type WeekData struct {
	FirstDay     string
	WeekendStart string
	WeekendEnd   string
	MinDays      int
}

type rawWeekData struct {
	FirstDay     map[string]string `json:"firstDay"`
	WeekendStart map[string]string `json:"weekendStart"`
	WeekendEnd   map[string]string `json:"weekendEnd"`
	MinDays      map[string]string `json:"minDays"`
}

func loadPreferenceData(root string) (PreferenceData, error) {
	hour, err := loadHourCyclePreference(root)
	if err != nil {
		return PreferenceData{}, err
	}
	week, err := loadWeekData(root)
	if err != nil {
		return PreferenceData{}, err
	}
	calendar, err := loadCalendarPreference(root)
	if err != nil {
		return PreferenceData{}, err
	}
	return PreferenceData{HourCycle: hour, Week: week, Calendar: calendar}, nil
}

func loadHourCyclePreference(root string) (map[string][]string, error) {
	path := filepath.Join(root, "cldr-core", "supplemental", "timeData.json")
	raw, err := readRequiredFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Supplemental struct {
			TimeData map[string]struct {
				Allowed string `json:"_allowed"`
			} `json:"timeData"`
		} `json:"supplemental"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("parse timeData.json: %w", err)
	}
	if doc.Supplemental.TimeData == nil {
		return nil, fmt.Errorf("expected supplemental timeData map")
	}
	world, ok := doc.Supplemental.TimeData[worldRegion]
	if !ok || world.Allowed == "" {
		return nil, fmt.Errorf("expected supplemental timeData %s default", worldRegion)
	}
	if err := normalizePreferenceRegions("timeData", doc.Supplemental.TimeData); err != nil {
		return nil, err
	}
	out := make(map[string][]string, len(doc.Supplemental.TimeData))
	for region, data := range doc.Supplemental.TimeData {
		cycles, err := hourCycles(data.Allowed)
		if err != nil {
			return nil, fmt.Errorf("parse hour cycles for %s: %w", region, err)
		}
		out[region] = cycles
	}
	return out, nil
}

func hourCycles(raw string) ([]string, error) {
	out := make([]string, 0, 4)
	for token := range strings.FieldsSeq(raw) {
		var cycle string
		switch token {
		case "h":
			cycle = "h12"
		case "H":
			cycle = "h23"
		case "K":
			cycle = "h11"
		case "k":
			cycle = "h24"
		case "hb", "hB":
			// CLDR timeData may include day-period hour symbols; ECMA-402
			// hourCycle records only the base h/H/K/k cycle.
			continue
		default:
			return nil, fmt.Errorf("invalid hour cycle token %q", token)
		}
		if !slices.Contains(out, cycle) {
			out = append(out, cycle)
		}
	}
	return out, nil
}

// A region can override the locale's week even if every field inherits from 001.
func loadWeekRegions(root string, week rawWeekData) (map[string]struct{}, error) {
	path := filepath.Join(root, "cldr-core", "supplemental", "territoryInfo.json")
	raw, err := readRequiredFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Supplemental struct {
			TerritoryInfo map[string]struct{} `json:"territoryInfo"`
		} `json:"supplemental"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	regions := doc.Supplemental.TerritoryInfo
	if len(regions) == 0 {
		return nil, fmt.Errorf("%s: missing territoryInfo", path)
	}
	if err := normalizePreferenceRegions("territoryInfo", regions); err != nil {
		return nil, err
	}
	for _, field := range []map[string]string{week.FirstDay, week.WeekendStart, week.WeekendEnd, week.MinDays} {
		for region := range field {
			regions[region] = struct{}{}
		}
	}
	delete(regions, "ZZ") // An unknown region cannot override the locale.
	return regions, nil
}

func loadWeekData(root string) (map[string]WeekData, error) {
	path := filepath.Join(root, "cldr-core", "supplemental", "weekData.json")
	raw, err := readRequiredFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Supplemental struct {
			WeekData rawWeekData `json:"weekData"`
		} `json:"supplemental"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("parse weekData.json: %w", err)
	}
	if err := validateWeekDataShape(doc.Supplemental.WeekData); err != nil {
		return nil, err
	}
	worldMinDays, err := strconv.Atoi(doc.Supplemental.WeekData.MinDays[worldRegion])
	if err != nil {
		return nil, fmt.Errorf("parse minDays %q: %w", doc.Supplemental.WeekData.MinDays[worldRegion], err)
	}
	regions, err := loadWeekRegions(root, doc.Supplemental.WeekData)
	if err != nil {
		return nil, err
	}
	world := WeekData{
		FirstDay:     doc.Supplemental.WeekData.FirstDay[worldRegion],
		WeekendStart: doc.Supplemental.WeekData.WeekendStart[worldRegion],
		WeekendEnd:   doc.Supplemental.WeekData.WeekendEnd[worldRegion],
		MinDays:      worldMinDays,
	}
	out := make(map[string]WeekData, len(regions))
	for region := range regions {
		record := world
		if day := doc.Supplemental.WeekData.FirstDay[region]; day != "" {
			record.FirstDay = day
		}
		if day := doc.Supplemental.WeekData.WeekendStart[region]; day != "" {
			record.WeekendStart = day
		}
		if day := doc.Supplemental.WeekData.WeekendEnd[region]; day != "" {
			record.WeekendEnd = day
		}
		if rawDays := doc.Supplemental.WeekData.MinDays[region]; rawDays != "" {
			days, err := strconv.Atoi(rawDays)
			if err != nil {
				return nil, fmt.Errorf("parse minDays %q: %w", rawDays, err)
			}
			record.MinDays = days
		}
		out[region] = record
	}
	return out, nil
}

func validateWeekDataShape(data rawWeekData) error {
	if err := validateWeekDataMap("firstDay", data.FirstDay); err != nil {
		return err
	}
	if err := validateWeekDataMap("weekendStart", data.WeekendStart); err != nil {
		return err
	}
	if err := validateWeekDataMap("weekendEnd", data.WeekendEnd); err != nil {
		return err
	}
	return validateWeekDataMap("minDays", data.MinDays)
}

// WeekdayOrdinal follows time.Weekday and returns -1 for unknown CLDR values.
func WeekdayOrdinal(day string) int {
	return slices.Index([]string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}, day)
}

func validateWeekDataMap(name string, values map[string]string) error {
	if values == nil {
		return fmt.Errorf("expected supplemental weekData %s map", name)
	}
	if values[worldRegion] == "" {
		return fmt.Errorf("expected supplemental weekData %s %s default", name, worldRegion)
	}
	if err := normalizePreferenceRegions(name, values); err != nil {
		return err
	}
	if name != "minDays" {
		for region, day := range values {
			if WeekdayOrdinal(day) < 0 {
				return fmt.Errorf("weekData %s %s: invalid weekday %q", name, region, day)
			}
		}
	}
	return nil
}

func loadCalendarPreference(root string) (map[string][]string, error) {
	path := filepath.Join(root, "cldr-core", "supplemental", "calendarPreferenceData.json")
	raw, err := readRequiredFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Supplemental struct {
			CalendarPreferenceData map[string][]string `json:"calendarPreferenceData"`
		} `json:"supplemental"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("parse calendarPreferenceData.json: %w", err)
	}
	if doc.Supplemental.CalendarPreferenceData == nil {
		return nil, fmt.Errorf("expected supplemental calendarPreferenceData map")
	}
	if calendars, ok := doc.Supplemental.CalendarPreferenceData[worldRegion]; !ok || len(calendars) == 0 {
		return nil, fmt.Errorf("expected supplemental calendarPreferenceData %s default", worldRegion)
	}
	if err := normalizePreferenceRegions("calendarPreferenceData", doc.Supplemental.CalendarPreferenceData); err != nil {
		return nil, err
	}
	out := make(map[string][]string, len(doc.Supplemental.CalendarPreferenceData))
	for region, calendars := range doc.Supplemental.CalendarPreferenceData {
		canonical := make([]string, len(calendars))
		for i, calendar := range calendars {
			value, ok := localeid.CanonicalUnicodeType("ca", calendarType(calendar))
			if !ok {
				return nil, fmt.Errorf("%s region %s: invalid calendar %q", path, region, calendar)
			}
			canonical[i] = value
		}
		out[region] = canonical
	}
	return out, nil
}

// Normalize each field separately so different fields can describe the same region.
func normalizePreferenceRegions[T any](name string, values map[string]T) error {
	for raw, value := range values {
		key := strings.ReplaceAll(raw, "_", "-")
		if key == raw {
			continue
		}
		if _, exists := values[key]; exists {
			return fmt.Errorf("%s: duplicate region %q", name, key)
		}
		values[key] = value
		delete(values, raw)
	}
	return nil
}

// CLDR stores some calendar names under legacy keys.
func calendarType(key string) string {
	switch key {
	case "gregorian":
		return "gregory"
	case "ethiopic-amete-alem":
		return "ethioaa"
	default:
		return key
	}
}
