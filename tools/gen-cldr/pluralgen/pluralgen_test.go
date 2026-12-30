package pluralgen

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestParsePluralRulesJSON(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writePluralRuleFixtures(t, dir)

	cardinal, ordinal, err := parsePluralRules(filepath.Join(dir, "plurals.json"), testPluralLocales())
	if err != nil {
		t.Fatal(err)
	}
	if got := cardinal["en"][0]; got.Category != categoryOne || got.Expr != "i = 1 and v = 0" {
		t.Fatalf("cardinal en first rule = %+v", got)
	}
	if _, ok := cardinal["en-US"]; !ok {
		t.Fatal("cardinal en-US alias missing")
	}
	if _, ok := cardinal["zh-Hans-CN"]; !ok {
		t.Fatal("cardinal zh-Hans-CN parent rule missing")
	}
	if got := ordinal["en"][0]; got.Category != categoryOne || got.Expr != "n % 10 = 1 and n % 100 != 11" {
		t.Fatalf("ordinal en first rule = %+v", got)
	}
}

func TestActiveRulesPreservesRegionalOverride(t *testing.T) {
	t.Parallel()
	rules := map[string][]Rule{
		"pt":    {{Category: categoryOne, Expr: "i = 0,1"}},
		"pt-PT": {{Category: categoryOne, Expr: "i = 1 and v = 0"}},
	}
	active, err := activeRules(cardinalRuleKind, rules, []string{"pt", "pt-BR", "pt-PT"})
	if err != nil {
		t.Fatal(err)
	}
	for locale, want := range map[string]string{"pt": "pt", "pt-BR": "pt", "pt-PT": "pt-PT"} {
		if got := active[locale][0]; got.Locale != locale || got.Expr != rules[want][0].Expr {
			t.Errorf("active rule for %q = %+v, want rule from %q", locale, got, want)
		}
	}
}

func TestParsePluralRulesRejectsMissingActiveLocale(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writePluralRuleFixtures(t, dir)

	_, _, err := parsePluralRules(filepath.Join(dir, "plurals.json"), []string{"en", "missing"})
	if err == nil || !strings.Contains(err.Error(), `cardinal rule for active locale "missing" is missing`) {
		t.Fatalf("parsePluralRules() error = %v, want missing cardinal locale context", err)
	}
}

func TestParsePluralRulesRejectsMissingActiveOrdinalLocale(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writePluralRuleFixtures(t, dir)
	writeTestFile(t, filepath.Join(dir, "ordinals.json"), `{"supplemental":{"plurals-type-ordinal":{
		"en":{"pluralRule-count-other":" @integer 0"}
	}}}`)

	_, _, err := parsePluralRules(filepath.Join(dir, "plurals.json"), []string{"en", "zh"})
	if err == nil || !strings.Contains(err.Error(), `ordinal rule for active locale "zh" is missing`) {
		t.Fatalf("parsePluralRules() error = %v, want missing ordinal locale context", err)
	}
}

func TestParsePluralRulesRejectsBlankLocale(t *testing.T) {
	t.Parallel()

	for _, kind := range []pluralRuleKind{cardinalRuleKind, ordinalRuleKind} {
		path := filepath.Join(t.TempDir(), string(kind)+".json")
		writeTestFile(t, path, `{"supplemental":{"`+kind.cldrTypeKey()+`":{
			"en":{"pluralRule-count-other":""},
			"":{"pluralRule-count-one":"n = 1"}
		}}}`)
		if _, err := parsePluralRulesJSON(path, kind); err == nil || !containsAll(err.Error(), path, kind.cldrTypeKey(), "locale") {
			t.Errorf("parsePluralRulesJSON(%s) error = %v, want blank locale with source context", kind, err)
		}
	}
}

func TestParsePluralRangesJSON(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writePluralRuleFixtures(t, dir)

	ranges, err := parsePluralRanges(filepath.Join(dir, "pluralRanges.json"), testPluralLocales())
	if err != nil {
		t.Fatal(err)
	}
	if got := ranges["en"][RangeKey{Start: categoryOne, End: categoryOther}]; got != categoryOther {
		t.Fatalf("range en one-other = %q, want other", got)
	}
	if _, ok := ranges["en-US"]; !ok {
		t.Fatal("range en-US alias missing")
	}
}

