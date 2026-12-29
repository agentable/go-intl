package cldr

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json/v2"
	"encoding/xml"
	"fmt"

	"github.com/agentable/go-intl/internal/numbering"
)

// These generator-only inputs fill the symbols and patterns omitted from npm
// JSON. The original XML bytes retain upstream provenance and licensing.
//
//go:embed number-root/root.xml
var numberRootXML []byte

//go:embed number-root/source.json
var numberRootPin []byte

type numberRootData struct {
	symbols           map[string]NumberSymbols
	percent, currency map[string]string
	hashes            map[string]string
}

func loadNumberRoot(version string) (numberRootData, error) {
	return parseNumberRoot(version, numberRootPin, numberRootXML)
}

func parseNumberRoot(version string, pinBytes, xmlBytes []byte) (numberRootData, error) {
	const pinName = "tools/gen-cldr/cldr/number-root/source.json"
	const xmlName = "tools/gen-cldr/cldr/number-root/root.xml"
	var pin struct {
		CLDR   string `json:"cldr"`
		SHA256 string `json:"sha256"`
	}
	if err := json.Unmarshal(pinBytes, &pin); err != nil {
		return numberRootData{}, fmt.Errorf("parse %s: %w", pinName, err)
	}
	if pin.CLDR != version {
		return numberRootData{}, fmt.Errorf("%s: cldr %q, want VERSION cldr %q", pinName, pin.CLDR, version)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(xmlBytes))
	if digest != pin.SHA256 {
		return numberRootData{}, fmt.Errorf("%s: SHA-256 %s, want %s from %s", xmlName, digest, pin.SHA256, pinName)
	}
	root, err := parseRootNumbers(xmlBytes)
	if err != nil {
		return numberRootData{}, fmt.Errorf("parse %s: %w", xmlName, err)
	}
	root.hashes = map[string]string{
		pinName: fmt.Sprintf("%x", sha256.Sum256(pinBytes)),
		xmlName: digest,
	}
	return root, nil
}

type rootAlias struct {
	Source string `xml:"source,attr"`
	Path   string `xml:"path,attr"`
}

type rootNumberRow struct {
	System string     `xml:"numberSystem,attr"`
	Alias  *rootAlias `xml:"alias"`
	Fields []struct {
		XMLName  xml.Name
		Value    string    `xml:",chardata"`
		Alt      string    `xml:"alt,attr"`
		Type     string    `xml:"type,attr"`
		Alias    rootAlias `xml:"alias"`
		Percent  string    `xml:"percentFormat>pattern"`
		Currency []struct {
			Type     string    `xml:"type,attr"`
			Alias    rootAlias `xml:"alias"`
			Patterns []struct {
				Alt   string `xml:"alt,attr"`
				Value string `xml:",chardata"`
			} `xml:"pattern"`
		} `xml:"currencyFormat"`
	} `xml:",any"`
}

// The runtime follows a missing row to the locale's latn data. Validate this
// assumption for each family independently and store only concrete rows.
func concreteRootRows(family string, rows []rootNumberRow) ([]rootNumberRow, error) {
	seen := make(map[string]bool)
	concrete := make([]rootNumberRow, 0, len(rows))
	want := rootAlias{"locale", "../" + family + "[@numberSystem='latn']"}
	for _, row := range rows {
		if row.System == "" || seen[row.System] {
			return nil, fmt.Errorf("numbers/%s: missing or duplicate numberSystem %q", family, row.System)
		}
		seen[row.System] = true
		if row.Alias == nil {
			concrete = append(concrete, row)
		} else if *row.Alias != want || len(row.Fields) != 0 || row.System == "latn" {
			return nil, fmt.Errorf("numbers/%s[%s]: unsupported alias source=%q path=%q", family, row.System, row.Alias.Source, row.Alias.Path)
		}
	}
	for _, system := range numbering.SimpleNumberingSystems() {
		if !seen[system] {
			return nil, fmt.Errorf("numbers/%s[%s]: no concrete row or locale-latn alias", family, system)
		}
	}
	return concrete, nil
}

