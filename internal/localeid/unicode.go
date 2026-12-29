package localeid

import (
	"errors"
	"maps"
	"slices"
	"sort"
	"strings"
)

var ErrInvalidUnicodeExtension = errors.New("invalid Unicode locale extension")

type UnicodeKeyword struct {
	Key   string
	Value string
}

type UnicodeExtension struct {
	attributes []string
	keywords   []UnicodeKeyword
}

// A Unicode key is an ASCII alphanumeric followed by a letter. Each
// second letter has one bit for every possible first character.
const maxUnicodeKeywords = 36 * 26

type unicodeKeySet [26]uint64

// add reports whether a valid lowercase key occurs for the first time.
func (s *unicodeKeySet) add(key string) bool {
	bit := singletonBit(key[0])
	i := key[1] - 'a'
	fresh := s[i]&bit == 0
	s[i] |= bit
	return fresh
}

func SplitUnicodeExtension(tag string) (string, UnicodeExtension, error) {
	base, extension, err := RemoveUnicodeExtension(tag)
	if err != nil || extension == "" {
		return base, UnicodeExtension{}, err
	}
	ext, err := ParseUnicodeExtension(extension)
	if err != nil {
		return "", UnicodeExtension{}, err
	}
	return base, ext, nil
}

func RemoveUnicodeExtension(tag string) (base, extension string, err error) {
	start, end := -1, len(tag)
	offset := 0
	for subtag := range strings.SplitSeq(tag, "-") {
		if start >= 0 && len(subtag) == 1 {
			end = offset - 1
			break
		}
		switch subtag {
		case "x":
			return tag, "", nil
		case "u":
			start = offset
		}
		offset += len(subtag) + 1
	}
	if start < 0 {
		return tag, "", nil
	}
	if start == 0 {
		if end == len(tag) {
			return "", "", ErrInvalidUnicodeExtension
		}
		return tag[end+1:], "-" + tag[:end], nil
	}
	return tag[:start-1] + tag[end:], tag[start-1 : end], nil
}

func ParseUnicodeExtension(extension string) (UnicodeExtension, error) {
	body, ok := strings.CutPrefix(extension, "-u-")
	if !ok {
		return UnicodeExtension{}, ErrInvalidUnicodeExtension
	}
	var partsBuf [16]string
	return parseUnicodeExtensionParts(splitDash(partsBuf[:0], body))
}

func NewUnicodeExtension(attributes []string, keywords []UnicodeKeyword) UnicodeExtension {
	ext := UnicodeExtension{
		attributes: uniqueSorted(attributes),
	}
	if len(keywords) == 0 {
		return ext
	}
	ext.keywords = make([]UnicodeKeyword, 0, min(len(keywords), maxUnicodeKeywords))
	var seen unicodeKeySet
	for _, keyword := range keywords {
		key := asciiLower(keyword.Key)
		if !IsUnicodeKey(key) || !seen.add(key) {
			continue
		}
		value := asciiLower(keyword.Value)
		if value != "" {
			if canonical, ok := CanonicalUnicodeType(key, value); ok {
				value = canonical
			}
		}
		ext.keywords = append(ext.keywords, UnicodeKeyword{Key: key, Value: value})
	}
	if len(ext.keywords) > 1 {
		slices.SortFunc(ext.keywords, func(a, b UnicodeKeyword) int {
			return strings.Compare(a.Key, b.Key)
		})
	}
	return ext
}

func (e UnicodeExtension) Attributes() []string {
	return slices.Clone(e.attributes)
}

func (e UnicodeExtension) Keywords() []UnicodeKeyword {
	return slices.Clone(e.keywords)
}

func (e UnicodeExtension) TypeForKey(key string) (string, bool) {
	for i := range e.keywords {
		if e.keywords[i].Key == key {
			return e.keywords[i].Value, true
		}
	}
	return "", false
}

