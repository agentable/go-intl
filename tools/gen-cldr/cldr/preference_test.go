package cldr

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLoadPreferenceData(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWritePreferenceFixtures(t, root)

	got, err := loadPreferenceData(root)
	if err != nil {
		t.Fatalf("loadPreferenceData() error = %v", err)
	}
	want := PreferenceData{
		HourCycle: map[string][]string{
			"001":      {"h23", "h12", "h11", "h24"},
			"US-POSIX": {"h12", "h23"},
			"ZZ":       {},
		},
		Week: map[string]WeekData{
			"001": {
				FirstDay:     "mon",
				WeekendStart: "sat",
				WeekendEnd:   "sun",
				MinDays:      1,
			},
			"AE": {
				FirstDay:     "mon",
				WeekendStart: "fri",
				WeekendEnd:   "sat",
				MinDays:      1,
			},
			"GB": {
				FirstDay:     "mon",
				WeekendStart: "sat",
				WeekendEnd:   "sun",
				MinDays:      4,
			},
			"MA": {
				FirstDay:     "mon",
				WeekendStart: "sat",
				WeekendEnd:   "sun",
				MinDays:      1,
			},
			"US": {
				FirstDay:     "sun",
				WeekendStart: "sat",
				WeekendEnd:   "sun",
				MinDays:      1,
			},
		},
		Calendar: map[string][]string{
			"001":      {"gregory"},
			"IR":       {"persian", "gregory"},
			"US-POSIX": {"gregory"},
		},
	}
	assertPreferenceData(t, "loadPreferenceData()", got, want)
}

func TestLoadPreferenceDataRejectsInvalidTimeDataJSON(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "cldr-core", "supplemental", "timeData.json"), `{`)

	if _, err := loadPreferenceData(root); err == nil {
		t.Fatal("loadPreferenceData() succeeded, want error")
	}
}

func TestLoadHourCyclePreferenceRejectsInvalidShape(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		raw  string
	}{
		{name: "missing timeData", raw: `{}`},
		{
			name: "null timeData",
			raw:  `{"supplemental":{"timeData":null}}`,
		},
		{
			name: "missing world default",
			raw:  `{"supplemental":{"timeData":{"US":{"_allowed":"h"}}}}`,
		},
		{
			name: "empty world default",
			raw:  `{"supplemental":{"timeData":{"001":{}}}}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			mustWriteFile(t, filepath.Join(root, "cldr-core", "supplemental", "timeData.json"), tc.raw)

			if _, err := loadHourCyclePreference(root); err == nil {
				t.Fatal("loadHourCyclePreference() succeeded, want error")
			}
		})
	}
}

func TestLoadHourCyclePreferenceRejectsInvalidAllowedToken(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "cldr-core", "supplemental", "timeData.json"), `{
		"supplemental": {
			"timeData": {
				"001": {"_allowed": "H x"}
			}
		}
	}`)

	if _, err := loadHourCyclePreference(root); err == nil {
		t.Fatal("loadHourCyclePreference() succeeded, want error")
	}
}

func TestWeekDataRejectsUnknownDay(t *testing.T) {
	t.Parallel()
	for _, field := range []string{"firstDay", "weekendStart", "weekendEnd"} {
		if err := validateWeekDataMap(field, map[string]string{"001": "sun", "US": "snu"}); err == nil {
			t.Errorf("%s accepted snu", field)
		}
	}
}

func TestLoadWeekDataRejectsInvalidMinDays(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "cldr-core", "supplemental", "weekData.json"), `{
		"supplemental": {
			"weekData": {
				"firstDay": {"001": "mon"},
				"weekendStart": {"001": "sat"},
				"weekendEnd": {"001": "sun"},
				"minDays": {"001": "many"}
			}
		}
	}`)

	if _, err := loadWeekData(root); err == nil {
		t.Fatal("loadWeekData() succeeded, want error")
	}
}

func TestLoadWeekDataRejectsInvalidShape(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		raw  string
	}{
		{name: "missing weekData", raw: `{}`},
		{
			name: "missing firstDay map",
			raw: `{
				"supplemental": {
					"weekData": {
						"weekendStart": {"001": "sat"},
						"weekendEnd": {"001": "sun"},
						"minDays": {"001": "1"}
					}
				}
			}`,
		},
		{
			name: "null weekendStart map",
			raw: `{
				"supplemental": {
					"weekData": {
						"firstDay": {"001": "mon"},
						"weekendStart": null,
						"weekendEnd": {"001": "sun"},
						"minDays": {"001": "1"}
					}
				}
			}`,
		},
		{
			name: "missing firstDay world default",
			raw: `{
				"supplemental": {
					"weekData": {
						"firstDay": {"US": "sun"},
						"weekendStart": {"001": "sat"},
						"weekendEnd": {"001": "sun"},
						"minDays": {"001": "1"}
					}
				}
			}`,
		},
		{
			name: "missing minDays world default",
			raw: `{
				"supplemental": {
					"weekData": {
						"firstDay": {"001": "mon"},
						"weekendStart": {"001": "sat"},
						"weekendEnd": {"001": "sun"},
						"minDays": {"US": "1"}
					}
				}
			}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			mustWriteFile(t, filepath.Join(root, "cldr-core", "supplemental", "weekData.json"), tc.raw)

			if _, err := loadWeekData(root); err == nil {
				t.Fatal("loadWeekData() succeeded, want error")
			}
		})
	}
}