func parseRootNumbers(data []byte) (numberRootData, error) {
	var doc struct {
		XMLName  xml.Name        `xml:"ldml"`
		Symbols  []rootNumberRow `xml:"numbers>symbols"`
		Percent  []rootNumberRow `xml:"numbers>percentFormats"`
		Currency []rootNumberRow `xml:"numbers>currencyFormats"`
	}
	if err := xml.Unmarshal(data, &doc); err != nil {
		return numberRootData{}, err
	}
	rows, err := concreteRootRows("symbols", doc.Symbols)
	if err != nil {
		return numberRootData{}, err
	}
	root := numberRootData{symbols: make(map[string]NumberSymbols)}
	for _, row := range rows {
		fields := make(map[string]string)
		for _, field := range row.Fields {
			if field.Alt == "" {
				fields[field.XMLName.Local] = field.Value
			}
		}
		for _, field := range []string{"decimal", "group", "percentSign", "plusSign", "minusSign", "nan", "infinity", "approximatelySign", "perMille", "exponential", "superscriptingExponent", "timeSeparator"} {
			if fields[field] == "" {
				return numberRootData{}, fmt.Errorf("numbers/symbols[%s]: missing %s", row.System, field)
			}
		}
		// Reuse the JSON symbol projection.
		raw, err := json.Marshal(fields)
		if err != nil {
			return numberRootData{}, err
		}
		symbols, err := parseNumberSymbols(raw)
		if err != nil {
			return numberRootData{}, fmt.Errorf("numbers/symbols[%s]: %w", row.System, err)
		}
		root.symbols[row.System] = symbols
	}
	root.percent, err = rootPatterns("percentFormats", doc.Percent, '%')
	if err != nil {
		return numberRootData{}, err
	}
	root.currency, err = rootPatterns("currencyFormats", doc.Currency, '¤')
	if err != nil {
		return numberRootData{}, err
	}
	return root, nil
}

func rootPatterns(family string, rows []rootNumberRow, marker rune) (map[string]string, error) {
	concrete, err := concreteRootRows(family, rows)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string)
	for _, row := range concrete {
		pattern, err := row.standardPattern(marker)
		if err != nil {
			return nil, fmt.Errorf("numbers/%s[%s]: %w", family, row.System, err)
		}
		out[row.System] = pattern
	}
	return out, nil
}

func (row rootNumberRow) standardPattern(marker rune) (string, error) {
	var pattern string
	var spacing, accounting rootAlias
	for _, field := range row.Fields {
		if field.Type != "" {
			continue // Compact lengths are supplied by locale data.
		}
		switch field.XMLName.Local {
		case "percentFormatLength":
			pattern = field.Percent
		case "currencySpacing":
			spacing = field.Alias
		case "currencyFormatLength":
			for _, format := range field.Currency {
				switch format.Type {
				case "accounting":
					accounting = format.Alias
				case "standard":
					for _, p := range format.Patterns {
						if p.Alt == "" {
							pattern = p.Value
						}
					}
				}
			}
		}
	}
	if marker == '¤' {
		if accounting != (rootAlias{"locale", "../currencyFormat[@type='standard']"}) {
			return "", fmt.Errorf("expected accounting alias to standard")
		}
		if row.System != "latn" && spacing != (rootAlias{"locale", "../../currencyFormats[@numberSystem='latn']/currencySpacing"}) {
			return "", fmt.Errorf("expected currencySpacing alias to locale latn")
		}
	}
	return pattern, validateNumberPattern(pattern, marker)
}

func (root numberRootData) fill(numbers map[string]Numbers) {
	for _, data := range numbers {
		for system, pattern := range root.percent {
			if _, ok := data.PercentPatterns[system]; !ok {
				data.PercentPatterns[system] = pattern
			}
		}
		for system, pattern := range root.currency {
			if _, ok := data.CurrencyPatterns[system]; !ok {
				data.CurrencyPatterns[system] = map[string]string{"standard": pattern}
			}
		}
		for system, symbols := range root.symbols {
			if _, ok := data.Symbols[system]; !ok {
				symbols.RangeSign = data.Symbols[data.DefaultNumberingSystem].RangeSign
				data.Symbols[system] = symbols
			}
		}
	}
}
