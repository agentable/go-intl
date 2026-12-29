package numbering

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// DefaultNumberingSystem is the ECMA-402 default decimal numbering system.
const DefaultNumberingSystem = "latn"

// SimpleNumberingSystems returns ECMA-402 Table 28,
// AvailableCanonicalNumberingSystems, as an independent sorted slice.
func SimpleNumberingSystems() []string {
	out := make([]string, len(simpleNumberingSystems))
	for i := range &simpleNumberingSystems {
		out[i] = simpleNumberingSystems[i].name
	}
	return out
}

type simpleNumberingSystem struct {
	name string
	zero rune
}

var simpleNumberingSystems = [...]simpleNumberingSystem{
	{"adlm", 0x1E950},
	{"ahom", 0x11730},
	{"arab", 0x0660},
	{"arabext", 0x06F0},
	{"bali", 0x1B50},
	{"beng", 0x09E6},
	{"bhks", 0x11C50},
	{"brah", 0x11066},
	{"cakm", 0x11136},
	{"cham", 0xAA50},
	{"deva", 0x0966},
	{"diak", 0x11950},
	{"fullwide", 0xFF10},
	{"gara", 0x10D40},
	{"gong", 0x11DA0},
	{"gonm", 0x11D50},
	{"gujr", 0x0AE6},
	{"gukh", 0x16130},
	{"guru", 0x0A66},
	{"hanidec", 0},
	{"hmng", 0x16B50},
	{"hmnp", 0x1E140},
	{"java", 0xA9D0},
	{"kali", 0xA900},
	{"kawi", 0x11F50},
	{"khmr", 0x17E0},
	{"knda", 0x0CE6},
	{"krai", 0x16D70},
	{"lana", 0x1A80},
	{"lanatham", 0x1A90},
	{"laoo", 0x0ED0},
	{"latn", 0x0030},
	{"lepc", 0x1C40},
	{"limb", 0x1946},
	{"mathbold", 0x1D7CE},
	{"mathdbl", 0x1D7D8},
	{"mathmono", 0x1D7F6},
	{"mathsanb", 0x1D7EC},
	{"mathsans", 0x1D7E2},
	{"mlym", 0x0D66},
	{"modi", 0x11650},
	{"mong", 0x1810},
	{"mroo", 0x16A60},
	{"mtei", 0xABF0},
	{"mymr", 0x1040},
	{"mymrepka", 0x116DA},
	{"mymrpao", 0x116D0},
	{"mymrshan", 0x1090},
	{"mymrtlng", 0xA9F0},
	{"nagm", 0x1E4F0},
	{"newa", 0x11450},
	{"nkoo", 0x07C0},
	{"olck", 0x1C50},
	{"onao", 0x1E5F1},
	{"orya", 0x0B66},
	{"osma", 0x104A0},
	{"outlined", 0x1CCF0},
	{"rohg", 0x10D30},
	{"saur", 0xA8D0},
	{"segment", 0x1FBF0},
	{"shrd", 0x111D0},
	{"sind", 0x112F0},
	{"sinh", 0x0DE6},
	{"sora", 0x110F0},
	{"sund", 0x1BB0},
	{"sunu", 0x11BF0},
	{"takr", 0x116C0},
	{"talu", 0x19D0},
	{"tamldec", 0x0BE6},
	{"telu", 0x0C66},
	{"thai", 0x0E50},
	{"tibt", 0x0F20},
	{"tirh", 0x114D0},
	{"tnsa", 0x16AC0},
	{"tols", 0x11DE0},
	{"vaii", 0xA620},
	{"wara", 0x118E0},
	{"wcho", 0x1E2F0},
}

var hanidecDigits = [...]string{"〇", "一", "二", "三", "四", "五", "六", "七", "八", "九"}

// IsSimpleNumberingSystem reports whether name is in ECMA-402 Table 28.
func IsSimpleNumberingSystem(name string) bool {
	_, ok := slices.BinarySearchFunc(simpleNumberingSystems[:], name, func(entry simpleNumberingSystem, target string) int {
		return strings.Compare(entry.name, target)
	})
	return ok
}

// DigitMapper holds pre-resolved digit mapping state for one numbering system.
type DigitMapper struct {
	zero    rune
	hanidec bool
	ascii   bool
}

