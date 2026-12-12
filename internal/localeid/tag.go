package localeid

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
)

type languageAliasRecord struct {
	from, to string
	once     sync.Once
	rule     *languageAlias
}

type languageAlias struct {
	from, to aliasSubtags
	score    int
}

type aliasSubtags struct {
	lang, script, region string
	variants             []string
}

func splitAlias(tag Tag) aliasSubtags {
	lang, script, region := Parts(tag)
	return aliasSubtags{lang, script, region, VariantSubtags(tag)}
}

func (record *languageAliasRecord) compile() {
	// CLDR also lists legacy aliases outside the Unicode language ID grammar.
	parts := strings.Split(record.from, "-")
	if unicodeLanguageIDLength(parts) != len(parts) {
		return
	}
	from := splitAlias(Tag(record.from))
	// Rank by subtag count, breaking ties by language, script, then region.
	score := len(from.variants) * 16
	if from.lang != "und" {
		score += 24
	}
	if from.script != "" {
		score += 20
	}
	if from.region != "" {
		score += 18
	}
	record.rule = &languageAlias{from: from, to: splitAlias(Tag(record.to)), score: score}
}

// Skip the wildcard group for ordinary IDs when every rule needs a variant.
var wildcardAliasesNeedVariant = func() bool {
	records := languageAliases["und"]
	for i := range records {
		if len(VariantSubtags(Tag(records[i].from))) == 0 {
			return false
		}
	}
	return true
}()

func bestLanguageAlias(lang, script, region string, variants []string) *languageAlias {
	var best *languageAliasRecord
	for _, group := range []string{lang, "und"} {
		if group == "und" && len(variants) == 0 && wildcardAliasesNeedVariant {
			break
		}
		records := languageAliases[group]
		for i := range records {
			record := &records[i]
			record.once.Do(record.compile)
			rule := record.rule
			if rule == nil || !rule.from.matches(script, region, variants) {
				continue
			}
			if best == nil || rule.score > best.rule.score || rule.score == best.rule.score && record.from < best.from {
				best = record
			}
		}
		if group == "und" {
			break
		}
	}
	if best == nil {
		return nil
	}
	return best.rule
}

func (from aliasSubtags) matches(script, region string, variants []string) bool {
	if from.script != "" && from.script != script || from.region != "" && from.region != region {
		return false
	}
	for _, variant := range from.variants {
		if !slices.Contains(variants, variant) {
			return false
		}
	}
	return true
}

var ErrInvalidLanguageTag = errors.New("invalid Unicode language tag")

// Tag holds a canonical Unicode identity independently of registry coverage.
// Its zero value denotes und. Public callers construct locale.Locale instead.
type Tag string

func (t Tag) String() string {
	if t == "" {
		return "und"
	}
	return string(t)
}

// ParseLanguageID accepts only a Unicode language identifier without extensions.
func ParseLanguageID(s string, maximize SubtagMaximizer) (Tag, error) {
	parts := strings.Split(asciiLower(s), "-")
	if unicodeLanguageIDLength(parts) != len(parts) {
		return "", ErrInvalidLanguageTag
	}
	base, err := canonicalLanguageID(parts, maximize)
	return Tag(base), err
}

// ParseTag validates syntax before canonicalization can erase duplicate subtags.
func ParseTag(s string, maximize SubtagMaximizer) (Tag, error) {
	parts := strings.Split(asciiLower(s), "-")
	n := unicodeLanguageIDLength(parts)
	if n == 0 {
		return "", ErrInvalidLanguageTag
	}
	base, err := canonicalLanguageID(parts[:n], maximize)
	if err != nil {
		return "", err
	}
	extensions := map[string]string{}
	for i := n; i < len(parts); {
		key := parts[i]
		i++
		if len(key) != 1 || !asciiAlnum(key) {
			return "", ErrInvalidLanguageTag
		}
		if _, exists := extensions[key]; exists {
			return "", ErrInvalidLanguageTag
		}
		start := i
		if key == "x" {
			for ; i < len(parts); i++ {
				if len(parts[i]) < 1 || len(parts[i]) > 8 || !asciiAlnum(parts[i]) {
					return "", ErrInvalidLanguageTag
				}
			}
		} else {
			for i < len(parts) && len(parts[i]) != 1 {
				if len(parts[i]) < 2 || len(parts[i]) > 8 || !asciiAlnum(parts[i]) {
					return "", ErrInvalidLanguageTag
				}
				i++
			}
		}
		if start == i {
			return "", ErrInvalidLanguageTag
		}
		value := strings.Join(parts[start:i], "-")
		switch key {
		case "u":
			ext, err := parseUnicodeExtensionParts(parts[start:i])
			if err != nil {
				return "", err
			}
			value = strings.Join(ext.Parts(), "-")
		case "t":
			value, err = canonicalTransformed(parts[start:i], maximize)
			if err != nil {
				return "", err
			}
		}
		extensions[key] = value
	}
	var result strings.Builder
	result.WriteString(base)
	for _, key := range slices.Sorted(maps.Keys(extensions)) {
		if key != "x" {
			result.WriteString("-" + key + "-" + extensions[key])
		}
	}
	if value, ok := extensions["x"]; ok {
		result.WriteString("-x-" + value)
	}
	return Tag(result.String()), nil
}

