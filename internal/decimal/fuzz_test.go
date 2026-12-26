package decimal

import "testing"

func FuzzParseIntl(f *testing.F) {
	seeds := []string{
		"", "0", "-0", "+0", "12345678901234567890.123456789",
		"1e308", "-1e-308", "1e999999", "-1e-999999",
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
		_ = v.AppendCanonical(nil)
	})
}