// NewDigitMapper resolves numberingSystem once at formatter construction.
func NewDigitMapper(numberingSystem string) DigitMapper {
	if numberingSystem == "" || numberingSystem == DefaultNumberingSystem {
		return DigitMapper{ascii: true}
	}
	if numberingSystem == "hanidec" {
		return DigitMapper{hanidec: true}
	}
	if zero, ok := digitZeroFor(numberingSystem); ok {
		return DigitMapper{zero: zero}
	}
	return DigitMapper{ascii: true}
}

// IsASCII reports whether the mapper leaves ASCII decimal digits unchanged.
func (m DigitMapper) IsASCII() bool { return m.ascii }

// AppendLocalized appends s to dst, substituting ASCII digits '0'-'9'.
func (m DigitMapper) AppendLocalized(dst []byte, s string) []byte {
	if m.ascii {
		return append(dst, s...)
	}
	for i := 0; i < len(s); {
		b := s[i]
		if b >= '0' && b <= '9' {
			d := b - '0'
			if m.hanidec {
				dst = append(dst, hanidecDigits[d]...)
			} else {
				dst = utf8.AppendRune(dst, m.zero+rune(d))
			}
			i++
			continue
		}
		if b < 0x80 {
			dst = append(dst, b)
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		dst = utf8.AppendRune(dst, r)
		i += size
	}
	return dst
}

// AppendLocalizedBytes appends s to dst, substituting ASCII digits '0'-'9'.
func (m DigitMapper) AppendLocalizedBytes(dst, s []byte) []byte {
	if m.ascii {
		return append(dst, s...)
	}
	for i := 0; i < len(s); {
		b := s[i]
		if b >= '0' && b <= '9' {
			d := b - '0'
			if m.hanidec {
				dst = append(dst, hanidecDigits[d]...)
			} else {
				dst = utf8.AppendRune(dst, m.zero+rune(d))
			}
			i++
			continue
		}
		if b < 0x80 {
			dst = append(dst, b)
			i++
			continue
		}
		r, size := utf8.DecodeRune(s[i:])
		dst = utf8.AppendRune(dst, r)
		i += size
	}
	return dst
}

// AppendInt appends a non-negative integer in this numbering system.
func (m DigitMapper) AppendInt(dst []byte, value int) []byte {
	return m.AppendInt64(dst, int64(value))
}

// AppendInt64 appends a non-negative integer in this numbering system.
func (m DigitMapper) AppendInt64(dst []byte, value int64) []byte {
	if m.ascii {
		return strconv.AppendInt(dst, value, 10)
	}
	var buf [20]byte
	raw := strconv.AppendInt(buf[:0], value, 10)
	return m.AppendLocalizedBytes(dst, raw)
}

// AppendTwoDigit appends a 0..99 integer zero-padded to two digits.
func (m DigitMapper) AppendTwoDigit(dst []byte, value int) []byte {
	tens := value / 10 % 10
	ones := value % 10
	if m.ascii {
		return append(dst, byte('0'+tens), byte('0'+ones))
	}
	if m.hanidec {
		dst = append(dst, hanidecDigits[tens]...)
		return append(dst, hanidecDigits[ones]...)
	}
	dst = utf8.AppendRune(dst, m.zero+rune(tens))
	return utf8.AppendRune(dst, m.zero+rune(ones))
}

// LocalizeDigits replaces ASCII decimal digits with the ECMA-402 simple digit
// set for numberingSystem. Unsupported systems are left unchanged.
func LocalizeDigits(s, numberingSystem string) string {
	if numberingSystem == "" || numberingSystem == DefaultNumberingSystem || !strings.ContainsAny(s, "0123456789") {
		return s
	}
	mapper := NewDigitMapper(numberingSystem)
	if mapper.ascii {
		return s
	}
	var scratch [64]byte
	return string(mapper.AppendLocalized(scratch[:0], s))
}

func digitZeroFor(numberingSystem string) (rune, bool) {
	index, ok := slices.BinarySearchFunc(simpleNumberingSystems[:], numberingSystem, func(entry simpleNumberingSystem, target string) int {
		return strings.Compare(entry.name, target)
	})
	if !ok || simpleNumberingSystems[index].zero == 0 {
		return 0, false
	}
	return simpleNumberingSystems[index].zero, true
}
