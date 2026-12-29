package cldr

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var testCalendarKeys = map[string]bool{"gregorian": true, "buddhist": true, "islamic": true}

func TestValidateDisplayNamesInheritsExplicitEmptyNames(t *testing.T) {
	t.Parallel()

	short := func(code string) StyledNames {
		return StyledNames{Short: map[string]string{code: ""}}
	}
	names := map[string]DisplayNames{
		"en-US": {Parent: "en", Languages: short("en-US")},
		"en": {
			Territories:    short("001"),
			Scripts:        short("Latn"),
			Calendars:      short("gregorian"),
			DateTimeFields: short("year"),
		},
	}
	currencies := map[string]Currencies{"en": {"USD": {HasCanonical: true}}}
	if err := ValidateDisplayNames("en-US", names, currencies); err != nil {
		t.Fatal(err)
	}
}

func TestLoadDisplayNamesMapsAndInherits(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteDisplayNamesFixture(t, root, "en")
	mustWriteFile(t, filepath.Join(root, "cldr-localenames-full", "main", "fr", "territories.json"), `{
		"main": {
			"fr": {
				"localeDisplayNames": {
					"territories": {
						"FR": "France"
					}
				}
			}
		}
	}`)

	got, err := loadDisplayNames(root, []string{undefinedLocale, "en-US", "en", "fr", "missing"}, testCalendarKeys, nil)
	if err != nil {
		t.Fatalf("loadDisplayNames() error = %v", err)
	}

	en := DisplayNames{
		Languages: StyledNames{
			Long: map[string]string{
				"en":    "English",
				"en-US": "American English",
				"fr":    "French",
				"zz":    "",
			},
			Short: map[string]string{
				"en-US": "US English",
				"fr":    "Fr.",
			},
			Narrow: map[string]string{
				"en-US": "US Eng.",
			},
		},
		Territories: StyledNames{
			Long: map[string]string{
				"FR": "France",
				"US": "United States",
			},
			Short: map[string]string{
				"US": "US",
			},
			Narrow: map[string]string{
				"US": "U.S.",
			},
		},
		Scripts: StyledNames{
			Long: map[string]string{
				"Latn": "Latin",
			},
			Short: map[string]string{
				"Latn": "Latn",
			},
			Narrow: map[string]string{
				"Cyrl": "C",
			},
		},
		Calendars: StyledNames{
			Long: map[string]string{
				"gregorian": "Gregorian Calendar",
			},
			Short: map[string]string{
				"buddhist": "Buddhist",
			},
			Narrow: map[string]string{
				"islamic": "Islamic",
			},
		},
		DateTimeFields: StyledNames{
			Long: map[string]string{
				"month":        "month",
				"timeZoneName": "time zone",
				"dayPeriod":    "AM/PM",
				"weekOfYear":   "week",
			},
			Short: map[string]string{
				"month":        "mo.",
				"weekOfYear":   "wk.",
				"timeZoneName": "",
			},
			Narrow: map[string]string{
				"second":       "sec.",
				"timeZoneName": "tz",
			},
		},
		LocalePattern:   "{0} ({1})",
		LocaleSeparator: "{0}, {1}",
	}
	us := en
	us.Parent = "en"
	want := map[string]DisplayNames{
		"en":    en,
		"en-US": us,
	}
	assertDisplayNamesByLocale(t, "loadDisplayNames()", got, want)
}

func TestLoadDisplayNamesUsesOrdinaryParents(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteDisplayNamesFixture(t, root, "zh")
	mustWriteMinimalLanguages(t, root, "es")
	mustWriteMinimalLanguages(t, root, "es-419")
	parents, err := readLocaleParents(root)
	if err != nil {
		t.Fatal(err)
	}
	got, err := loadDisplayNames(root, []string{"es-MX", "es", "es-419", "zh", "zh-Hant", "zh-Hant-HK"}, testCalendarKeys, parents)
	if err != nil {
		t.Fatal(err)
	}
	if mx := got["es-MX"]; mx.Parent != "es-419" || mx.Languages.Long["es-419"] != "es-419" {
		t.Errorf("es-MX = %+v, want names from es-419", mx)
	}
	for _, tag := range []string{"zh-Hant", "zh-Hant-HK"} {
		if _, ok := got[tag]; ok {
			t.Errorf("%s inherited names across the root boundary", tag)
		}
	}
}

