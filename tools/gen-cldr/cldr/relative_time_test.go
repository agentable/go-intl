package cldr

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLoadRelativeTimeFieldsMapsAndInherits(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "cldr-dates-full", "main", "en", "dateFields.json"), `{
		"main": {
			"en": {
				"dates": {
					"fields": {
						"second": {
							"relativeTime-type-future": {
								"relativeTimePattern-count-one": "in {0} second",
								"relativeTimePattern-count-other": "in {0} seconds",
								"ignored-count-other": "ignored"
							},
							"relativeTime-type-past": {
								"relativeTimePattern-count-one": "{0} second ago",
								"relativeTimePattern-count-other": "{0} seconds ago"
							},
							"relative-type-0": "now",
							"relative-type-0.5": "half a second",
							"ignored": "ignored"
						},
						"minute-short": {
							"relativeTime-type-future": {
								"relativeTimePattern-count-other": "in {0} min."
							},
							"relativeTime-type-past": {
								"relativeTimePattern-count-other": "{0} min. ago"
							}
						},
						"year-narrow": {
							"relative-type-0": "this yr."
						},
						"era": {
							"relative-type-0": "ignored"
						}
					}
				}
			}
		}
	}`)

	mustWriteFile(t, filepath.Join(root, "cldr-dates-full", "main", "en-001", "dateFields.json"),
		`{"main":{"en-001":{"dates":{"fields":{"year-narrow":{"relative-type-0":"this year"}}}}}}`)

	locales := []string{undefinedLocale, "en-US", "en-GB", "en", "en-001", "missing"}
	got, err := loadRelativeTimeFields(root, locales, localeParents{"en-GB": "en-001"})
	if err != nil {
		t.Fatalf("loadRelativeTimeFields() error = %v", err)
	}
	world := RelativeTimeFields{"year": {"narrow": {Relative: map[string]string{"0": "this year"}}}}
	want := map[string]RelativeTimeFields{
		"en":     wantRelativeTimeFields(),
		"en-US":  wantRelativeTimeFields(),
		"en-001": world,
		"en-GB":  world,
	}
	assertRelativeTimeFieldsByLocale(t, "loadRelativeTimeFields()", got, want)
	got, err = loadRelativeTimeFields(root, []string{"en-GB"}, localeParents{"en-GB": "en-001"})
	if err != nil {
		t.Fatal(err)
	}
	assertRelativeTimeFieldsByLocale(t, "explicit parent", got, map[string]RelativeTimeFields{"en-GB": world})
}

func TestLoadRelativeTimeFieldsRejectsInvalidShape(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		raw  string
	}{
		{name: "invalid json", raw: `{`},
		{name: "missing main", raw: `{}`},
		{
			name: "missing locale body",
			raw:  `{"main":{}}`,
		},
		{
			name: "missing dates",
			raw:  `{"main":{"en":{}}}`,
		},
		{
			name: "missing fields",
			raw:  `{"main":{"en":{"dates":{}}}}`,
		},
		{
			name: "null fields",
			raw:  `{"main":{"en":{"dates":{"fields":null}}}}`,
		},
		{
			name: "wrong fields type",
			raw:  `{"main":{"en":{"dates":{"fields":"second"}}}}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			mustWriteFile(t, filepath.Join(root, "cldr-dates-full", "main", "en", "dateFields.json"), tc.raw)

			if _, err := loadRelativeTimeFields(root, []string{"en"}, nil); err == nil {
				t.Fatal("loadRelativeTimeFields() succeeded, want error")
			}
		})
	}
}

func TestLoadRelativeTimeFieldsRejectsInvalidPatternMap(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		raw  string
	}{
		{
			name: "wrong pattern map type",
			raw: `{
				"main": {
					"en": {
						"dates": {
							"fields": {
								"second": {
									"relativeTime-type-future": "bad"
								}
							}
						}
					}
				}
			}`,
		},
		{
			name: "empty plural pattern",
			raw: `{
				"main": {
					"en": {
						"dates": {
							"fields": {
								"second": {
									"relativeTime-type-future": {
										"relativeTimePattern-count-other": ""
									}
								}
							}
						}
					}
				}
			}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			mustWriteFile(t, filepath.Join(root, "cldr-dates-full", "main", "en", "dateFields.json"), tc.raw)

			if _, err := loadRelativeTimeFields(root, []string{"en"}, nil); err == nil {
				t.Fatal("loadRelativeTimeFields() succeeded, want error")
			}
		})
	}
}

