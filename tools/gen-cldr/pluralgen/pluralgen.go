package pluralgen

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"flag"
	"fmt"
	"go/format"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	pluralop "github.com/agentable/go-intl/internal/plural"
	"github.com/agentable/go-intl/tools/internal/localeprofile"
)

type Category = pluralop.Category

const (
	categoryZero  Category = pluralop.Zero
	categoryOne   Category = pluralop.One
	categoryTwo   Category = pluralop.Two
	categoryFew   Category = pluralop.Few
	categoryMany  Category = pluralop.Many
	categoryOther Category = pluralop.Other
)

type pluralRuleKind string

const (
	cardinalRuleKind pluralRuleKind = "cardinal"
	ordinalRuleKind  pluralRuleKind = "ordinal"

	ordinalRulesFilename  = "ordinals.json"
	pluralRangesKey       = "plurals"
	pluralRuleCountPrefix = "pluralRule-count-"
)

func (kind pluralRuleKind) cldrTypeKey() string {
	return "plurals-type-" + string(kind)
}

func (kind pluralRuleKind) outputFile() string {
	return string(kind) + "_rules.go"
}

func (kind pluralRuleKind) title() string {
	switch kind {
	case cardinalRuleKind:
		return "Cardinal"
	case ordinalRuleKind:
		return "Ordinal"
	default:
		return ""
	}
}

type RangeKey struct {
	Start Category
	End   Category
}

type Rule struct {
	Locale   string
	Category Category
	Expr     string
}

var categoryOrder = [...]Category{
	categoryZero,
	categoryOne,
	categoryTwo,
	categoryFew,
	categoryMany,
	categoryOther,
}

// Run executes plural-rule code generation using the CLI flag syntax.
func Run(args []string) error {
	return run(args)
}

func run(args []string) error {
	fs := flag.NewFlagSet("gen-plural-rules", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	pluralsPath := fs.String("plurals", "", "path to cldr-core/supplemental/plurals.json")
	rangesPath := fs.String("ranges", "", "path to cldr-core/supplemental/pluralRanges.json")
	outDir := fs.String("out", "", "output directory for internal/cldr/plural")
	profilePath := fs.String("profile", "", "path to tools/locale-profile.json")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *pluralsPath == "" || *rangesPath == "" || *outDir == "" || *profilePath == "" {
		return fmt.Errorf("usage: gen-plural-rules -plurals <plurals.json> -ranges <pluralRanges.json> -out <internal/cldr/plural> -profile <tools/locale-profile.json>")
	}
	version, err := validatePluralInputVersions(*pluralsPath, *rangesPath)
	if err != nil {
		return err
	}
	cldrVersion = version
	profile, err := localeprofile.Read(*profilePath)
	if err != nil {
		return err
	}
	cardinal, ordinal, err := parsePluralRules(*pluralsPath, profile.Locales)
	if err != nil {
		return err
	}
	ranges, err := parsePluralRanges(*rangesPath, profile.Locales)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*outDir, 0o750); err != nil {
		return fmt.Errorf("mkdir %s: %w", *outDir, err)
	}
	cardinalSource, err := renderRuleFile(cardinalRuleKind, cardinal)
	if err != nil {
		return err
	}
	ordinalSource, err := renderRuleFile(ordinalRuleKind, ordinal)
	if err != nil {
		return err
	}
	files := map[string]string{
		cardinalRuleKind.outputFile(): cardinalSource,
		ordinalRuleKind.outputFile():  ordinalSource,
		"range_rules.go":              renderRangeFile(ranges),
		"categories.go":               renderCategoriesFile(cardinal, ordinal),
		"supported.go":                renderSupportedFile(cardinal),
	}
	for name, source := range files {
		if err := writeGoFile(filepath.Join(*outDir, name), source); err != nil {
			return err
		}
	}
	return nil
}

func parsePluralRules(path string, locales []string) (map[string][]Rule, map[string][]Rule, error) {
	cardinal, err := parsePluralRulesJSON(path, cardinalRuleKind)
	if err != nil {
		return nil, nil, err
	}
	ordinalPath := filepath.Join(filepath.Dir(path), ordinalRulesFilename)
	ordinal, err := parsePluralRulesJSON(ordinalPath, ordinalRuleKind)
	if err != nil {
		return nil, nil, err
	}
	cardinal, err = activeRules(cardinalRuleKind, cardinal, locales)
	if err != nil {
		return nil, nil, err
	}
	ordinal, err = activeRules(ordinalRuleKind, ordinal, locales)
	if err != nil {
		return nil, nil, err
	}
	return cardinal, ordinal, nil
}

