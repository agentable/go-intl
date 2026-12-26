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

type languageAliasRange struct {
	lang       string
	start, end uint16
}

type aliasPair struct {
	from, to string
}

func lookupAliasPair(table []aliasPair, key string) (string, bool) {
	i, ok := slices.BinarySearchFunc(table, key, func(a aliasPair, target string) int {
		return strings.Compare(a.from, target)
	})
	if !ok {
		return "", false
	}
	return table[i].to, true
}

func languageAliasSlice(lang string) []languageAliasRecord {
	i, ok := slices.BinarySearchFunc(languageAliasIndex[:], lang, func(r languageAliasRange, target string) int {
		return strings.Compare(r.lang, target)
	})
	if !ok {
		return nil
	}
	r := languageAliasIndex[i]
	return languageAliasRecords[r.start:r.end]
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

func bestLanguageAlias(lang, script, region string, variants []string) *languageAlias {
	var best *languageAliasRecord
	for _, group := range [...]string{lang, "und"} {
		if group == "und" && len(variants) == 0 && wildcardAliasesNeedVariant {
			break
		}
		records := languageAliasSlice(group)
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
	var partsBuf [16]string
	parts := splitDash(partsBuf[:0], s)
	if unicodeLanguageIDLength(parts) != len(parts) {
		return "", ErrInvalidLanguageTag
	}
	base, err := canonicalLanguageID(parts, s, maximize)
	return Tag(base), err
}

// ParseTag validates syntax before canonicalization can erase duplicate subtags.
func ParseTag(s string, maximize SubtagMaximizer) (Tag, error) {
	canonical, _, _, _, err := ParseTagWithUnicode(s, maximize)
	return canonical, err
}

// ParseTagWithUnicode parses and canonicalizes a Unicode locale tag in a single
// pass, returning the full canonical tag, the tag with any -u- extension
// stripped, and the parsed Unicode extension attributes and keywords (already
// owned by the caller).
func ParseTagWithUnicode(s string, maximize SubtagMaximizer) (canonical, withoutUnicode Tag, attrs []string, keywords []UnicodeKeyword, err error) {
	var partsBuf [16]string
	parts := splitDash(partsBuf[:0], s)
	n := unicodeLanguageIDLength(parts)
	if n == 0 {
		return "", "", nil, nil, ErrInvalidLanguageTag
	}
	origBase := s
	if n < len(parts) {
		baseEnd := 0
		for i := range n {
			if i > 0 {
				baseEnd++
			}
			baseEnd += len(parts[i])
		}
		origBase = s[:baseEnd]
	}
	base, err := canonicalLanguageID(parts[:n], origBase, maximize)
	if err != nil {
		return "", "", nil, nil, err
	}
	if n == len(parts) {
		return Tag(base), Tag(base), nil, nil, nil
	}
	type extEntry struct {
		key   byte
		value string
	}
	var extBuf [4]extEntry
	exts := extBuf[:0]
	var seenMask uint64
	var privateUse string
	var uExt UnicodeExtension
	hasUnicode := false
	hasPrivate := false
	for i := n; i < len(parts); {
		rawKey := parts[i]
		i++
		if len(rawKey) != 1 || !asciiAlnum(rawKey) {
			return "", "", nil, nil, ErrInvalidLanguageTag
		}
		keyByte := asciiLowerByte(rawKey[0])
		bit := singletonBit(keyByte)
		if seenMask&bit != 0 {
			return "", "", nil, nil, ErrInvalidLanguageTag
		}
		seenMask |= bit
		start := i
		if keyByte == 'x' {
			for ; i < len(parts); i++ {
				if len(parts[i]) < 1 || len(parts[i]) > 8 || !asciiAlnum(parts[i]) {
					return "", "", nil, nil, ErrInvalidLanguageTag
				}
			}
		} else {
			for i < len(parts) && len(parts[i]) != 1 {
				if len(parts[i]) < 2 || len(parts[i]) > 8 || !asciiAlnum(parts[i]) {
					return "", "", nil, nil, ErrInvalidLanguageTag
				}
				i++
			}
		}
		if start == i {
			return "", "", nil, nil, ErrInvalidLanguageTag
		}
		var value string
		switch keyByte {
		case 'u':
			uExt, err = parseUnicodeExtensionParts(parts[start:i])
			if err != nil {
				return "", "", nil, nil, err
			}
			hasUnicode = true
			if len(exts) == 0 && i == len(parts) {
				// Fast path: -u- is the sole extension.
				var outBuf [128]byte
				out := append(outBuf[:0], base...)
				out = append(out, '-', 'u', '-')
				out = uExt.appendJoined(out)
				if string(out) == s {
					return Tag(s), Tag(base), uExt.attributes, uExt.keywords, nil
				}
				return Tag(out), Tag(base), uExt.attributes, uExt.keywords, nil
			}
			var uBuf [64]byte
			value = string(uExt.appendJoined(uBuf[:0]))
		case 't':
			value, err = canonicalTransformed(parts[start:i], maximize)
			if err != nil {
				return "", "", nil, nil, err
			}
		default:
			var jBuf [64]byte
			value = joinLowerSubtags(jBuf[:0], parts[start:i])
		}
		if keyByte == 'x' {
			privateUse = value
			hasPrivate = true
		} else {
			exts = append(exts, extEntry{key: keyByte, value: value})
		}
	}
	if len(exts) > 1 {
		slices.SortFunc(exts, func(a, b extEntry) int {
			return int(a.key) - int(b.key)
		})
	}
	var outBuf [128]byte
	out := append(outBuf[:0], base...)
	for _, e := range exts {
		out = append(out, '-', e.key, '-')
		out = append(out, e.value...)
	}
	if hasPrivate {
		out = append(out, '-', 'x', '-')
		out = append(out, privateUse...)
	}
	canonicalTag := Tag(out)
	if string(out) == s {
		canonicalTag = Tag(s)
	}
	if !hasUnicode {
		return canonicalTag, canonicalTag, nil, nil, nil
	}
	var baseBuf [128]byte
	without := append(baseBuf[:0], base...)
	for _, e := range exts {
		if e.key == 'u' {
			continue
		}
		without = append(without, '-', e.key, '-')
		without = append(without, e.value...)
	}
	if hasPrivate {
		without = append(without, '-', 'x', '-')
		without = append(without, privateUse...)
	}
	return canonicalTag, Tag(without), uExt.attributes, uExt.keywords, nil
}

func splitDash(dst []string, s string) []string {
	for {
		part, rest, ok := strings.Cut(s, "-")
		dst = append(dst, part)
		if !ok {
			return dst
		}
		s = rest
	}
}

func singletonBit(b byte) uint64 {
	if b >= 'a' && b <= 'z' {
		return uint64(1) << (b - 'a')
	}
	return uint64(1) << (26 + (b - '0'))
}

func canonicalTransformed(parts []string, maximize SubtagMaximizer) (string, error) {
	i := 0
	var out []string
	if IsUnicodeLanguageSubtag(parts[0]) {
		i = unicodeLanguageIDLength(parts)
		if i == 0 {
			return "", ErrInvalidLanguageTag
		}
		base, err := canonicalLanguageID(parts[:i], "", maximize)
		if err != nil {
			return "", err
		}
		out = append(out, asciiLower(base))
	}
	fields := map[string]string{}
	for i < len(parts) {
		key := asciiLower(parts[i])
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
			var jBuf [64]byte
			fields[key] = canonicalUnicodeTypeAlias("t:"+key, joinLowerSubtags(jBuf[:0], parts[start:i]))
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

func joinLowerSubtags(dst []byte, parts []string) string {
	for i, part := range parts {
		if i > 0 {
			dst = append(dst, '-')
		}
		for j := range len(part) {
			dst = append(dst, asciiLowerByte(part[j]))
		}
	}
	return string(dst)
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
	switch {
	case script == "" && region == "":
		return lang
	case script != "" && region != "":
		return lang + "-" + script + "-" + region
	case script != "":
		return lang + "-" + script
	default:
		return lang + "-" + region
	}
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
	base := BaseName(tag)
	_, rest, ok := strings.Cut(base, "-")
	if !ok {
		return nil
	}
	subtag, tail, hasTail := strings.Cut(rest, "-")
	if IsUnicodeScriptSubtag(subtag) {
		if !hasTail {
			return nil
		}
		subtag, tail, hasTail = strings.Cut(tail, "-")
	}
	if IsUnicodeRegionSubtag(subtag) {
		if !hasTail {
			return nil
		}
		rest = tail
	} else {
		if hasTail {
			rest = subtag + "-" + tail
		} else {
			rest = subtag
		}
	}
	return strings.Split(rest, "-")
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

func canonicalLanguageID(parts []string, rawOriginal string, maximize SubtagMaximizer) (string, error) {
	lang := asciiLower(parts[0])
	var script, region string
	idx := 1
	if idx < len(parts) && IsUnicodeScriptSubtag(parts[idx]) {
		script = asciiTitle(parts[idx])
		idx++
	}
	if idx < len(parts) && IsUnicodeRegionSubtag(parts[idx]) {
		region = asciiUpper(parts[idx])
		idx++
	}
	var varBuf [4]string
	var prevVarBuf [4]string
	var variants []string
	if idx < len(parts) {
		if len(parts)-idx <= len(varBuf) {
			variants = varBuf[:len(parts)-idx]
		} else {
			variants = make([]string, len(parts)-idx)
		}
		for i := range variants {
			variants[i] = asciiLower(parts[idx+i])
		}
	}
	var seen map[string]bool
	for iter := 0; ; iter++ {
		prevLang, prevScript, prevRegion := lang, script, region
		var prevVariants []string
		if len(variants) > 0 {
			if len(variants) <= len(prevVarBuf) {
				prevVariants = prevVarBuf[:len(variants)]
				copy(prevVariants, variants)
			} else {
				prevVariants = slices.Clone(variants)
			}
		}
		if iter > 0 {
			if seen == nil {
				seen = make(map[string]bool, 4)
			}
			key := joinLanguageID(lang, script, region, variants)
			if seen[key] {
				return "", ErrInvalidLanguageTag
			}
			seen[key] = true
		}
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
			if region != "" {
				region = CanonicalRegion(lang, script, region, maximize)
			}
			if script != "" {
				if alias, ok := lookupAliasPair(scriptAlias[:], script); ok {
					script = alias
				}
			}
			if len(variants) > 0 {
				for i, v := range variants {
					if alias, ok := lookupAliasPair(variantAlias[:], v); ok {
						variants[i] = alias
					}
				}
				slices.Sort(variants)
				variants = slices.Compact(variants)
			}
		}
		if lang == prevLang && script == prevScript && region == prevRegion && slices.Equal(variants, prevVariants) {
			if rawOriginal != "" && len(variants) == 0 && matchesRawLanguageID(rawOriginal, lang, script, region) {
				return rawOriginal, nil
			}
			return joinLanguageID(lang, script, region, variants), nil
		}
		if iter == 0 {
			seen = map[string]bool{joinLanguageID(prevLang, prevScript, prevRegion, prevVariants): true}
		}
	}
}

func matchesRawLanguageID(raw, lang, script, region string) bool {
	n := len(lang)
	if script != "" {
		n += 1 + len(script)
	}
	if region != "" {
		n += 1 + len(region)
	}
	if len(raw) != n || !strings.HasPrefix(raw, lang) {
		return false
	}
	pos := len(lang)
	if script != "" {
		if raw[pos] != '-' || raw[pos+1:pos+1+len(script)] != script {
			return false
		}
		pos += 1 + len(script)
	}
	if region != "" {
		if raw[pos] != '-' || raw[pos+1:pos+1+len(region)] != region {
			return false
		}
	}
	return true
}

func joinLanguageID(lang, script, region string, variants []string) string {
	if len(variants) == 0 {
		return Join(lang, script, region)
	}
	var buf [64]byte
	out := append(buf[:0], lang...)
	if script != "" {
		out = append(out, '-')
		out = append(out, script...)
	}
	if region != "" {
		out = append(out, '-')
		out = append(out, region...)
	}
	for _, v := range variants {
		out = append(out, '-')
		out = append(out, v...)
	}
	return string(out)
}

// CanonicalRegion retains unregistered, grammatical regions and resolves CLDR aliases.
func CanonicalRegion(lang, script, region string, maximize SubtagMaximizer) string {
	raw, ok := lookupAliasPair(territoryAlias[:], region)
	if !ok {
		return region
	}
	first, rest, hasSpace := strings.Cut(raw, " ")
	if !hasSpace {
		return first
	}
	aliases := strings.Fields(raw)
	if len(aliases) > 1 && maximize != nil {
		_, _, likely, ok := maximize(lang, script, "")
		if ok && slices.Contains(aliases, likely) {
			return likely
		}
	}
	_ = rest
	return aliases[0]
}