func canonicalTransformed(parts []string, maximize SubtagMaximizer) (string, error) {
	i := 0
	var out []string
	if IsUnicodeLanguageSubtag(parts[0]) {
		i = unicodeLanguageIDLength(parts)
		if i == 0 {
			return "", ErrInvalidLanguageTag
		}
		base, err := canonicalLanguageID(parts[:i], maximize)
		if err != nil {
			return "", err
		}
		out = append(out, asciiLower(base))
	}
	fields := map[string]string{}
	for i < len(parts) {
		key := parts[i]
		if !IsTransformedKey(key) {
			return "", ErrInvalidLanguageTag
		}
		i++
		start := i
		for i < len(parts) && isUnicodeExtensionSubtag(parts[i]) {
			i++
		}
		if i == start {
			return "", ErrInvalidLanguageTag
		}
		if _, ok := fields[key]; !ok {
			fields[key] = canonicalUnicodeTypeAlias("t:"+key, strings.Join(parts[start:i], "-"))
		}
	}
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		out = append(out, key, fields[key])
	}
	if len(out) == 0 {
		return "", ErrInvalidLanguageTag
	}
	return strings.Join(out, "-"), nil
}

func Parts(tag Tag) (lang, script, region string) {
	lang, rest, _ := strings.Cut(tag.String(), "-")
	subtag, tail, _ := strings.Cut(rest, "-")
	if IsUnicodeScriptSubtag(subtag) {
		script = subtag
		subtag, _, _ = strings.Cut(tail, "-")
	}
	if IsUnicodeRegionSubtag(subtag) {
		region = subtag
	}
	return lang, script, region
}
func Join(lang, script, region string) string {
	return strings.Join(languageSubtags(lang, script, region), "-")
}
func languageSubtags(lang, script, region string) []string {
	parts := []string{lang}
	if script != "" {
		parts = append(parts, script)
	}
	if region != "" {
		parts = append(parts, region)
	}
	return parts
}
func BaseName(tag Tag) string {
	text := tag.String()
	offset := 0
	for subtag := range strings.SplitSeq(text, "-") {
		if len(subtag) == 1 {
			// A returned base name may outlive an arbitrarily long private-use suffix.
			return strings.Clone(text[:max(offset-1, 0)])
		}
		offset += len(subtag) + 1
	}
	return text
}
func VariantSubtags(tag Tag) []string {
	parts := strings.Split(BaseName(tag), "-")
	i := 1
	if i < len(parts) && IsUnicodeScriptSubtag(parts[i]) {
		i++
	}
	if i < len(parts) && IsUnicodeRegionSubtag(parts[i]) {
		i++
	}
	if i == len(parts) {
		return nil
	}
	return parts[i:]
}

// ReplaceLanguageSubtags projects already canonical LSR values, retaining the suffix.
func ReplaceLanguageSubtags(tag Tag, lang, script, region string) Tag {
	base := BaseName(tag)
	return Tag(strings.Join(append(languageSubtags(lang, script, region), VariantSubtags(tag)...), "-") + strings.TrimPrefix(tag.String(), base))
}
func ReplaceLanguageID(tag Tag, lang, script, region string, variants []string, maximize SubtagMaximizer) (Tag, error) {
	base := BaseName(tag)
	suffix := strings.TrimPrefix(tag.String(), base)
	return ParseTag(strings.Join(append(languageSubtags(lang, script, region), variants...), "-")+suffix, maximize)
}

func canonicalLanguageID(parts []string, maximize SubtagMaximizer) (string, error) {
	tag := Tag(strings.Join(parts, "-"))
	lang, script, region := Parts(tag)
	script = asciiTitle(script)
	region = asciiUpper(region)
	variants := VariantSubtags(tag)
	seen := map[string]bool{}
	for {
		before := strings.Join(append(languageSubtags(lang, script, region), variants...), "-")
		if seen[before] {
			return "", ErrInvalidLanguageTag
		}
		seen[before] = true
		if best := bestLanguageAlias(lang, script, region, variants); best != nil {
			if best.from.lang != "und" || lang == "und" {
				lang = best.to.lang
			}
			if best.from.script != "" || script == "" {
				script = best.to.script
			}
			if best.from.region != "" || region == "" {
				region = best.to.region
			}
			variants = slices.DeleteFunc(variants, func(v string) bool { return slices.Contains(best.from.variants, v) })
			for _, v := range best.to.variants {
				if !slices.Contains(variants, v) {
					variants = append(variants, v)
				}
			}
		} else {
			region = CanonicalRegion(lang, script, region, maximize)
			if alias, ok := scriptAlias[script]; ok {
				script = alias
			}
			for i, v := range variants {
				if alias, ok := variantAlias[v]; ok {
					variants[i] = alias
				}
			}
			slices.Sort(variants)
			variants = slices.Compact(variants)
		}
		after := strings.Join(append(languageSubtags(lang, script, region), variants...), "-")
		if before == after {
			return after, nil
		}
	}
}

// CanonicalRegion retains unregistered, grammatical regions and resolves CLDR aliases.
func CanonicalRegion(lang, script, region string, maximize SubtagMaximizer) string {
	aliases := strings.Fields(territoryAlias[region])
	if len(aliases) == 0 {
		return region
	}
	if len(aliases) > 1 && maximize != nil {
		_, _, likely, ok := maximize(lang, script, "")
		if ok && slices.Contains(aliases, likely) {
			return likely
		}
	}
	return aliases[0]
}