func TestLoadRelativeTimeFieldsPatternParameters(t *testing.T) {
	t.Parallel()
	for _, tense := range []string{"future", "past"} {
		for _, tc := range []struct {
			name, pattern string
			valid         bool
		}{
			{"unknown index", "in {1} days", false},
			{"unknown name", "in {name} days", false},
			{"literal name", "in {literal} days", false},
			{"unclosed", "in {0 days", false},
			{"unmatched closing brace", "in {0}} days", false},
			{"no parameter", "tomorrow", true},
			{"one parameter", "in {0} days", true},
			{"repeated parameter", "{0} days ({0})", true},
		} {
			t.Run(tense+"/"+tc.name, func(t *testing.T) {
				t.Parallel()
				root := t.TempDir()
				path := filepath.Join(root, "cldr-dates-full", "main", "en", "dateFields.json")
				mustWriteFile(t, path, fmt.Sprintf(`{"main":{"en":{"dates":{"fields":{"day-short":{
					"relativeTime-type-%s":{"relativeTimePattern-count-other":%q},
					"relative-type-0":"today {name}"
				}}}}}}`, tense, tc.pattern))
				got, err := loadRelativeTimeFields(root, []string{"en"}, nil)
				if !tc.valid {
					if err == nil {
						t.Fatal("loadRelativeTimeFields() succeeded, want invalid pattern error")
					}
					for _, context := range []string{path, "day-short", tense, "relativeTimePattern-count-other"} {
						if !strings.Contains(err.Error(), context) {
							t.Errorf("error %q lacks context %q", err, context)
						}
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				field := got["en"]["day"]["short"]
				patterns := field.Future
				if tense == "past" {
					patterns = field.Past
				}
				if patterns["other"] != tc.pattern || field.Relative["0"] != "today {name}" {
					t.Fatalf("loaded field = %#v; want original pattern %q and unchanged literal", field, tc.pattern)
				}
			})
		}
	}
}

func TestLoadRelativeTimeFieldsRejectsInvalidPluralCategory(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "cldr-dates-full", "main", "en", "dateFields.json"), `{
		"main": {
			"en": {
				"dates": {
					"fields": {
						"second": {
							"relativeTime-type-future": {
								"relativeTimePattern-count-invalid": "in {0} seconds"
							}
						}
					}
				}
			}
		}
	}`)

	if _, err := loadRelativeTimeFields(root, []string{"en"}, nil); err == nil {
		t.Fatal("loadRelativeTimeFields() succeeded, want error")
	}
}

func TestLoadRelativeTimeFieldsRejectsUnreachableLiterals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ key, literal string }{
		{"today", "now"},
		{"1.0", "tomorrow"},
		{"1e0", "tomorrow"},
		{"-0", "today"},
		{"+1", "tomorrow"},
		{"0", ""},
	} {
		t.Run(tc.key, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			path := filepath.Join(root, "cldr-dates-full", "main", "en", "dateFields.json")
			key := "relative-type-" + tc.key
			mustWriteFile(t, path, fmt.Sprintf(`{"main":{"en":{"dates":{"fields":{"day":{%q:%q}}}}}}`, key, tc.literal))
			_, err := loadRelativeTimeFields(root, []string{"en"}, nil)
			if err == nil || !strings.Contains(err.Error(), key) {
				t.Fatalf("loadRelativeTimeFields() = %v, want error for %s", err, key)
			}
		})
	}
}

func TestRelativeTimeFieldKeysCoverUnitsAndStyles(t *testing.T) {
	t.Parallel()

	want := []relativeTimeFieldKey{
		{cldr: "second", unit: "second", style: "long"},
		{cldr: "second-short", unit: "second", style: "short"},
		{cldr: "second-narrow", unit: "second", style: "narrow"},
		{cldr: "minute", unit: "minute", style: "long"},
		{cldr: "minute-short", unit: "minute", style: "short"},
		{cldr: "minute-narrow", unit: "minute", style: "narrow"},
		{cldr: "hour", unit: "hour", style: "long"},
		{cldr: "hour-short", unit: "hour", style: "short"},
		{cldr: "hour-narrow", unit: "hour", style: "narrow"},
		{cldr: "day", unit: "day", style: "long"},
		{cldr: "day-short", unit: "day", style: "short"},
		{cldr: "day-narrow", unit: "day", style: "narrow"},
		{cldr: "week", unit: "week", style: "long"},
		{cldr: "week-short", unit: "week", style: "short"},
		{cldr: "week-narrow", unit: "week", style: "narrow"},
		{cldr: "month", unit: "month", style: "long"},
		{cldr: "month-short", unit: "month", style: "short"},
		{cldr: "month-narrow", unit: "month", style: "narrow"},
		{cldr: "quarter", unit: "quarter", style: "long"},
		{cldr: "quarter-short", unit: "quarter", style: "short"},
		{cldr: "quarter-narrow", unit: "quarter", style: "narrow"},
		{cldr: "year", unit: "year", style: "long"},
		{cldr: "year-short", unit: "year", style: "short"},
		{cldr: "year-narrow", unit: "year", style: "narrow"},
	}
	if !slices.Equal(relativeTimeFieldKeys[:], want) {
		t.Fatalf("relativeTimeFieldKeys = %#v, want %#v", relativeTimeFieldKeys, want)
	}
}

func wantRelativeTimeFields() RelativeTimeFields {
	return RelativeTimeFields{
		"minute": {
			"short": {
				Future: map[string]string{"other": "in {0} min."},
				Past:   map[string]string{"other": "{0} min. ago"},
			},
		},
		"second": {
			"long": {
				Future: map[string]string{
					"one":   "in {0} second",
					"other": "in {0} seconds",
				},
				Past: map[string]string{
					"one":   "{0} second ago",
					"other": "{0} seconds ago",
				},
				Relative: map[string]string{"0": "now", "0.5": "half a second"},
			},
		},
		"year": {
			"narrow": {
				Relative: map[string]string{"0": "this yr."},
			},
		},
	}
}

func assertRelativeTimeFieldsByLocale(t *testing.T, name string, got, want map[string]RelativeTimeFields) {
	t.Helper()

	if !maps.EqualFunc(got, want, relativeTimeFieldsEqual) {
		t.Fatalf("%s = %#v, want %#v", name, got, want)
	}
}

func relativeTimeFieldsEqual(got, want RelativeTimeFields) bool {
	return maps.EqualFunc(got, want, func(gotStyles, wantStyles map[string]RelativeTimeField) bool {
		return maps.EqualFunc(gotStyles, wantStyles, relativeTimeFieldEqual)
	})
}

func relativeTimeFieldEqual(got, want RelativeTimeField) bool {
	return maps.Equal(got.Future, want.Future) &&
		maps.Equal(got.Past, want.Past) &&
		maps.Equal(got.Relative, want.Relative)
}