func TestLoadWeekDataCanonicalizesRegions(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "cldr-core", "supplemental", "territoryInfo.json"),
		`{"supplemental":{"territoryInfo":{"US":{}}}}`)
	mustWriteFile(t, filepath.Join(root, "cldr-core", "supplemental", "weekData.json"), `{
		"supplemental": {
			"weekData": {
				"firstDay": {"001": "mon", "US_POSIX": "sun"},
				"weekendStart": {"001": "sat"},
				"weekendEnd": {"001": "sun"},
				"minDays": {"001": "1", "US_POSIX": "4"}
			}
		}
	}`)

	got, err := loadWeekData(root)
	if err != nil {
		t.Fatalf("loadWeekData() error = %v", err)
	}
	want := map[string]WeekData{
		"001": {
			FirstDay:     "mon",
			WeekendStart: "sat",
			WeekendEnd:   "sun",
			MinDays:      1,
		},
		"US": {FirstDay: "mon", WeekendStart: "sat", WeekendEnd: "sun", MinDays: 1},
		"US-POSIX": {
			FirstDay:     "sun",
			WeekendStart: "sat",
			WeekendEnd:   "sun",
			MinDays:      4,
		},
	}
	if !maps.Equal(got, want) {
		t.Fatalf("loadWeekData() = %#v, want %#v", got, want)
	}
}

func TestLoadCalendarPreferenceCanonicalizesRegions(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "cldr-core", "supplemental", "calendarPreferenceData.json"), `{
		"supplemental": {
			"calendarPreferenceData": {
				"001": ["gregorian"],
				"US_POSIX": ["gregorian"]
			}
		}
	}`)

	got, err := loadCalendarPreference(root)
	if err != nil {
		t.Fatalf("loadCalendarPreference() error = %v", err)
	}
	want := map[string][]string{
		"001":      {"gregory"},
		"US-POSIX": {"gregory"},
	}
	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("loadCalendarPreference() = %#v, want %#v", got, want)
	}
}

func TestLoadCalendarPreferenceRejectsInvalidJSON(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "cldr-core", "supplemental", "calendarPreferenceData.json"), `{`)

	if _, err := loadCalendarPreference(root); err == nil {
		t.Fatal("loadCalendarPreference() succeeded, want error")
	}
}

