package cldr

import (
	"bytes"
	"strings"
	"testing"
)

func TestNumberRootRejectsInvalidInput(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, version, context string
		pin, xml               []byte
	}{
		{"version", "49.0.0", "VERSION cldr", numberRootPin, numberRootXML},
		{"SHA", "48.1.0", "SHA-256", numberRootPin, append(bytes.Clone(numberRootXML), ' ')},
		{"pin JSON", "48.1.0", "source.json", []byte(`{`), numberRootXML},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := parseNumberRoot(tc.version, tc.pin, tc.xml)
			if err == nil || !strings.Contains(err.Error(), tc.context) {
				t.Fatalf("parseNumberRoot() error = %v, want %s", err, tc.context)
			}
		})
	}
}

func TestNumberRootRejectsUnsupportedFormats(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ old, replacement, family string }{
		{"../percentFormats[@numberSystem='latn']", "../percentFormats[@numberSystem='arab']", "percentFormats"},
		{"../currencyFormats[@numberSystem='latn']", "../currencyFormats[@numberSystem='arab']", "currencyFormats"},
		{"../currencyFormat[@type='standard']", "../currencyFormat[@type='accounting']", "currencyFormats"},
		{"../../currencyFormats[@numberSystem='latn']/currencySpacing", "../currencySpacing", "currencyFormats"},
		{"<pattern>#,##0%</pattern>", "<pattern>#,##0</pattern>", "percentFormats"},
		{"<pattern>#,##0.00\u00a0¤</pattern>", "<pattern>#,##0.00</pattern>", "currencyFormats"},
	} {
		data := bytes.Replace(numberRootXML, []byte(tc.old), []byte(tc.replacement), 1)
		if _, err := parseRootNumbers(data); err == nil || !strings.Contains(err.Error(), tc.family) {
			t.Errorf("replacing %q: error = %v, want %s", tc.old, err, tc.family)
		}
	}
}

func TestRootSymbolsRejectsInvalidData(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, old, replacement, context string }{
		{"missing group", `<group>٬</group>`, ``, "missing group"},
		{"alias source", `source="locale" path="../symbols[@numberSystem='latn']"`, `source="root" path="../symbols[@numberSystem='latn']"`, "unsupported alias"},
		{"alias path", `../symbols[@numberSystem='latn']`, `../symbols[@numberSystem='arab']`, "unsupported alias"},
		{"duplicate system", `numberSystem="arabext"`, `numberSystem="arab"`, "duplicate"},
		{"missing system", `numberSystem="adlm"`, `numberSystem="unknown"`, "symbols[adlm]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			xml := strings.Replace(string(numberRootXML), tc.old, tc.replacement, 1)
			if xml == string(numberRootXML) {
				t.Fatalf("root source missing %q", tc.old)
			}
			_, err := parseRootNumbers([]byte(xml))
			if err == nil || !strings.Contains(err.Error(), tc.context) {
				t.Fatalf("parseRootNumbers() error = %v, want %s", err, tc.context)
			}
		})
	}
}