func TestParsePluralRulesRejectsUnknownCategory(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	pluralsPath := filepath.Join(dir, "plurals.json")
	ordinalsPath := filepath.Join(dir, "ordinals.json")
	if err := os.WriteFile(pluralsPath, []byte(`{"supplemental":{"plurals-type-cardinal":{
		"en":{"pluralRule-count-one":"i = 1 @integer 1","pluralRule-count-sometimes":" @integer 2"}
	}}}`), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ordinalsPath, []byte(`{"supplemental":{"plurals-type-ordinal":{
		"en":{"pluralRule-count-other":" @integer 0"}
	}}}`), 0o666); err != nil {
		t.Fatal(err)
	}

	_, _, err := parsePluralRules(pluralsPath, []string{"en"})
	if err == nil || !strings.Contains(err.Error(), `unknown plural category "sometimes"`) {
		t.Fatalf("parsePluralRules() error = %v, want unknown category", err)
	}
}

func TestParsePluralRulesRejectsInvalidDataShape(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{
			name: "missing supplemental",
			body: `{}`,
		},
		{
			name: "null supplemental",
			body: `{"supplemental":null}`,
		},
		{
			name: "missing plural type",
			body: `{"supplemental":{}}`,
		},
		{
			name: "null plural type",
			body: `{"supplemental":{"plurals-type-cardinal":null}}`,
		},
		{
			name: "empty plural type",
			body: `{"supplemental":{"plurals-type-cardinal":{}}}`,
		},
		{
			name: "null locale rules",
			body: `{"supplemental":{"plurals-type-cardinal":{"en":null}}}`,
		},
		{
			name: "empty locale rules",
			body: `{"supplemental":{"plurals-type-cardinal":{"en":{}}}}`,
		},
		{
			name: "locale without plural rules",
			body: `{"supplemental":{"plurals-type-cardinal":{"en":{"displayName":"English"}}}}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "plurals.json")
			writeTestFile(t, path, tc.body)

			if _, err := parsePluralRulesJSON(path, cardinalRuleKind); err == nil {
				t.Fatal("parsePluralRulesJSON() succeeded, want error")
			}
		})
	}
}

func TestParsePluralRulesRejectsMisCasedLocaleAndConditionalOther(t *testing.T) {
	t.Parallel()
	for _, kind := range []pluralRuleKind{cardinalRuleKind, ordinalRuleKind} {
		for _, tc := range []struct{ loc, condition string }{{"pt-pt", ""}, {"kok-latn", ""}, {"en", "n = 2 @integer 2"}} {
			_, err := parsePluralLocaleRules("rules.json", kind.cldrTypeKey(), tc.loc, map[string]string{"pluralRule-count-other": tc.condition})
			if err == nil || !containsAll(err.Error(), tc.loc, "rules.json", kind.cldrTypeKey()) {
				t.Errorf("%s %q other %q: got %v", kind, tc.loc, tc.condition, err)
			}
		}
	}
}

func TestParsePluralRulesRejectsMalformedKey(t *testing.T) {
	t.Parallel()

	for _, kind := range []pluralRuleKind{cardinalRuleKind, ordinalRuleKind} {
		for _, key := range []string{"pluralRule-cout-one", "pluralRange-start-other-end-one"} {
			rules := map[string]string{"pluralRule-count-other": "", key: "n = 1"}
			_, err := parsePluralLocaleRules("rules.json", kind.cldrTypeKey(), "de", rules)
			if err == nil || !containsAll(err.Error(), "rules.json", kind.cldrTypeKey(), "de", key) {
				t.Errorf("%s key %q: got %v, want invalid key with source context", kind, key, err)
			}
		}
	}
}

func TestParsePluralRulesRequiresCondition(t *testing.T) {
	t.Parallel()

	for _, kind := range []pluralRuleKind{cardinalRuleKind, ordinalRuleKind} {
		for _, condition := range []string{"  ", " @integer 1"} {
			rules := map[string]string{
				"pluralRule-count-one":   condition,
				"pluralRule-count-other": " @integer 0",
			}
			_, err := parsePluralLocaleRules("rules.json", kind.cldrTypeKey(), "en", rules)
			if err == nil || !containsAll(err.Error(), "rules.json", kind.cldrTypeKey(), "en", "one", "condition") {
				t.Errorf("%s one rule %q: got %v, want missing condition with source context", kind, condition, err)
			}
		}
	}
}

func TestParsePluralRangesRejectsUnknownCategory(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	rangesPath := filepath.Join(dir, "pluralRanges.json")
	if err := os.WriteFile(rangesPath, []byte(`{"supplemental":{"plurals":{
		"en":{"pluralRange-start-one-end-sometimes":"other"}
	}}}`), 0o666); err != nil {
		t.Fatal(err)
	}

	_, err := parsePluralRanges(rangesPath, []string{"en"})
	if err == nil || !strings.Contains(err.Error(), `unknown plural range end category "sometimes"`) {
		t.Fatalf("parsePluralRanges() error = %v, want unknown range category", err)
	}

	if err := os.WriteFile(rangesPath, []byte(`{"supplemental":{"plurals":{
		"en":{"pluralRange-start-one-end-other":"sometimes"}
	}}}`), 0o666); err != nil {
		t.Fatal(err)
	}
	_, err = parsePluralRanges(rangesPath, []string{"en"})
	if err == nil || !strings.Contains(err.Error(), `unknown plural category "sometimes"`) {
		t.Fatalf("parsePluralRanges() error = %v, want unknown result category", err)
	}
}

func TestParsePluralRangesRejectsIncompleteKey(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "pluralRanges.json")
	for _, key := range []string{"pluralRange-start-other-en-one", "pluralRange-from-other-end-one", "pluralRule-count-one"} {
		writeTestFile(t, path, `{"supplemental":{"plurals":{"de":{
			"pluralRange-start-one-end-other":"other",
			"`+key+`":"one"
		}}}}`)
		_, err := parsePluralRanges(path, []string{"de"})
		if err == nil || !containsAll(err.Error(), path, "pluralRanges de", key) {
			t.Errorf("key %q: got %v, want invalid key with source context", key, err)
		}
	}
}

func TestParsePluralRangesRejectsInvalidLocale(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "pluralRanges.json")
	for _, loc := range []string{"", "  ", "pt-pt"} {
		writeTestFile(t, path, `{"supplemental":{"plurals":{
			"fr":{"pluralRange-start-one-end-one":"one"},
			"`+loc+`":{"pluralRange-start-one-end-other":"one"}
		}}}`)
		if _, err := parsePluralRanges(path, []string{"en"}); err == nil || !containsAll(err.Error(), path, "pluralRanges", "locale") {
			t.Errorf("parsePluralRanges with locale %q error = %v, want invalid locale with source context", loc, err)
		}
	}
}

func TestParsePluralRangesRejectsInvalidDataShape(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{
			name: "missing supplemental",
			body: `{}`,
		},
		{
			name: "null supplemental",
			body: `{"supplemental":null}`,
		},
		{
			name: "missing plurals",
			body: `{"supplemental":{}}`,
		},
		{
			name: "null plurals",
			body: `{"supplemental":{"plurals":null}}`,
		},
		{
			name: "empty plurals",
			body: `{"supplemental":{"plurals":{}}}`,
		},
		{
			name: "null locale ranges",
			body: `{"supplemental":{"plurals":{"en":null}}}`,
		},
		{
			name: "empty locale ranges",
			body: `{"supplemental":{"plurals":{"en":{}}}}`,
		},
		{
			name: "locale without range rules",
			body: `{"supplemental":{"plurals":{"en":{"displayName":"English"}}}}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "pluralRanges.json")
			writeTestFile(t, path, tc.body)

			if _, err := parsePluralRanges(path, []string{"en"}); err == nil {
				t.Fatal("parsePluralRanges() succeeded, want error")
			}
		})
	}
}