func (e UnicodeExtension) ValueForKey(key string) string {
	value, ok := e.TypeForKey(key)
	if !ok {
		return ""
	}
	if value == "" {
		return "true"
	}
	return value
}

func (e UnicodeExtension) Parts() []string {
	parts := slices.Clone(e.attributes)
	for _, keyword := range e.keywords {
		parts = append(parts, keyword.Key)
		if keyword.Value != "" && keyword.Value != "true" {
			parts = append(parts, strings.Split(keyword.Value, "-")...)
		}
	}
	return parts
}

func (e UnicodeExtension) appendJoined(dst []byte) []byte {
	baseLen := len(dst)
	for _, attr := range e.attributes {
		if len(dst) > baseLen {
			dst = append(dst, '-')
		}
		dst = append(dst, attr...)
	}
	for _, keyword := range e.keywords {
		if len(dst) > baseLen {
			dst = append(dst, '-')
		}
		dst = append(dst, keyword.Key...)
		if keyword.Value != "" && keyword.Value != "true" {
			dst = append(dst, '-')
			dst = append(dst, keyword.Value...)
		}
	}
	return dst
}

func InsertUnicodeExtension(locale string, attributes []string, keywords []UnicodeKeyword) string {
	ext := NewUnicodeExtension(attributes, keywords)
	if len(ext.attributes) == 0 && len(ext.keywords) == 0 {
		return locale
	}
	var buf [64]byte
	out := append(buf[:0], "-u-"...)
	out = ext.appendJoined(out)
	extension := string(out)
	// Insert u in singleton order, before private use regardless of its content.
	for i := 0; i+2 < len(locale); i++ {
		if locale[i] == '-' && locale[i+2] == '-' && (locale[i+1] > 'u' || locale[i+1] == 'x') {
			return locale[:i] + extension + locale[i:]
		}
	}
	return locale + extension
}

// LowercaseUnicodeLocaleID lowercases ASCII letters in a Unicode locale
// identifier without applying Unicode case folding.
func LowercaseUnicodeLocaleID(tag string) string {
	return asciiLower(tag)
}

// HasUnicodeLocaleStructure checks language identifiers and duplicate subtags
// before canonicalization can erase them. Extension contents are validated by
// their parsers; private-use contents are not interpreted here.
func HasUnicodeLocaleStructure(tag string) bool {
	if strings.Contains(tag, "_") {
		return false
	}
	var partsBuf [16]string
	parts := splitDash(partsBuf[:0], asciiLower(tag))
	i := unicodeLanguageIDLength(parts)
	if i == 0 {
		return false
	}
	var seenMask uint64
	for i < len(parts) {
		key := parts[i]
		if len(key) != 1 || !asciiAlnum(key) {
			return false
		}
		bit := singletonBit(key[0])
		if seenMask&bit != 0 {
			return false
		}
		if key == "x" {
			return true
		}
		seenMask |= bit
		start := i + 1
		i = start
		for i < len(parts) && len(parts[i]) != 1 {
			i++
		}
		if key == "t" && start < i && IsUnicodeLanguageSubtag(parts[start]) && unicodeLanguageIDLength(parts[start:i]) == 0 {
			return false
		}
	}
	return true
}

func unicodeLanguageIDLength(parts []string) int {
	if len(parts) == 0 || !IsUnicodeLanguageSubtag(parts[0]) {
		return 0
	}
	i := 1
	if i < len(parts) && IsUnicodeScriptSubtag(parts[i]) {
		i++
	}
	if i < len(parts) && IsUnicodeRegionSubtag(parts[i]) {
		i++
	}
	seen := make(map[string]bool)
	for ; i < len(parts) && IsUnicodeVariantSubtag(parts[i]); i++ {
		variant := asciiLower(parts[i])
		if seen[variant] {
			return 0
		}
		seen[variant] = true
	}
	return i
}

