package codegen

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
)

func RenderUnicodeTypeAliases(path string, aliases []cldr.UnicodeTypeAlias, identities cldr.IdentityAliases) error {
	src, err := renderUnicodeTypeAliases(aliases, identities)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("mkdir %s: %w", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, src, 0o600); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func renderUnicodeTypeAliases(aliases []cldr.UnicodeTypeAlias, identities cldr.IdentityAliases) ([]byte, error) {
	var body bytes.Buffer
	if _, err := body.WriteString("package localeid\n\nvar unicodeTypeAliases = [...]unicodeTypeAliasRecord{\n"); err != nil {
		return nil, err
	}
	for _, alias := range aliases {
		if _, err := fmt.Fprintf(&body, "\t{key: %q, alias: %q, canonical: %q},\n", alias.Key, alias.Alias, alias.Canonical); err != nil {
			return nil, err
		}
	}
	if _, err := body.WriteString("}\n"); err != nil {
		return nil, err
	}

	groups := map[string][]string{}
	for _, from := range slices.Sorted(maps.Keys(identities["languageAlias"])) {
		lang, _, _ := strings.Cut(from, "-")
		groups[lang] = append(groups[lang], from)
	}
	sortedLangs := slices.Sorted(maps.Keys(groups))
	wildcardNeedsVariant := true
	for _, from := range groups["und"] {
		if !hasVariantSubtag(from) {
			wildcardNeedsVariant = false
			break
		}
	}
	fmt.Fprintf(&body, "\nconst wildcardAliasesNeedVariant = %t\n", wildcardNeedsVariant)

	body.WriteString("\nvar languageAliasRecords = [...]languageAliasRecord{\n")
	type langSpan struct {
		lang       string
		start, end int
	}
	spans := make([]langSpan, 0, len(sortedLangs))
	offset := 0
	for _, lang := range sortedLangs {
		start := offset
		for _, from := range groups[lang] {
			fmt.Fprintf(&body, "\t{from: %q, to: %q},\n", from, identities["languageAlias"][from])
			offset++
		}
		spans = append(spans, langSpan{lang: lang, start: start, end: offset})
	}
	body.WriteString("}\n")

	body.WriteString("\nvar languageAliasIndex = [...]languageAliasRange{\n")
	for _, sp := range spans {
		fmt.Fprintf(&body, "\t{lang: %q, start: %d, end: %d},\n", sp.lang, sp.start, sp.end)
	}
	body.WriteString("}\n")

	for _, kind := range []string{"scriptAlias", "territoryAlias", "variantAlias", "subdivisionAlias"} {
		fmt.Fprintf(&body, "\nvar %s = [...]aliasPair{\n", kind)
		for _, from := range slices.Sorted(maps.Keys(identities[kind])) {
			fmt.Fprintf(&body, "\t{from: %q, to: %q},\n", from, identities[kind][from])
		}
		body.WriteString("}\n")
	}
	return FormatFile(body.Bytes())
}

func hasVariantSubtag(tag string) bool {
	parts := strings.Split(tag, "-")
	if len(parts) <= 1 {
		return false
	}
	i := 1
	if i < len(parts) && len(parts[i]) == 4 && isASCIIAlpha(parts[i]) {
		i++
	}
	if i < len(parts) && ((len(parts[i]) == 2 && isASCIIAlpha(parts[i])) || (len(parts[i]) == 3 && isASCIIDigits(parts[i]))) {
		i++
	}
	return i < len(parts)
}

func isASCIIAlpha(s string) bool {
	for i := range len(s) {
		c := s[i] | 0x20
		if c < 'a' || c > 'z' {
			return false
		}
	}
	return s != ""
}

func isASCIIDigits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return s != ""
}
