package decimal

import (
	"bytes"
	"testing"
)

func FuzzParseIntl(f *testing.F) {
	seeds := []string{
		"", "0", "-0", "+0", "12345678901234567890.123456789",
		"1.2e-9", "-1.2e25", "1e308", "-1e-308", "1e999999", "-1e-999999",
		"0b101010", "0o755", "0xdeadbeef", "Infinity", "-Infinity", "+Infinity", "NaN",
		"   42.5  ", "1_000", "1.2.3", "e10", "0x", "0b2", "--1",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		v, err := ParseIntl(input)
		if err != nil {
			return
		}
		_ = QuantizeToIncrement(v, 5, -2, RoundHalfExpand)
		text := v.AppendCanonical(nil)
		restored, err := ParseStored(string(text))
		if err != nil {
			t.Fatalf("ParseStored(%q) after ParseIntl(%q): %v", text, input, err)
		}
		if restored.form != v.form || restored.Negative() != v.Negative() || restored.Cmp(v) != 0 {
			t.Fatalf("ParseIntl(%q) changed value after storing %q", input, text)
		}
		if again := restored.AppendCanonical(nil); !bytes.Equal(again, text) {
			t.Fatalf("canonical text changed from %q to %q", text, again)
		}
	})
}