// IsUnicodeKey reports whether value is an ASCII alphanumeric followed by a
// letter, as required by Unicode locale extension key syntax.
func IsUnicodeKey(value string) bool {
	return len(value) == 2 && asciiAlnum(value[:1]) && asciiAlpha(value[1:])
}

// IsTransformedKey reports the letter-digit key grammar of transformed extensions.
func IsTransformedKey(value string) bool {
	return len(value) == 2 && asciiAlpha(value[:1]) && asciiDigits(value[1:])
}

// IsUnicodeType reports whether value has BCP 47 Unicode locale extension type
// syntax: one or more 3-8 byte ASCII alphanumeric subtags.
func IsUnicodeType(value string) bool {
	if value == "" {
		return false
	}
	value = asciiLower(value)
	for {
		subtag, rest, ok := strings.Cut(value, "-")
		if !isUnicodeExtensionSubtag(subtag) {
			return false
		}
		if !ok {
			return true
		}
		value = rest
	}
}

// CanonicalUnicodeType validates and lowercases a Unicode locale extension
// type, then applies the CLDR alias for its key when one exists.
func CanonicalUnicodeType(key, value string) (string, bool) {
	key = asciiLower(key)
	value = asciiLower(value)
	if !IsUnicodeType(value) {
		return "", false
	}
	value = canonicalUnicodeTypeAlias(key, value)
	if key == "rg" || key == "sd" {
		if replacement, ok := lookupAliasPair(subdivisionAlias[:], value); ok {
			value, _, _ = strings.Cut(strings.ToLower(replacement), " ")
			if len(value) == 2 {
				value += "zzzz"
			}
		}
	}
	return value, true
}

// CalendarDisplayNameKey maps ECMA-402 calendar identifiers (Unicode BCP 47 `u-ca`
// keys) to CLDR's localeDisplayNames.types.calendar keys.
func CalendarDisplayNameKey(code string) string {
	switch code {
	case "gregory":
		return "gregorian"
	case "ethioaa":
		return "ethiopic-amete-alem"
	default:
		return code
	}
}

// IsUnicodeLanguageSubtag reports whether subtag has Unicode language subtag
// syntax: 2-3 or 5-8 ASCII letters.
func IsUnicodeLanguageSubtag(subtag string) bool {
	length := len(subtag)
	return (length >= 2 && length <= 3 || length >= 5 && length <= 8) && asciiAlpha(subtag)
}

// CanonicalUnicodeLanguageSubtag validates and lowercases a Unicode language
// subtag.
func CanonicalUnicodeLanguageSubtag(subtag string) (string, bool) {
	if !IsUnicodeLanguageSubtag(subtag) {
		return "", false
	}
	return asciiLower(subtag), true
}

// IsUnicodeScriptSubtag reports whether subtag has Unicode script subtag
// syntax: exactly four ASCII letters.
func IsUnicodeScriptSubtag(subtag string) bool {
	return len(subtag) == 4 && asciiAlpha(subtag)
}

// CanonicalUnicodeScriptSubtag validates and title-cases a Unicode script
// subtag.
func CanonicalUnicodeScriptSubtag(subtag string) (string, bool) {
	if !IsUnicodeScriptSubtag(subtag) {
		return "", false
	}
	return asciiTitle(subtag), true
}

// IsUnicodeRegionSubtag reports whether subtag has Unicode region subtag
// syntax: two ASCII letters or three ASCII digits.
func IsUnicodeRegionSubtag(subtag string) bool {
	switch len(subtag) {
	case 2:
		return asciiAlpha(subtag)
	case 3:
		return asciiDigits(subtag)
	default:
		return false
	}
}

// CanonicalUnicodeRegionSubtag validates and uppercases a Unicode region
// subtag.
func CanonicalUnicodeRegionSubtag(subtag string) (string, bool) {
	if !IsUnicodeRegionSubtag(subtag) {
		return "", false
	}
	return asciiUpper(subtag), true
}