func parsePluralRulesJSON(path string, kind pluralRuleKind) (map[string][]Rule, error) {
	raw, err := readSupplementalMap(path, kind.cldrTypeKey())
	if err != nil {
		return nil, err
	}
	var byLocale map[string]map[string]string
	typeKey := kind.cldrTypeKey()
	if err := json.Unmarshal(raw, &byLocale); err != nil {
		return nil, fmt.Errorf("parse %s %s: %w", path, typeKey, err)
	}
	if len(byLocale) == 0 {
		return nil, fmt.Errorf("parse %s %s: plural locale map missing", path, typeKey)
	}
	out := make(map[string][]Rule, len(byLocale))
	for _, loc := range slices.Sorted(maps.Keys(byLocale)) {
		rules, err := parsePluralLocaleRules(path, typeKey, loc, byLocale[loc])
		if err != nil {
			return nil, err
		}
		out[loc] = rules
	}
	return out, nil
}

func readSupplementalMap(path, key string) (jsontext.Value, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var doc struct {
		Supplemental map[string]jsontext.Value `json:"supplemental"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if doc.Supplemental == nil {
		return nil, fmt.Errorf("parse %s: supplemental data missing", path)
	}
	payload, ok := doc.Supplemental[key]
	if !ok || len(payload) == 0 {
		return nil, fmt.Errorf("parse %s %s: data missing", path, key)
	}
	return payload, nil
}

func parsePluralLocaleRules(path, typeKey, loc string, rules map[string]string) ([]Rule, error) {
	if len(rules) == 0 {
		return nil, fmt.Errorf("parse %s %s %s: plural rules missing", path, typeKey, loc)
	}
	out := make([]Rule, 0, len(rules))
	for _, key := range slices.Sorted(maps.Keys(rules)) {
		categoryName, ok := strings.CutPrefix(key, pluralRuleCountPrefix)
		if !ok {
			continue
		}
		category, ok := pluralop.ParseCategory(categoryName)
		if !ok {
			return nil, fmt.Errorf("parse %s %s %s: unknown plural category %q", path, typeKey, loc, categoryName)
		}
		expr, _, _ := strings.Cut(rules[key], "@")
		out = append(out, Rule{Locale: loc, Category: category, Expr: strings.TrimSpace(expr)})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("parse %s %s %s: plural rules missing", path, typeKey, loc)
	}
	return out, nil
}

func parsePluralRanges(path string, locales []string) (map[string]map[RangeKey]Category, error) {
	raw, err := readSupplementalMap(path, pluralRangesKey)
	if err != nil {
		return nil, err
	}
	var byLocale map[string]map[string]string
	if err := json.Unmarshal(raw, &byLocale); err != nil {
		return nil, fmt.Errorf("parse %s pluralRanges: %w", path, err)
	}
	if len(byLocale) == 0 {
		return nil, fmt.Errorf("parse %s pluralRanges: locale map missing", path)
	}
	out := make(map[string]map[RangeKey]Category)
	for _, loc := range slices.Sorted(maps.Keys(byLocale)) {
		ranges, err := parsePluralLocaleRanges(path, loc, byLocale[loc])
		if err != nil {
			return nil, err
		}
		out[loc] = ranges
	}
	return filterActiveRanges(out, locales), nil
}

func parsePluralLocaleRanges(path, loc string, rules map[string]string) (map[RangeKey]Category, error) {
	if len(rules) == 0 {
		return nil, fmt.Errorf("parse %s pluralRanges %s: range rules missing", path, loc)
	}
	ranges := make(map[RangeKey]Category)
	for _, key := range slices.Sorted(maps.Keys(rules)) {
		rangeKey, ok, err := parseRangeRuleKey(key)
		if err != nil {
			return nil, fmt.Errorf("parse %s pluralRanges %s key %q: %w", path, loc, key, err)
		}
		if !ok {
			continue
		}
		resultName := rules[key]
		result, ok := pluralop.ParseCategory(resultName)
		if !ok {
			return nil, fmt.Errorf("parse %s pluralRanges %s key %q: unknown plural category %q", path, loc, key, resultName)
		}
		ranges[rangeKey] = result
	}
	if len(ranges) == 0 {
		return nil, fmt.Errorf("parse %s pluralRanges %s: range rules missing", path, loc)
	}
	return ranges, nil
}

func parseRangeRuleKey(key string) (RangeKey, bool, error) {
	const prefix = "pluralRange-start-"
	key, ok := strings.CutPrefix(key, prefix)
	if !ok {
		return RangeKey{}, false, nil
	}
	start, rest, ok := strings.Cut(key, "-end-")
	if !ok {
		return RangeKey{}, false, nil
	}
	startCategory, ok := pluralop.ParseCategory(start)
	if !ok {
		return RangeKey{}, false, fmt.Errorf("unknown plural range start category %q", start)
	}
	endCategory, ok := pluralop.ParseCategory(rest)
	if !ok {
		return RangeKey{}, false, fmt.Errorf("unknown plural range end category %q", rest)
	}
	return RangeKey{Start: startCategory, End: endCategory}, true, nil
}

func activeRules(kind pluralRuleKind, rules map[string][]Rule, locales []string) (map[string][]Rule, error) {
	out := make(map[string][]Rule, len(locales))
	for _, loc := range locales {
		matching := pluralRulesForLocale(loc, rules)
		if matching == nil {
			return nil, fmt.Errorf("%s rule for active locale %q is missing", kind, loc)
		}
		out[loc] = cloneRules(loc, matching)
	}
	return out, nil
}

func filterActiveRanges(ranges map[string]map[RangeKey]Category, locales []string) map[string]map[RangeKey]Category {
	out := make(map[string]map[RangeKey]Category, len(locales))
	for _, loc := range locales {
		if matching := pluralRulesForLocale(loc, ranges); matching != nil {
			out[loc] = matching
		}
	}
	return out
}

func pluralRulesForLocale[T any](locale string, rules map[string]T) T {
	for candidate := locale; candidate != ""; {
		if matching, ok := rules[candidate]; ok {
			return matching
		}
		idx := strings.LastIndexByte(candidate, '-')
		if idx < 0 {
			break
		}
		candidate = candidate[:idx]
	}
	return rules[""]
}

func cloneRules(locale string, rules []Rule) []Rule {
	out := make([]Rule, len(rules))
	for i, rule := range rules {
		rule.Locale = locale
		out[i] = rule
	}
	return out
}

func renderRuleFile(kind pluralRuleKind, rules map[string][]Rule) (string, error) {
	name := kind.title()
	locales := sortedRuleLocales(rules)

	type ruleGroup struct {
		funcName string
		body     string
		locales  []string
	}
	var groups []ruleGroup
	byBody := make(map[string]int, len(locales))
	for _, loc := range locales {
		body, err := compileRuleBody(string(kind)+funcSuffix(loc), rules[loc])
		if err != nil {
			return "", err
		}
		if idx, ok := byBody[body]; ok {
			groups[idx].locales = append(groups[idx].locales, loc)
			continue
		}
		fnName := string(kind) + funcSuffix(loc)
		if body == "\treturn pluralop.Other\n" {
			fnName = string(kind) + "Other"
		}
		byBody[body] = len(groups)
		groups = append(groups, ruleGroup{funcName: fnName, body: body, locales: []string{loc}})
	}

	var b strings.Builder
	writeHeader(&b)
	b.WriteString("package plural\n\n")
	b.WriteString("import pluralop \"github.com/agentable/go-intl/internal/plural\"\n\n")
	fmt.Fprintf(&b, "func %sRule(loc string) (func(pluralop.OperandsRecord) pluralop.Category, bool) {\n", name)
	b.WriteString("\tswitch loc {\n")
	for _, g := range groups {
		b.WriteString("\tcase ")
		for i, loc := range g.locales {
			if i > 0 {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "%q", loc)
		}
		fmt.Fprintf(&b, ":\n\t\treturn %s, true\n", g.funcName)
	}
	b.WriteString("\t}\n\treturn nil, false\n")
	b.WriteString("}\n\n")
	for _, g := range groups {
		if g.body == "\treturn pluralop.Other\n" {
			fmt.Fprintf(&b, "func %s(pluralop.OperandsRecord) pluralop.Category {\n%s}\n\n", g.funcName, g.body)
		} else {
			fmt.Fprintf(&b, "func %s(o pluralop.OperandsRecord) pluralop.Category {\n%s}\n\n", g.funcName, g.body)
		}
	}
	return b.String(), nil
}

func compileRuleBody(name string, rules []Rule) (string, error) {
	var b strings.Builder
	for _, category := range categoryOrder[:] {
		if category == categoryOther {
			continue
		}
		rule, ok := findRule(rules, category)
		if !ok || rule.Expr == "" {
			continue
		}
		condition, err := compileCondition(rule.Expr)
		if err != nil {
			return "", fmt.Errorf("compile %s %s rule for %s: %w", name, category.String(), rule.Locale, err)
		}
		fmt.Fprintf(&b, "\tif %s {\n\t\treturn %s\n\t}\n", condition, categoryConst(category))
	}
	b.WriteString("\treturn pluralop.Other\n")
	return b.String(), nil
}

func renderRangeFile(ranges map[string]map[RangeKey]Category) string {
	type rangeMatrix [6][6]uint8
	type matrixGroup struct {
		matrix  rangeMatrix
		locales []string
	}
	var groups []matrixGroup
	byMatrix := make(map[rangeMatrix]int)
	for _, loc := range slices.Sorted(maps.Keys(ranges)) {
		var m rangeMatrix
		for key, res := range ranges[loc] {
			m[key.Start][key.End] = uint8(res) + 1 // #nosec G115 -- Category is 0..5.
		}
		if idx, ok := byMatrix[m]; ok {
			groups[idx].locales = append(groups[idx].locales, loc)
			continue
		}
		byMatrix[m] = len(groups)
		groups = append(groups, matrixGroup{matrix: m, locales: []string{loc}})
	}

	var b strings.Builder
	writeHeader(&b)
	b.WriteString("package plural\n\n")
	b.WriteString("import pluralop \"github.com/agentable/go-intl/internal/plural\"\n\n")
	b.WriteString("// rangeTables stores deduplicated 6x6 plural range matrices (0=absent, 1..6=Category+1).\n")
	b.WriteString("var rangeTables = [...][6][6]uint8{\n")
	for _, g := range groups {
		b.WriteString("\t{\n")
		for start := range 6 {
			hasRow := false
			for end := range 6 {
				if g.matrix[start][end] != 0 {
					hasRow = true
					break
				}
			}
			if !hasRow {
				continue
			}
			fmt.Fprintf(&b, "\t\t%d: {", start)
			first := true
			for end := range 6 {
				if v := g.matrix[start][end]; v != 0 {
					if !first {
						b.WriteString(", ")
					}
					fmt.Fprintf(&b, "%d: %d", end, v)
					first = false
				}
			}
			b.WriteString("},\n")
		}
		b.WriteString("\t},\n")
	}
	b.WriteString("}\n\n")
	b.WriteString("func Range(loc string, start, end pluralop.Category) (pluralop.Category, bool) {\n")
	b.WriteString("\tif start > pluralop.Other || end > pluralop.Other {\n\t\treturn 0, false\n\t}\n")
	b.WriteString("\tvar idx int\n")
	b.WriteString("\tswitch loc {\n")
	for i, g := range groups {
		b.WriteString("\tcase ")
		for j, loc := range g.locales {
			if j > 0 {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "%q", loc)
		}
		fmt.Fprintf(&b, ":\n\t\tidx = %d\n", i)
	}
	b.WriteString("\tdefault:\n\t\treturn 0, false\n")
	b.WriteString("\t}\n")
	b.WriteString("\tv := rangeTables[idx][start][end]\n")
	b.WriteString("\tif v == 0 {\n\t\treturn 0, false\n\t}\n")
	b.WriteString("\treturn pluralop.Category(v - 1), true\n")
	b.WriteString("}\n")
	return b.String()
}

func renderCategoriesFile(cardinal, ordinal map[string][]Rule) string {
	type catSet struct {
		name string
		cats []Category
	}
	var sets []catSet
	byKey := make(map[string]string)
	intern := func(cats []Category) string {
		var key strings.Builder
		var name strings.Builder
		name.WriteString("cat")
		for _, c := range cats {
			s := c.String()
			key.WriteString(s)
			key.WriteByte(',')
			name.WriteString(strings.ToUpper(s[:1]))
			name.WriteString(s[1:])
		}
		k := key.String()
		if existing, ok := byKey[k]; ok {
			return existing
		}
		n := name.String()
		byKey[k] = n
		sets = append(sets, catSet{name: n, cats: cats})
		return n
	}

	groupBySet := func(rules map[string][]Rule) ([]string, map[string][]string) {
		var order []string
		grouped := make(map[string][]string)
		for _, loc := range sortedRuleLocales(rules) {
			setName := intern(categoriesForRules(rules[loc]))
			if _, ok := grouped[setName]; !ok {
				order = append(order, setName)
			}
			grouped[setName] = append(grouped[setName], loc)
		}
		return order, grouped
	}

	ordOrder, ordGrouped := groupBySet(ordinal)
	cardOrder, cardGrouped := groupBySet(cardinal)
	otherName := intern([]Category{categoryOther})

	var b strings.Builder
	writeHeader(&b)
	b.WriteString("package plural\n\n")
	b.WriteString("import (\n\t\"slices\"\n\n\tpluralop \"github.com/agentable/go-intl/internal/plural\"\n)\n\n")
	b.WriteString("var (\n")
	for _, s := range sets {
		fmt.Fprintf(&b, "\t%s = [...]pluralop.Category{", s.name)
		for i, c := range s.cats {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(categoryConst(c))
		}
		b.WriteString("}\n")
	}
	b.WriteString(")\n\n")
	b.WriteString("func Categories(loc, typ string) []pluralop.Category {\n")
	fmt.Fprintf(&b, "\tif typ == %q {\n\t\tswitch loc {\n", ordinalRuleKind)
	for _, setName := range ordOrder {
		b.WriteString("\t\tcase ")
		for i, loc := range ordGrouped[setName] {
			if i > 0 {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "%q", loc)
		}
		fmt.Fprintf(&b, ":\n\t\t\treturn slices.Clone(%s[:])\n", setName)
	}
	fmt.Fprintf(&b, "\t\t}\n\t\treturn slices.Clone(%s[:])\n\t}\n", otherName)
	b.WriteString("\tswitch loc {\n")
	for _, setName := range cardOrder {
		b.WriteString("\tcase ")
		for i, loc := range cardGrouped[setName] {
			if i > 0 {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "%q", loc)
		}
		fmt.Fprintf(&b, ":\n\t\treturn slices.Clone(%s[:])\n", setName)
	}
	fmt.Fprintf(&b, "\t}\n\treturn slices.Clone(%s[:])\n}\n", otherName)
	return b.String()
}

func renderSupportedFile(rules map[string][]Rule) string {
	var b strings.Builder
	writeHeader(&b)
	b.WriteString("package plural\n\n")
	b.WriteString("import \"slices\"\n\n")
	b.WriteString("var supportedLocales = [...]string{\n")
	for _, loc := range sortedRuleLocales(rules) {
		fmt.Fprintf(&b, "\t%q,\n", loc)
	}
	b.WriteString("}\n\n")
	b.WriteString("func SupportedLocales() []string {\n")
	b.WriteString("\treturn slices.Clone(supportedLocales[:])\n")
	b.WriteString("}\n")
	return b.String()
}

func compileCondition(expr string) (string, error) {
	orTerms := splitRuleExpr(expr, " or ")
	if len(orTerms) == 1 {
		return compileAndCondition(orTerms[0])
	}
	compiled := make([]string, len(orTerms))
	for i, term := range orTerms {
		condition, err := compileAndCondition(term)
		if err != nil {
			return "", err
		}
		compiled[i] = "(" + condition + ")"
	}
	return strings.Join(compiled, " || "), nil
}

func compileAndCondition(expr string) (string, error) {
	andTerms := splitRuleExpr(expr, " and ")
	compiled := make([]string, len(andTerms))
	for i, term := range andTerms {
		relation, err := compileRelation(term)
		if err != nil {
			return "", err
		}
		compiled[i] = relation
	}
	return strings.Join(compiled, " && "), nil
}

func compileRelation(term string) (string, error) {
	term = strings.TrimSpace(term)
	left, right, negated, ok := splitRelation(term)
	if !ok {
		return "", fmt.Errorf("unsupported plural relation %q", term)
	}
	value, err := compileOperand(left)
	if err != nil {
		return "", err
	}
	parts := strings.Split(right, ",")
	compiled := make([]string, len(parts))
	hasRange := false
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if start, end, ok := strings.Cut(part, ".."); ok {
			hasRange = true
			compiled[i] = compileRange(value, start, end, negated)
			continue
		}
		compiled[i] = compileEquals(value, part, negated)
	}
	// CLDR ranges contain integers only. W ignores visible trailing zeros,
	// so 3.0 is a member of 3..10 but 3.5 is not, even after modulo.
	integerRange := value.fractional && hasRange
	if negated {
		expr := strings.Join(compiled, " && ")
		if integerRange {
			return "(o.W != 0 || " + expr + ")", nil
		}
		return expr, nil
	}
	expr := strings.Join(compiled, " || ")
	if len(compiled) > 1 {
		expr = "(" + expr + ")"
	}
	if integerRange {
		return "(o.W == 0 && " + expr + ")", nil
	}
	return expr, nil
}

func splitRelation(term string) (left string, right string, negated bool, ok bool) {
	if left, right, ok := strings.Cut(term, " != "); ok {
		return strings.TrimSpace(left), right, true, true
	}
	if left, right, ok := strings.Cut(term, " = "); ok {
		return strings.TrimSpace(left), right, false, true
	}
	return "", "", false, false
}

type compiledOperand struct {
	expr       string
	exact      bool
	fractional bool
}

func compileOperand(expr string) (compiledOperand, error) {
	operand, mod, hasMod := strings.Cut(expr, "%")
	operand = strings.TrimSpace(operand)
	value, ok := operandExpr(operand)
	if !ok {
		return compiledOperand{}, fmt.Errorf("unsupported plural operand %q", operand)
	}
	if !hasMod {
		return value, nil
	}
	mod = strings.TrimSpace(mod)
	if value.exact {
		value.expr += ".Mod(" + mod + ")"
	} else {
		value.expr = "(" + value.expr + " % " + mod + ")"
	}
	return value, nil
}

func operandExpr(operand string) (compiledOperand, bool) {
	switch operand {
	case "n":
		return compiledOperand{expr: "o.N", exact: true, fractional: true}, true
	case "i":
		return compiledOperand{expr: "o.I", exact: true}, true
	case "v":
		return compiledOperand{expr: "o.V"}, true
	case "w":
		return compiledOperand{expr: "o.W"}, true
	case "f":
		return compiledOperand{expr: "o.F", exact: true}, true
	case "t":
		return compiledOperand{expr: "o.T", exact: true}, true
	case "c":
		return compiledOperand{expr: "o.C"}, true
	case "e":
		return compiledOperand{expr: "o.E"}, true
	default:
		return compiledOperand{}, false
	}
}

func compileRange(value compiledOperand, start, end string, negated bool) string {
	start = strings.TrimSpace(start)
	end = strings.TrimSpace(end)
	if value.exact {
		if negated {
			return value.expr + ".OutsideRange(" + start + ", " + end + ")"
		}
		return value.expr + ".Between(" + start + ", " + end + ")"
	}
	if negated {
		return "(" + value.expr + " < " + start + " || " + value.expr + " > " + end + ")"
	}
	return "(" + value.expr + " >= " + start + " && " + value.expr + " <= " + end + ")"
}

func compileEquals(value compiledOperand, want string, negated bool) string {
	want = strings.TrimSpace(want)
	if value.exact {
		if negated {
			return value.expr + ".NotEqual(" + want + ")"
		}
		return value.expr + ".Equal(" + want + ")"
	}
	op := "=="
	if negated {
		op = "!="
	}
	return value.expr + " " + op + " " + want
}

func splitRuleExpr(expr, sep string) []string {
	raw := strings.Split(expr, sep)
	out := make([]string, 0, len(raw))
	for _, part := range raw {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func findRule(rules []Rule, category Category) (Rule, bool) {
	for _, rule := range rules {
		if rule.Category == category {
			return rule, true
		}
	}
	return Rule{}, false
}

func categoriesForRules(rules []Rule) []Category {
	seen := make(map[Category]bool, len(rules)+1)
	for _, rule := range rules {
		seen[rule.Category] = true
	}
	seen[categoryOther] = true
	out := make([]Category, 0, len(seen))
	for _, category := range categoryOrder[:] {
		if seen[category] {
			out = append(out, category)
		}
	}
	return out
}

func categoryConst(category Category) string {
	switch category {
	case categoryZero:
		return "pluralop.Zero"
	case categoryOne:
		return "pluralop.One"
	case categoryTwo:
		return "pluralop.Two"
	case categoryFew:
		return "pluralop.Few"
	case categoryMany:
		return "pluralop.Many"
	default:
		return "pluralop.Other"
	}
}

func sortedRuleLocales(rules map[string][]Rule) []string {
	return slices.Sorted(maps.Keys(rules))
}

func sortedRangeKeys(ranges map[RangeKey]Category) []RangeKey {
	return slices.SortedFunc(maps.Keys(ranges), func(a, b RangeKey) int {
		if a.Start != b.Start {
			return categoryOrderIndex(a.Start) - categoryOrderIndex(b.Start)
		}
		return categoryOrderIndex(a.End) - categoryOrderIndex(b.End)
	})
}

func categoryOrderIndex(category Category) int {
	for i, candidate := range categoryOrder[:] {
		if category == candidate {
			return i
		}
	}
	return len(categoryOrder)
}

func funcSuffix(locale string) string {
	var b strings.Builder
	upperNext := true
	for _, r := range locale {
		if r == '-' || r == '_' {
			upperNext = true
			continue
		}
		if upperNext {
			b.WriteString(strings.ToUpper(string(r)))
			upperNext = false
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// cldrVersion is the CLDR release the current run generates from, set in run()
// from the source cldr-core/package.json so the generated header can never drift
// from the data — the same single source of truth gen-cldr reads.
var cldrVersion string

func writeHeader(b *strings.Builder) {
	b.WriteString("// Code generated by tools/gen-plural-rules; DO NOT EDIT.\n")
	fmt.Fprintf(b, "// CLDR version: %s\n\n", cldrVersion)
}

// validatePluralInputVersions keeps all three rule families on one CLDR
// release even when range data comes from a separate installation.
func validatePluralInputVersions(pluralsPath, rangesPath string) (string, error) {
	cardinal, err := readCLDRVersion(pluralsPath)
	if err != nil {
		return "", err
	}
	ordinal, err := readCLDRVersion(filepath.Join(filepath.Dir(pluralsPath), ordinalRulesFilename))
	if err != nil {
		return "", err
	}
	ranges, err := readCLDRVersion(rangesPath)
	if err != nil {
		return "", err
	}
	if cardinal != ordinal || cardinal != ranges {
		return "", fmt.Errorf("CLDR plural input versions differ: cardinal %q, ordinal %q, ranges %q", cardinal, ordinal, ranges)
	}
	return cardinal, nil
}

// readCLDRVersion reads the cldr-core package identity near a supplemental
// input. Flat test fixtures may place package.json next to the JSON file.
func readCLDRVersion(inputPath string) (string, error) {
	dir := filepath.Dir(inputPath)
	for _, pkgPath := range []string{filepath.Join(dir, "package.json"), filepath.Join(dir, "..", "package.json")} {
		data, err := os.ReadFile(pkgPath)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("read %s: %w", pkgPath, err)
		}
		var pkg struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		}
		if err := json.Unmarshal(data, &pkg); err != nil {
			return "", fmt.Errorf("parse %s: %w", pkgPath, err)
		}
		if pkg.Name != "cldr-core" || pkg.Version == "" {
			return "", fmt.Errorf("CLDR package %s: expected name cldr-core and nonempty version, got %q %q", pkgPath, pkg.Name, pkg.Version)
		}
		return pkg.Version, nil
	}
	return "", fmt.Errorf("cldr-core package.json missing near %s", inputPath)
}

func writeGoFile(path, source string) error {
	formatted, err := format.Source([]byte(source))
	if err != nil {
		return fmt.Errorf("format %s: %w\n%s", path, err, source)
	}
	if err := os.WriteFile(path, formatted, 0o600); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