func TestLoadCalendarPreferenceRejectsInvalidShape(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		raw  string
	}{
		{name: "missing calendarPreferenceData", raw: `{}`},
		{
			name: "null calendarPreferenceData",
			raw:  `{"supplemental":{"calendarPreferenceData":null}}`,
		},
		{
			name: "missing world default",
			raw:  `{"supplemental":{"calendarPreferenceData":{"US":["gregorian"]}}}`,
		},
		{
			name: "empty world default",
			raw:  `{"supplemental":{"calendarPreferenceData":{"001":[]}}}`,
		},
		{
			name: "wrong region shape",
			raw:  `{"supplemental":{"calendarPreferenceData":{"001":"gregorian"}}}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			mustWriteFile(t, filepath.Join(root, "cldr-core", "supplemental", "calendarPreferenceData.json"), tc.raw)

			if _, err := loadCalendarPreference(root); err == nil {
				t.Fatal("loadCalendarPreference() succeeded, want error")
			}
		})
	}
}

func mustWritePreferenceFixtures(t *testing.T, root string) {
	t.Helper()

	mustWriteFile(t, filepath.Join(root, "cldr-core", "supplemental", "territoryInfo.json"),
		`{"supplemental":{"territoryInfo":{"US":{},"MA":{},"ZZ":{}}}}`)
	mustWriteFile(t, filepath.Join(root, "cldr-core", "supplemental", "timeData.json"), `{
		"supplemental": {
			"timeData": {
				"001": {"_allowed": "H h K k hB hb"},
				"US_POSIX": {"_allowed": "h h H hb hB h"},
				"ZZ": {"_allowed": ""}
			}
		}
	}`)
	mustWriteFile(t, filepath.Join(root, "cldr-core", "supplemental", "weekData.json"), `{
		"supplemental": {
			"weekData": {
				"firstDay": {"001": "mon", "US": "sun"},
				"weekendStart": {"001": "sat", "AE": "fri"},
				"weekendEnd": {"001": "sun", "AE": "sat"},
				"minDays": {"001": "1", "GB": "4"}
			}
		}
	}`)
	mustWriteFile(t, filepath.Join(root, "cldr-core", "supplemental", "calendarPreferenceData.json"), `{
		"supplemental": {
				"calendarPreferenceData": {
					"001": ["gregorian"],
					"IR": ["persian", "gregorian"],
					"US_POSIX": ["gregorian"]
				}
			}
		}`)
}

func assertPreferenceData(t *testing.T, name string, got, want PreferenceData) {
	t.Helper()

	if !maps.EqualFunc(got.HourCycle, want.HourCycle, slices.Equal) ||
		!maps.Equal(got.Week, want.Week) ||
		!maps.EqualFunc(got.Calendar, want.Calendar, slices.Equal) {
		t.Fatalf("%s = %#v, want %#v", name, got, want)
	}
}

func TestCalendarPreferenceRejectsMalformedType(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	path := filepath.Join(root, "cldr-core", "supplemental", "calendarPreferenceData.json")
	mustWriteFile(t, path, `{"supplemental":{"calendarPreferenceData":{"001":["not_a_calendar"]}}}`)
	_, err := loadCalendarPreference(root)
	if err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), "not_a_calendar") {
		t.Fatalf("loadCalendarPreference error = %v, want path and invalid identifier", err)
	}
}

func TestPreferenceRegionCollisions(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ file, data string }{
		{"timeData", `{"001":{"_allowed":"H"},"fr_CA":{"_allowed":"H h"},"fr-CA":{"_allowed":"h H"}}`},
		{"timeData", `{"001":{"_allowed":"H"},"fr-CA":{"_allowed":"h H"},"fr_CA":{"_allowed":"H h"}}`},
		{"calendarPreferenceData", `{"001":["gregorian"],"fr_CA":["gregorian"],"fr-CA":["iso8601"]}`},
		{"weekData", `{"firstDay":{"001":"mon","fr_CA":"mon","fr-CA":"sun"},"weekendStart":{"001":"sat"},"weekendEnd":{"001":"sun"},"minDays":{"001":"1"}}`},
	} {
		t.Run(tc.file, func(t *testing.T) {
			root := t.TempDir()
			mustWritePreferenceFixtures(t, root)
			mustWriteFile(t, filepath.Join(root, "cldr-core", "supplemental", tc.file+".json"), `{"supplemental":{"`+tc.file+`":`+tc.data+`}}`)
			if _, err := loadPreferenceData(root); err == nil || !strings.Contains(err.Error(), "fr-CA") {
				t.Errorf("loadPreferenceData() = %v, want conflicting fr-CA keys", err)
			}
		})
	}
}