// UnicodeSubdivisionRegion extracts the uppercased region from a Unicode
// subdivision identifier. Region aliases are resolved by the caller.
func UnicodeSubdivisionRegion(value string) (string, bool) {
	regionLength := 2
	if len(value) >= 3 && asciiDigits(value[:3]) {
		regionLength = 3
	}
	if len(value) <= regionLength || len(value) > regionLength+4 || !asciiAlnum(value[regionLength:]) {
		return "", false
	}
	return CanonicalUnicodeRegionSubtag(value[:regionLength])
}

// IsUnicodeVariantSubtag reports whether subtag has Unicode variant subtag
// syntax: 5-8 ASCII alphanumerics, or digit plus three ASCII alphanumerics.
func IsUnicodeVariantSubtag(subtag string) bool {
	length := len(subtag)
	if length >= 5 && length <= 8 {
		return asciiAlnum(subtag)
	}
	return length == 4 && subtag[0] >= '0' && subtag[0] <= '9' && asciiAlnum(subtag)
}

// CanonicalUnicodeVariantSubtag validates and lowercases a Unicode variant
// subtag.
func CanonicalUnicodeVariantSubtag(subtag string) (string, bool) {
	if !IsUnicodeVariantSubtag(subtag) {
		return "", false
	}
	return asciiLower(subtag), true
}

// RelevantExtensionValues builds the ordered candidate values for one Unicode
// extension key: default first, then non-empty supported values without
// duplicates.
func RelevantExtensionValues(defaultValue string, values ...string) []string {
	out := make([]string, 0, len(values)+1)
	if defaultValue != "" {
		out = append(out, defaultValue)
	}
	for _, value := range values {
		if value != "" && !slices.Contains(out, value) {
			out = append(out, value)
		}
	}
	return out
}

func parseUnicodeExtensionParts(parts []string) (UnicodeExtension, error) {
	if len(parts) == 0 {
		return UnicodeExtension{}, ErrInvalidUnicodeExtension
	}
	var attributes []string
	i := 0
	for i < len(parts) && len(parts[i]) >= 3 {
		if !isUnicodeExtensionSubtag(parts[i]) {
			return UnicodeExtension{}, ErrInvalidUnicodeExtension
		}
		attributes = append(attributes, parts[i])
		i++
	}
	if len(attributes) > 0 {
		attributes = uniqueSorted(attributes)
	}

	if i == len(parts) {
		return UnicodeExtension{attributes: attributes}, nil
	}

	// Cap the allocation even if a key is repeated many times.
	keyCount := 0
	for j := i; j < len(parts) && keyCount < maxUnicodeKeywords; j++ {
		if len(parts[j]) == 2 {
			keyCount++
		}
	}
	keywords := make([]UnicodeKeyword, 0, keyCount)
	var seen unicodeKeySet
	sorted := true
	for i < len(parts) {
		key := asciiLower(parts[i])
		if !IsUnicodeKey(key) {
			return UnicodeExtension{}, ErrInvalidUnicodeExtension
		}
		i++
		start := i
		for i < len(parts) && len(parts[i]) >= 3 {
			if !isUnicodeExtensionSubtag(parts[i]) {
				return UnicodeExtension{}, ErrInvalidUnicodeExtension
			}
			i++
		}
		if !seen.add(key) {
			continue
		}
		var value string
		switch i - start {
		case 0:
		case 1:
			value = asciiLower(parts[start])
		default:
			var jBuf [64]byte
			value = joinLowerSubtags(jBuf[:0], parts[start:i])
		}
		if value != "" {
			value = canonicalUnicodeTypeValue(key, value)
		}
		if len(keywords) > 0 && keywords[len(keywords)-1].Key > key {
			sorted = false
		}
		keywords = append(keywords, UnicodeKeyword{Key: key, Value: value})
	}
	if !sorted {
		slices.SortFunc(keywords, func(a, b UnicodeKeyword) int {
			return strings.Compare(a.Key, b.Key)
		})
	}
	return UnicodeExtension{attributes: attributes, keywords: keywords}, nil
}