func TestRenderGeneratesPluralRuleFiles(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writePluralRuleFixtures(t, dir)
	out := filepath.Join(dir, "out")

	plurals, ranges := filepath.Join(dir, "plurals.json"), filepath.Join(dir, "pluralRanges.json")
	if err := Render(plurals, ranges, out, "49.0.0", testPluralLocales()); err == nil || !containsAll(err.Error(), "48.1.0", "49.0.0") {
		t.Fatalf("mismatched version: %v", err)
	}
	err := Render(plurals, ranges, out, "48.1.0", testPluralLocales())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"cardinal_rules.go", "ordinal_rules.go", "range_rules.go", "categories.go", "supported.go"} {
		raw, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Fatalf("read generated %s: %v", name, err)
		}
		if !strings.Contains(string(raw), "Code generated by tools/gen-plural-rules") {
			t.Fatalf("%s missing generated header:\n%s", name, raw)
		}
		if !strings.Contains(string(raw), "// CLDR version: 48.1.0") {
			t.Fatalf("%s header missing CLDR version read from package.json:\n%s", name, raw)
		}
	}
	cardinal, err := os.ReadFile(filepath.Join(out, "cardinal_rules.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !containsAll(string(cardinal), "func CardinalRule", `case "en", "en-US":`, "cardinalEn", "cardinalOther", "cardinalPl", "o.I.Mod(100).Between(3, 10)") {
		t.Fatalf("cardinal_rules.go missing deduplicated compiled rules:\n%s", cardinal)
	}
	if strings.Contains(string(cardinal), "func cardinalEnUS(") {
		t.Fatalf("cardinal_rules.go should deduplicate en-US into cardinalEn:\n%s", cardinal)
	}
	supported, err := os.ReadFile(filepath.Join(out, "supported.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !containsAll(string(supported), `import "slices"`, "var supportedLocales = [...]string{", "func SupportedLocales() []string", "return slices.Clone(supportedLocales[:])", `"en-US"`, `"zh-Hans-CN"`) {
		t.Fatalf("supported.go missing plural locale list:\n%s", supported)
	}
	rangeRules, err := os.ReadFile(filepath.Join(out, "range_rules.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !containsAll(string(rangeRules), "var rangeTables = [...][6][6]uint8{", "func Range(loc string, start, end pluralop.Category)", `case "en", "en-US":`, "rangeTables[idx][start][end]") {
		t.Fatalf("range_rules.go missing fixed 6x6 range table:\n%s", rangeRules)
	}
	if strings.Contains(string(rangeRules), "map[string]map[") {
		t.Fatalf("range_rules.go still uses mutable map table:\n%s", rangeRules)
	}
	if strings.Contains(string(rangeRules), "func Range(loc, typ string") {
		t.Fatalf("range_rules.go still carries plural type transport:\n%s", rangeRules)
	}
}

func TestSortedRangeKeysUsesRuntimeCategoryOrder(t *testing.T) {
	t.Parallel()

	got := sortedRangeKeys(map[RangeKey]Category{
		{Start: categoryOther, End: categoryOther}: categoryOther,
		{Start: categoryZero, End: categoryOther}:  categoryOther,
		{Start: categoryOne, End: categoryOther}:   categoryOther,
	})
	want := []RangeKey{
		{Start: categoryZero, End: categoryOther},
		{Start: categoryOne, End: categoryOther},
		{Start: categoryOther, End: categoryOther},
	}
	if len(got) != len(want) {
		t.Fatalf("sortedRangeKeys() length = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sortedRangeKeys()[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestCategoriesForRulesUsesRuntimeCategoryOrderAndOtherFallback(t *testing.T) {
	t.Parallel()

	got := categoriesForRules([]Rule{
		{Category: categoryMany},
		{Category: categoryOne},
		{Category: categoryMany},
	})
	want := []Category{categoryOne, categoryMany, categoryOther}
	if !slices.Equal(got, want) {
		t.Fatalf("categoriesForRules() = %v, want %v", got, want)
	}

	got = categoriesForRules(nil)
	want = []Category{categoryOther}
	if !slices.Equal(got, want) {
		t.Fatalf("categoriesForRules(nil) = %v, want %v", got, want)
	}
}

func TestCompileCondition(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in   string
		want string
	}{
		{in: "i = 1 and v = 0", want: "o.I.Equal(1) && o.V == 0"},
		{in: "i = 1  and  v = 0  or  n = 2", want: "(o.I.Equal(1) && o.V == 0) || ((o.W == 0 && o.I.Equal(2)))"},
		{in: "v % 010 = 0 and n % 0010 = 1", want: "(o.V % 10) == 0 && (o.W == 0 && o.I.Mod(10).Equal(1))"},
		{in: "i = 010,012..019", want: "(o.I.Equal(10) || o.I.Between(12, 19))"},
		{in: "v != 000..010", want: "(o.V < 0 || o.V > 10)"},
		{in: "v = 2147483647 and n = 9223372036854775807", want: "o.V == 2147483647 && (o.W == 0 && o.I.Equal(9223372036854775807))"},
		{in: "i % 10 = 2..4 and i % 100 != 12..14", want: "o.I.Mod(10).Between(2, 4) && o.I.Mod(100).OutsideRange(12, 14)"},
		{in: "n % 10 != 1,2", want: "(o.W != 0 || o.I.Mod(10).NotEqual(1) && o.I.Mod(10).NotEqual(2))"},
		{in: "n % 100 = 3..10", want: "(o.W == 0 && o.I.Mod(100).Between(3, 10))"},
		{in: "n = 1..4,6", want: "(o.W == 0 && (o.I.Between(1, 4) || o.I.Equal(6)))"},
		{in: "n % 100 != 3..10,12", want: "(o.W != 0 || o.I.Mod(100).OutsideRange(3, 10) && o.I.Mod(100).NotEqual(12))"},
	}
	for _, tc := range tests {
		got, err := compileCondition(tc.in)
		if err != nil {
			t.Fatalf("compileCondition(%q) error = %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("compileCondition(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestCompileConditionRejectsUnsupportedGrammar(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "relation", in: "i within 2..4", want: `unsupported plural relation "i within 2..4"`},
		{name: "operand", in: "j = 1", want: `unsupported plural operand "j"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if _, err := compileCondition(tc.in); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("compileCondition(%q) error = %v, want %q", tc.in, err, tc.want)
			}
		})
	}
}

func TestRenderRuleFileRejectsUnsupportedCondition(t *testing.T) {
	t.Parallel()

	_, err := renderRuleFile(cardinalRuleKind, map[string][]Rule{
		"en": {
			{Locale: "en", Category: categoryOne, Expr: "j = 1"},
		},
	})
	if err == nil || !strings.Contains(err.Error(), `compile cardinalEn one rule for en: unsupported plural operand "j"`) {
		t.Fatalf("renderRuleFile() error = %v, want unsupported operand context", err)
	}
}

func TestRenderRuleFileRejectsInvalidModulus(t *testing.T) {
	t.Parallel()

	for _, expr := range []string{
		"v % 0 = 0", "n % 0 = 0", "i % -1 = 0", "w % 1.5 = 1", "f % = 0",
		"v % 2147483648 = 1", "n % 9223372036854775808 = 1",
	} {
		_, err := renderRuleFile(cardinalRuleKind, map[string][]Rule{
			"en": {{Locale: "en", Category: categoryOne, Expr: expr}},
		})
		if err == nil || !containsAll(err.Error(), "one rule for en", "modulus", expr) {
			t.Errorf("renderRuleFile(%q) error = %v, want invalid modulus with rule context", expr, err)
		}
	}
}

func TestRenderRuleFileRejectsInvalidComparison(t *testing.T) {
	t.Parallel()

	for _, expr := range []string{
		"i = 1 and  and v = 0", "n = 1 or  or n = 2",
		"i = 1,,2", "f = -1", "v = 1.5", "v = 2147483648", "n = 9223372036854775808",
		"i = 3..1", "i != 1..", "w = ..2", "t = 1..2..3", "e = 0..2147483648",
	} {
		_, err := renderRuleFile(cardinalRuleKind, map[string][]Rule{
			"en": {{Locale: "en", Category: categoryOne, Expr: expr}},
		})
		if err == nil || !containsAll(err.Error(), "one rule for en", expr) {
			t.Errorf("renderRuleFile(%q) error = %v, want invalid comparison with rule context", expr, err)
		}
	}
}

func writePluralRuleFixtures(t *testing.T, dir string) {
	t.Helper()
	plurals := `{"supplemental":{"plurals-type-cardinal":{
		"en":{"displayName":"English","pluralRule-count-one":"i = 1 and v = 0 @integer 1","pluralRule-count-other":" @integer 0, 2"},
		"pl":{"pluralRule-count-one":"i = 1 and v = 0 @integer 1","pluralRule-count-few":"v = 0 and i % 10 = 2..4 and i % 100 != 12..14 @integer 2","pluralRule-count-other":" @integer 0"},
		"ar":{"pluralRule-count-few":"n % 100 = 3..10 @integer 3","pluralRule-count-other":" @integer 0"},
		"fr":{"pluralRule-count-one":"i = 0,1 @integer 0, 1","pluralRule-count-other":" @integer 2"},
		"zh":{"pluralRule-count-other":" @integer 0"}
	}}}`
	ordinals := `{"supplemental":{"plurals-type-ordinal":{
		"en":{"pluralRule-count-one":"n % 10 = 1 and n % 100 != 11 @integer 1","pluralRule-count-other":" @integer 0"},
		"pl":{"pluralRule-count-other":" @integer 0"},
		"ar":{"pluralRule-count-other":" @integer 0"},
		"fr":{"pluralRule-count-one":"n = 1 @integer 1","pluralRule-count-other":" @integer 0"},
		"zh":{"pluralRule-count-other":" @integer 0"}
	}}}`
	ranges := `{"supplemental":{"plurals":{
		"en":{"displayName":"English","pluralRange-start-one-end-other":"other","pluralRange-start-other-end-other":"other"},
		"fr":{"pluralRange-start-one-end-one":"one","pluralRange-start-one-end-other":"other","pluralRange-start-other-end-other":"other"}
	}}}`
	pkg := `{"name":"cldr-core","version":"48.1.0"}`
	for name, data := range map[string]string{"plurals.json": plurals, "ordinals.json": ordinals, "pluralRanges.json": ranges, "package.json": pkg} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o666); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
}

func writeTestFile(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o666); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func testPluralLocales() []string {
	return []string{"ar", "en", "en-US", "fr", "pl", "zh", "zh-Hans", "zh-Hans-CN"}
}

func containsAll(s string, needles ...string) bool {
	for _, needle := range needles {
		if !strings.Contains(s, needle) {
			return false
		}
	}
	return true
}

func TestReadCLDRVersion(t *testing.T) {
	t.Parallel()

	t.Run("beside plurals", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"cldr-core","version":"99.9.9"}`), 0o666); err != nil {
			t.Fatal(err)
		}
		got, err := readCLDRVersion(filepath.Join(dir, "plurals.json"))
		if err != nil {
			t.Fatal(err)
		}
		if got != "99.9.9" {
			t.Fatalf("readCLDRVersion = %q, want 99.9.9", got)
		}
	})

	t.Run("one directory up (real layout)", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "package.json"), []byte(`{"name":"cldr-core","version":"48.1.0"}`), 0o666); err != nil {
			t.Fatal(err)
		}
		supplemental := filepath.Join(root, "supplemental")
		if err := os.MkdirAll(supplemental, 0o777); err != nil {
			t.Fatal(err)
		}
		got, err := readCLDRVersion(filepath.Join(supplemental, "plurals.json"))
		if err != nil {
			t.Fatal(err)
		}
		if got != "48.1.0" {
			t.Fatalf("readCLDRVersion = %q, want 48.1.0", got)
		}
	})

	t.Run("missing errors", func(t *testing.T) {
		t.Parallel()
		if _, err := readCLDRVersion(filepath.Join(t.TempDir(), "plurals.json")); err == nil {
			t.Fatal("readCLDRVersion did not error on missing package.json")
		}
	})
}

func TestPluralInputVersionsMustAgree(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, cardinal, ranges string
		fail                   bool
	}{
		{"matching copies", `{"name":"cldr-core","version":"48.1.0"}`, `{"name":"cldr-core","version":"48.1.0"}`, false},
		{"mixed versions", `{"name":"cldr-core","version":"48.1.0"}`, `{"name":"cldr-core","version":"47.0.0"}`, true},
		{"wrong name", `{"name":"wrong","version":"48.1.0"}`, `{"name":"cldr-core","version":"48.1.0"}`, true},
		{"missing metadata", `{"name":"cldr-core","version":"48.1.0"}`, "", true},
		{"invalid JSON", `{"name":"cldr-core","version":"48.1.0"}`, "{", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			paths := []string{filepath.Join(root, "a", "supplemental", "plurals.json"), filepath.Join(root, "b", "supplemental", "pluralRanges.json")}
			for i, meta := range []string{tc.cardinal, tc.ranges} {
				if err := os.MkdirAll(filepath.Dir(paths[i]), 0o755); err != nil {
					t.Fatal(err)
				}
				if meta != "" {
					if err := os.WriteFile(filepath.Join(root, string(rune('a'+i)), "package.json"), []byte(meta), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
			_, err := validatePluralInputVersions(paths[0], paths[1])
			if (err != nil) != tc.fail {
				t.Fatalf("validatePluralInputVersions error = %v, fail=%v", err, tc.fail)
			}
		})
	}
}