func TestDisplayNamesStopAtUnbundledParent(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	mustWriteMinimalLanguages(t, root, "zh")
	mustWriteMinimalLanguages(t, root, "zh-Hant-HK")
	mustWriteFile(t, filepath.Join(root, "cldr-localenames-full", "main", "zh-Hant", "territories.json"),
		`{"main":{"zh-Hant":{"localeDisplayNames":{"territories":{"HK":"香港"}}}}}`)
	got, err := loadDisplayNames(root, []string{"zh-Hant-HK", "zh-Hant", "zh"}, testCalendarKeys, localeParents{"zh-Hant": "und"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got["zh-Hant"]; ok {
		t.Error("advertised a locale without an inherited language table")
	}
	if hk, ok := got["zh-Hant-HK"]; !ok || hk.Parent != "" {
		t.Errorf("zh-Hant-HK must stop before an unbundled parent, got %+v", got)
	}
}

func TestDisplayNamesWithoutLocalLanguages(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	mustWriteDisplayNamesFixture(t, root, "es")
	mustWriteFile(t, filepath.Join(root, "cldr-localenames-full", "main", "es-MX", "territories.json"),
		`{"main":{"es-MX":{"localeDisplayNames":{"territories":{"MX":"","US":"EE.UU."}}}}}`)
	got, err := loadDisplayNames(root, []string{"es-MX", "es"}, testCalendarKeys, nil)
	if err != nil {
		t.Fatal(err)
	}
	mx := got["es-MX"]
	if name, ok := mx.Territories.Long["MX"]; !ok || name != "" || mx.Territories.Long["US"] != "EE.UU." || mx.Parent != "es" || !got[mx.Parent].Languages.hasNames() ||
		mx.LocalePattern != "{0} ({1})" || mx.LocaleSeparator != "{0}, {1}" {
		t.Errorf("lost local names or parent: %+v", got)
	}
}

func TestReadLocaleParentsRejectsCycle(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	// Implicit truncation from en-US back to en closes the cycle.
	mustWriteFile(t, filepath.Join(root, "cldr-core", "supplemental", "parentLocales.json"),
		`{"supplemental":{"parentLocales":{"parentLocale":{"en":"en-US"}}}}`)
	if _, err := readLocaleParents(root); err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Errorf("readLocaleParents() error = %v, want parent cycle", err)
	}
}

func TestLoadDisplayNamesRejectsInvalidLanguagesJSON(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "cldr-localenames-full", "main", "en", "languages.json"), `{`)

	checkInvalidDisplayNamesLocale(t, root)
}

