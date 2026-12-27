package numberformat

import (
	"fmt"
	"reflect"
	"testing"

	pubdecimal "github.com/agentable/go-intl/decimal"
	cldrpattern "github.com/agentable/go-intl/internal/pattern"
)

func TestCompactPatternQuotedLiterals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		pattern string
		parts   []Part
	}{
		{"00\u00a0тис'.'", []Part{{Type: PartInteger, Value: "10"}, {Type: PartLiteral, Value: "\u00a0"}, {Type: PartCompact, Value: "тис."}}},
		{"00 o''clock", []Part{{Type: PartInteger, Value: "10"}, {Type: PartLiteral, Value: " "}, {Type: PartCompact, Value: "o'clock"}}},
		{"'0;'00K", []Part{{Type: PartCompact, Value: "0;"}, {Type: PartInteger, Value: "10"}, {Type: PartCompact, Value: "K"}}},
		{"00'a;0'", []Part{{Type: PartInteger, Value: "10"}, {Type: PartCompact, Value: "a;0"}}},
		{"00K;'-'00K", []Part{{Type: PartInteger, Value: "10"}, {Type: PartCompact, Value: "K"}}},
	} {
		t.Run(tc.pattern, func(t *testing.T) {
			t.Parallel()
			parsed, err := cldrpattern.ParseCompact(4, tc.pattern)
			if err != nil {
				t.Fatal(err)
			}
			got := compileCompactAffixPattern(parsed, Part{}).append([]Part{{Type: PartInteger, Value: "10"}})
			if !reflect.DeepEqual(got, tc.parts) {
				t.Errorf("parts = %#v, want %#v", got, tc.parts)
			}
			if got := parsed.Exponent; got != 3 {
				t.Errorf("exponent = %d, want 3", got)
			}
		})
	}
}

func TestCompactExplicitOneRule(t *testing.T) {
	t.Parallel()
	type compactCase struct {
		name string
		opts Options
		val  pubdecimal.Value
		want string
	}
	padded := Options{Notation: CompactNotation, CompactDisplay: LongCompactDisplay, MinimumIntegerDigits: 2}
	cases := []compactCase{
		{"negative padded", padded, pubdecimal.Int(-1000), "-01 millier"},
		{"fractional padded", padded, pubdecimal.Int(1100), "01,1 millier"},
		{
			name: "fr long 1000",
			opts: Options{Notation: CompactNotation, CompactDisplay: LongCompactDisplay},
			val:  pubdecimal.Int(1000),
			want: "mille",
		},
		{
			name: "fr long 1000 with mfd=1",
			opts: Options{Notation: CompactNotation, CompactDisplay: LongCompactDisplay, MinimumFractionDigits: new(1)},
			val:  pubdecimal.Int(1000),
			want: "mille",
		},
		{
			name: "fr long -1000 keeps sign and digit",
			opts: Options{Notation: CompactNotation, CompactDisplay: LongCompactDisplay},
			val:  pubdecimal.Int(-1000),
			want: "-1 millier",
		},
		{
			name: "fr long 1400",
			opts: Options{Notation: CompactNotation, CompactDisplay: LongCompactDisplay},
			val:  pubdecimal.Int(1400),
			want: "1,4 millier",
		},
		{
			name: "fr long 2000",
			opts: Options{Notation: CompactNotation, CompactDisplay: LongCompactDisplay},
			val:  pubdecimal.Int(2000),
			want: "2 mille",
		},
	}
	check := func(tc compactCase) {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f, err := New("fr", tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			if got := f.Format(tc.val); got != tc.want {
				t.Errorf("Format = %q, want %q", got, tc.want)
			}
			if got := string(f.AppendFormat(nil, tc.val)); got != tc.want {
				t.Errorf("AppendFormat = %q, want %q", got, tc.want)
			}
			parts := f.FormatToParts(tc.val)
			if tc.want == "mille" && (len(parts) != 1 || parts[0].Type != PartCompact) {
				t.Errorf("want only a compact part, got %#v", parts)
			}
			if got := partsText(parts); got != tc.want {
				t.Errorf("FormatToParts text = %q, want %q (%#v)", got, tc.want, parts)
			}
		})
	}
	for _, tc := range cases {
		check(tc)
	}
	for _, width := range []int{2, 21} {
		opts := Options{Notation: CompactNotation, CompactDisplay: LongCompactDisplay, MinimumIntegerDigits: width}
		for _, n := range []float64{999.9, 1000, 1001} {
			check(compactCase{fmt.Sprintf("padded-%d/%g", width, n), opts, pubdecimal.Float(n), "mille"})
		}
	}
}