// canonicalUnicodeTypeValue applies CLDR type and subdivision aliases to an
// already-validated, lowercased (key, value) pair.
func canonicalUnicodeTypeValue(key, value string) string {
	value = canonicalUnicodeTypeAlias(key, value)
	if key == "rg" || key == "sd" {
		if replacement, ok := lookupAliasPair(subdivisionAlias[:], value); ok {
			value, _, _ = strings.Cut(strings.ToLower(replacement), " ")
			if len(value) == 2 {
				value += "zzzz"
			}
		}
	}
	return value
}

func uniqueSorted(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	if len(values) == 1 {
		v := asciiLower(values[0])
		if v == "" {
			return nil
		}
		return []string{v}
	}
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		value = asciiLower(value)
		if value != "" {
			seen[value] = true
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

type unicodeTypeAliasRecord struct {
	key       string
	alias     string
	canonical string
}

func canonicalUnicodeTypeAlias(key, value string) string {
	index, found := sort.Find(len(unicodeTypeAliases), func(index int) int {
		record := unicodeTypeAliases[index]
		if order := strings.Compare(key, record.key); order != 0 {
			return order
		}
		return strings.Compare(value, record.alias)
	})
	if found {
		return unicodeTypeAliases[index].canonical
	}
	return value
}

func isUnicodeExtensionSubtag(s string) bool {
	return len(s) >= 3 && len(s) <= 8 && asciiAlnum(s)
}

func asciiLowerByte(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

func asciiLower(s string) string {
	for i := range len(s) {
		if s[i] >= 'A' && s[i] <= 'Z' {
			return asciiLowerFrom(s, i)
		}
	}
	return s
}

func asciiLowerFrom(s string, start int) string {
	out := []byte(s)
	for i := start; i < len(out); i++ {
		if out[i] >= 'A' && out[i] <= 'Z' {
			out[i] += 'a' - 'A'
		}
	}
	return string(out)
}

func asciiUpper(s string) string {
	for i := range len(s) {
		if s[i] >= 'a' && s[i] <= 'z' {
			return asciiUpperFrom(s, i)
		}
	}
	return s
}

func asciiUpperFrom(s string, start int) string {
	out := []byte(s)
	for i := start; i < len(out); i++ {
		if out[i] >= 'a' && out[i] <= 'z' {
			out[i] -= 'a' - 'A'
		}
	}
	return string(out)
}

func asciiTitle(s string) string {
	for i := range len(s) {
		canonical := s[i]
		if i == 0 && s[i] >= 'a' && s[i] <= 'z' {
			canonical -= 'a' - 'A'
		}
		if i > 0 && s[i] >= 'A' && s[i] <= 'Z' {
			canonical += 'a' - 'A'
		}
		if canonical != s[i] {
			return asciiTitleFrom(s, i)
		}
	}
	return s
}

func asciiTitleFrom(s string, start int) string {
	out := []byte(s)
	for i := start; i < len(out); i++ {
		if i == 0 && out[i] >= 'a' && out[i] <= 'z' {
			out[i] -= 'a' - 'A'
		}
		if i > 0 && out[i] >= 'A' && out[i] <= 'Z' {
			out[i] += 'a' - 'A'
		}
	}
	return string(out)
}

func asciiAlnum(s string) bool {
	for i := range len(s) {
		c := s[i] | 0x20
		if c >= 'a' && c <= 'z' || s[i] >= '0' && s[i] <= '9' {
			continue
		}
		return false
	}
	return s != ""
}

func asciiAlpha(s string) bool {
	for i := range len(s) {
		c := s[i] | 0x20
		if c < 'a' || c > 'z' {
			return false
		}
	}
	return s != ""
}

func asciiDigits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return s != ""
}