func TestLoadDisplayNamesRejectsInvalidLocaleNamesShape(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		file          string
		withLanguages bool
		body          string
	}{
		{
			name: "languages missing main",
			file: "languages.json",
			body: `{}`,
		},
		{
			name: "languages missing locale body",
			file: "languages.json",
			body: `{
				"main": {
					"fr": {
						"localeDisplayNames": {
							"languages": {
								"fr": "French"
							}
						}
					}
				}
			}`,
		},
		{
			name: "languages missing localeDisplayNames",
			file: "languages.json",
			body: `{
				"main": {
					"en": {}
				}
			}`,
		},
		{
			name: "languages missing field",
			file: "languages.json",
			body: `{
				"main": {
					"en": {
						"localeDisplayNames": {}
					}
				}
			}`,
		},
		{
			name: "languages null field",
			file: "languages.json",
			body: `{
				"main": {
					"en": {
						"localeDisplayNames": {
							"languages": null
						}
					}
				}
			}`,
		},
		{
			name: "languages empty field",
			file: "languages.json",
			body: `{
				"main": {
					"en": {
						"localeDisplayNames": {
							"languages": {}
						}
					}
				}
			}`,
		},
		{
			name:          "territories missing field",
			file:          "territories.json",
			withLanguages: true,
			body: `{
				"main": {
					"en": {
						"localeDisplayNames": {}
					}
				}
			}`,
		},
		{
			name:          "scripts null field",
			file:          "scripts.json",
			withLanguages: true,
			body: `{
				"main": {
					"en": {
						"localeDisplayNames": {
							"scripts": null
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
			if tc.withLanguages {
				mustWriteMinimalLanguages(t, root, "en")
			}
			mustWriteFile(t, filepath.Join(root, "cldr-localenames-full", "main", "en", tc.file), tc.body)

			checkInvalidDisplayNamesLocale(t, root)
		})
	}
}

func TestLoadDisplayNamesRejectsInvalidLocaleDisplayNamesShape(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{
			name: "missing main",
			body: `{}`,
		},
		{
			name: "missing locale body",
			body: `{
				"main": {
					"fr": {
						"localeDisplayNames": {
							"localeDisplayPattern": {
								"localePattern": "{0} ({1})", "localeSeparator": "{0}, {1}"
							},
							"types": {
								"calendar": {
									"gregorian": "Gregorian Calendar"
								}
							}
						}
					}
				}
			}`,
		},
		{
			name: "missing localeDisplayNames",
			body: `{
				"main": {
					"en": {}
				}
			}`,
		},
		{
			name: "missing localeDisplayPattern",
			body: `{
				"main": {
					"en": {
						"localeDisplayNames": {
							"types": {
								"calendar": {
									"gregorian": "Gregorian Calendar"
								}
							}
						}
					}
				}
			}`,
		},
		{
			name: "missing localePattern",
			body: `{
				"main": {
					"en": {
						"localeDisplayNames": {
							"localeDisplayPattern": {},
							"types": {
								"calendar": {
									"gregorian": "Gregorian Calendar"
								}
							}
						}
					}
				}
			}`,
		},
		{
			name: "empty localePattern",
			body: `{
				"main": {
					"en": {
						"localeDisplayNames": {
							"localeDisplayPattern": {
								"localePattern": ""
							},
							"types": {
								"calendar": {
									"gregorian": "Gregorian Calendar"
								}
							}
						}
					}
				}
			}`,
		},
		{
			name: "missing types",
			body: `{
				"main": {
					"en": {
						"localeDisplayNames": {
							"localeDisplayPattern": {
								"localePattern": "{0} ({1})", "localeSeparator": "{0}, {1}"
							}
						}
					}
				}
			}`,
		},
		{
			name: "missing calendar",
			body: `{
				"main": {
					"en": {
						"localeDisplayNames": {
							"localeDisplayPattern": {
								"localePattern": "{0} ({1})", "localeSeparator": "{0}, {1}"
							},
							"types": {}
						}
					}
				}
			}`,
		},
		{
			name: "null calendar",
			body: `{
				"main": {
					"en": {
						"localeDisplayNames": {
							"localeDisplayPattern": {
								"localePattern": "{0} ({1})", "localeSeparator": "{0}, {1}"
							},
							"types": {
								"calendar": null
							}
						}
					}
				}
			}`,
		},
		{
			name: "only a scoped label and a null calendar",
			body: `{"main":{"en":{"localeDisplayNames":{
				"localeDisplayPattern":{"localePattern":"{0} ({1})"},
				"types":{"calendar":{"core":"Minguo","gregorian":null}}
			}}}}`,
		},
		{
			name: "only an unsupported calendar style",
			body: `{"main":{"en":{"localeDisplayNames":{
				"localeDisplayPattern":{"localePattern":"{0} ({1})"},
				"types":{"calendar":{"gregorian-alt-variant":"X"}}
			}}}}`,
		},
		{
			name: "empty calendar",
			body: `{
				"main": {
					"en": {
						"localeDisplayNames": {
							"localeDisplayPattern": {
								"localePattern": "{0} ({1})", "localeSeparator": "{0}, {1}"
							},
							"types": {
								"calendar": {}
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
			mustWriteMinimalLanguages(t, root, "en")
			mustWriteFile(t, filepath.Join(root, "cldr-localenames-full", "main", "en", "localeDisplayNames.json"), tc.body)

			checkInvalidDisplayNamesLocale(t, root)
		})
	}
}

func TestLoadDisplayNamesRejectsInvalidDateTimeFieldsJSON(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteMinimalLanguages(t, root, "en")
	mustWriteFile(t, filepath.Join(root, "cldr-dates-full", "main", "en", "dateFields.json"), `{`)

	checkInvalidDisplayNamesLocale(t, root)
}

func TestLoadDisplayNamesRejectsInvalidDateTimeFieldsShape(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{
			name: "missing main",
			body: `{}`,
		},
		{
			name: "missing locale body",
			body: `{
				"main": {
					"fr": {
						"dates": {
							"fields": {
								"year": {"displayName": "year"}
							}
						}
					}
				}
			}`,
		},
		{
			name: "missing dates",
			body: `{
				"main": {
					"en": {}
				}
			}`,
		},
		{
			name: "missing fields",
			body: `{
				"main": {
					"en": {
						"dates": {}
					}
				}
			}`,
		},
		{
			name: "null fields",
			body: `{
				"main": {
					"en": {
						"dates": {
							"fields": null
						}
					}
				}
			}`,
		},
		{
			name: "empty fields",
			body: `{
				"main": {
					"en": {
						"dates": {
							"fields": {}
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
			mustWriteMinimalLanguages(t, root, "en")
			mustWriteFile(t, filepath.Join(root, "cldr-dates-full", "main", "en", "dateFields.json"), tc.body)

			checkInvalidDisplayNamesLocale(t, root)
		})
	}
}

func TestLoadDisplayNamesRejectsLanguagesReadError(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	path := filepath.Join(root, "cldr-localenames-full", "main", "en", "languages.json")
	if err := os.MkdirAll(path, 0o777); err != nil {
		t.Fatalf("create fixture dir: %v", err)
	}
	checkInvalidDisplayNamesLocale(t, root)
}

func TestLoadDisplayNamesRejectsLocaleDisplayNamesReadError(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteMinimalLanguages(t, root, "en")
	path := filepath.Join(root, "cldr-localenames-full", "main", "en", "localeDisplayNames.json")
	if err := os.MkdirAll(path, 0o777); err != nil {
		t.Fatalf("create fixture dir: %v", err)
	}
	checkInvalidDisplayNamesLocale(t, root)
}

func TestLoadDisplayNamesRejectsDateTimeFieldsReadError(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteMinimalLanguages(t, root, "en")
	path := filepath.Join(root, "cldr-dates-full", "main", "en", "dateFields.json")
	if err := os.MkdirAll(path, 0o777); err != nil {
		t.Fatalf("create fixture dir: %v", err)
	}
	checkInvalidDisplayNamesLocale(t, root)
}

// Read the locale directly so a missing parentLocales file cannot mask a bad fixture.
func checkInvalidDisplayNamesLocale(t *testing.T, root string) {
	t.Helper()
	if _, _, err := readDisplayNamesLocale(root, "en", testCalendarKeys); err == nil {
		t.Fatal("readDisplayNamesLocale() succeeded, want error")
	}
}

func mustWriteMinimalLanguages(t *testing.T, root, locale string) {
	t.Helper()

	mustWriteFile(t, filepath.Join(root, "cldr-localenames-full", "main", locale, "languages.json"), `{
		"main": {
			"`+locale+`": {
				"localeDisplayNames": {
					"languages": {
						"`+locale+`": "`+locale+`"
					}
				}
			}
		}
	}`)
}

func mustWriteDisplayNamesFixture(t *testing.T, root, locale string) {
	t.Helper()

	mustWriteFile(t, filepath.Join(root, "cldr-core", "supplemental", "parentLocales.json"),
		`{"supplemental":{"parentLocales":{"parentLocale":{"zh-Hant":"und","es-MX":"es-419"}}}}`)

	mustWriteFile(t, filepath.Join(root, "cldr-localenames-full", "main", locale, "languages.json"), `{
		"main": {
			"`+locale+`": {
				"localeDisplayNames": {
					"languages": {
						"en": "English",
						"en-US": "American English",
						"en-US-alt-short": "US English",
						"en-US-alt-narrow": "US Eng.",
						"fr": "French",
						"fr-alt-short": "Fr.",
						"de-alt-variant": "ignored",
						"ku-menu-core": "Kurdish",
						"ku-menu-extension": "Kurmanji",
						"zz": "",
						"xx": null
					}
				}
			}
		}
	}`)
	mustWriteFile(t, filepath.Join(root, "cldr-localenames-full", "main", locale, "territories.json"), `{
		"main": {
			"`+locale+`": {
				"localeDisplayNames": {
					"territories": {
						"US": "United States",
						"US-alt-short": "US",
						"US-alt-narrow": "U.S.",
						"FR": "France"
					}
				}
			}
		}
	}`)
	mustWriteFile(t, filepath.Join(root, "cldr-localenames-full", "main", locale, "scripts.json"), `{
		"main": {
			"`+locale+`": {
				"localeDisplayNames": {
					"scripts": {
						"Latn": "Latin",
						"Latn-alt-short": "Latn",
						"Cyrl-alt-narrow": "C",
						"Arab-alt-variant": "ignored"
					}
				}
			}
		}
	}`)
	mustWriteFile(t, filepath.Join(root, "cldr-localenames-full", "main", locale, "localeDisplayNames.json"), `{
		"main": {
			"`+locale+`": {
				"localeDisplayNames": {
					"localeDisplayPattern": {
						"localePattern": "{0} ({1})", "localeSeparator": "{0}, {1}"
					},
					"types": {
						"calendar": {
							"core": "Minguo",
							"core-alt-short": "Minguo",
							"gregorian": "Gregorian Calendar",
							"buddhist-alt-short": "Buddhist",
							"islamic-alt-narrow": "Islamic"
						}
					}
				}
			}
		}
	}`)
	mustWriteFile(t, filepath.Join(root, "cldr-dates-full", "main", locale, "dateFields.json"), `{
		"main": {
			"`+locale+`": {
				"dates": {
					"fields": {
						"week": {"displayName": "week"},
						"dayperiod": {"displayName": "AM/PM"},
						"dayOfYear": {"displayName": "ignored"},
						"weekOfMonth-short": {"displayName": "ignored"},
						"weekdayOfMonth-narrow": {"displayName": "ignored"},
						"week-short": {"displayName": "wk."},
						"zone": {"displayName": "time zone"},
						"zone-narrow": {"displayName": "tz"},
						"month": {"displayName": "month"},
						"month-short": {"displayName": "mo."},
						"second-narrow": {"displayName": "sec."},
						"era-variant": {"displayName": "ignored"},
						"zone-short": {"displayName": ""},
						"day": {"displayName": null},
						"year": {}
					}
				}
			}
		}
	}`)
}

func assertDisplayNamesByLocale(t *testing.T, name string, got, want map[string]DisplayNames) {
	t.Helper()

	if !maps.EqualFunc(got, want, displayNamesEqual) {
		t.Fatalf("%s = %#v, want %#v", name, got, want)
	}
}

func displayNamesEqual(got, want DisplayNames) bool {
	return got.Parent == want.Parent &&
		styledNamesEqual(got.Languages, want.Languages) &&
		styledNamesEqual(got.Territories, want.Territories) &&
		styledNamesEqual(got.Scripts, want.Scripts) &&
		styledNamesEqual(got.Calendars, want.Calendars) &&
		styledNamesEqual(got.DateTimeFields, want.DateTimeFields) &&
		got.LocalePattern == want.LocalePattern && got.LocaleSeparator == want.LocaleSeparator && styledNamesEqual(got.Variants, want.Variants)
}

func styledNamesEqual(got, want StyledNames) bool {
	return maps.Equal(got.Long, want.Long) &&
		maps.Equal(got.Short, want.Short) &&
		maps.Equal(got.Narrow, want.Narrow)
}
