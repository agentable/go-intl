package relativetimeformat

import "testing"

func TestFormatToPartsTypedConstants(t *testing.T) {
	t.Parallel()
	rtf, err := New("en", Options{Numeric: NumericAlways})
	if err != nil {
		t.Fatalf("New err = %v", err)
	}
	parts, err := rtf.FormatToParts(-3, Day)
	if err != nil {
		t.Fatalf("FormatToParts err = %v", err)
	}
	wantTypes := map[PartType]bool{}
	for _, part := range parts {
		switch part.Type {
		case PartLiteral, PartInteger, PartGroup, PartDecimal, PartFraction,
			PartPlusSign, PartMinusSign, PartInfinity, PartNaN:
			wantTypes[part.Type] = true
		default:
			t.Fatalf("unexpected PartType %q in parts: %+v", part.Type, parts)
		}
	}
	if !wantTypes[PartInteger] {
		t.Fatalf("expected at least one PartInteger in parts: %+v", parts)
	}
}
