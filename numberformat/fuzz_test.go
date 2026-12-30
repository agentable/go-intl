package numberformat

import (
	"errors"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"testing"

	intl "github.com/agentable/go-intl"
	pubdecimal "github.com/agentable/go-intl/decimal"
	"github.com/agentable/go-intl/pluralrules"
)

func FuzzNumberFormatPartition(f *testing.F) {
	for _, value := range []float64{0, math.Copysign(0, -1), 1.005, -1.005, 999.995, 9007199254740992, math.NaN(), math.Inf(1), math.Inf(-1), 1e100} {
		for scenario := range uint8(7) {
			f.Add(math.Float64bits(value), math.Float64bits(-value), scenario, uint8(0), scenario, uint8(2), uint8(6))
		}
	}
	for _, start := range []float64{0, 2} {
		f.Add(math.Float64bits(start), math.Float64bits(1), uint8(6), uint8(0), uint8(0), uint8(0), uint8(6))
	}
	// Equal display after rounding a negative zero or suppressing the sign of a currency amount.
	f.Add(math.Float64bits(-0.01), math.Float64bits(0.01), uint8(7), uint8(0), uint8(0), uint8(0), uint8(6))
	f.Add(math.Float64bits(-1), math.Float64bits(1), uint8(15), uint8(0), uint8(0), uint8(2), uint8(6))
	for bridge := uint8(1); bridge < 5; bridge++ {
		f.Add(uint64(9007199254740993), uint64(17), uint8(0), bridge, uint8(0), uint8(0), uint8(8))
	}
	f.Fuzz(func(t *testing.T, a, b uint64, scenario, bridges, language, precision, rounding uint8) {
		tag := []string{"en", "ru", "ar", "zh", "fr"}[int(language)%5]
		digits := int(precision % 7)
		modes := []RoundingMode{"ceil", "floor", "expand", "trunc", "halfCeil", "halfFloor", "halfExpand", "halfTrunc", "halfEven", "invalid"}
		mode := modes[int(rounding)%len(modes)]
		opts := Options{MaximumFractionDigits: new(digits), RoundingMode: mode}
		signs := [...]SignDisplay{AutoSignDisplay, NegativeSignDisplay, NeverSignDisplay, ExceptZeroSignDisplay, AlwaysSignDisplay}
		opts.SignDisplay = signs[int(scenario/7)%len(signs)]
		switch scenario % 7 {
		case 1:
			opts.Style, opts.Currency = CurrencyStyle, "USD"
		case 2:
			opts.Style, opts.Unit, opts.UnitDisplay = UnitStyle, "meter-per-second", LongUnitDisplay
		case 3:
			opts.Notation = CompactNotation
		case 4:
			opts.Notation = ScientificNotation
		case 5:
			opts.NumberingSystem = "arab"
		case 6:
			tag = "ne"
			opts.Style, opts.Unit, opts.UnitDisplay = UnitStyle, "mile", LongUnitDisplay
		}
		if precision&8 != 0 {
			opts.MinimumFractionDigits = new(digits)
			opts.RoundingIncrement = []int{1, 5, 25}[int(precision>>4)%3]
		} else if precision&16 != 0 {
			opts.MaximumSignificantDigits = 3
			opts.RoundingPriority = []RoundingPriority{AutoRoundingPriority, MorePrecisionRoundingPriority, LessPrecisionRoundingPriority}[int(precision>>5)%3]
		}
		format, err := New(tag, opts)
		if mode == "invalid" {
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("invalid mode error = %v", err)
			}
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		if format.ResolvedOptions().RoundingMode != mode {
			t.Fatal("rounding mode did not reach resolved options")
		}
		input, nanA := fuzzNumberValue(t, a, bridges%5, precision)
		endpoint, nanB := fuzzNumberValue(t, b, (bridges/5)%5, precision)
		var joined strings.Builder
		for _, part := range format.FormatToParts(input) {
			joined.WriteString(part.Value)
		}
		startText := format.Format(input)
		if startText != joined.String() {
			t.Fatalf("text %q != parts %q", startText, joined.String())
		}
		if bridges%5 == 1 {
			exact, err := pubdecimal.Parse(strconv.FormatInt(int64(a), 10))
			if err != nil {
				t.Fatal(err)
			}
			if startText != format.Format(pubdecimal.BigInt(big.NewInt(int64(a)))) || startText != format.Format(exact) {
				t.Fatal("exact integer bridges disagree")
			}
		}
		text, err := format.FormatRange(input, endpoint)
		parts, partsErr := format.FormatRangeToParts(input, endpoint)
		if nanA || nanB {
			if !errors.Is(err, intl.ErrInvalidValue) || !errors.Is(partsErr, intl.ErrInvalidValue) {
				t.Fatalf("NaN range errors = %v, %v", err, partsErr)
			}
		} else {
			if err != nil || partsErr != nil {
				t.Fatalf("valid range errors = %v, %v", err, partsErr)
			}
			joined.Reset()
			var hasStart, hasEnd bool
			approx := 0
			for _, part := range parts {
				if part.Type == PartApproximatelySign {
					approx++
				}
				switch part.Source {
				case intl.StartRange:
					hasStart = true
				case intl.EndRange:
					hasEnd = true
				case intl.Shared:
				default:
					t.Fatalf("invalid source %q", part.Source)
				}
				joined.WriteString(part.Value)
			}
			if startText == format.Format(endpoint) {
				if hasStart || hasEnd || approx != 1 {
					t.Fatalf("equal display %q needs one shared approximation: %#v", startText, parts)
				}
			} else if !hasStart || !hasEnd || approx != 0 {
				t.Fatalf("distinct endpoints lost in range %q: %#v", text, parts)
			}
			if text != joined.String() {
				t.Fatalf("range %q != parts %q", text, joined.String())
			}
		}
		rules, err := pluralrules.New(tag, pluralrules.Options{MaximumFractionDigits: new(digits), RoundingMode: pluralrules.RoundingMode(mode)})
		if err != nil {
			t.Fatal(err)
		}
		category := rules.SelectFloat(math.Float64frombits(a))
		if !slices.Contains(rules.ResolvedOptions().PluralCategories, category) {
			t.Fatalf("category %v outside resolved set", category)
		}
	})
}

func fuzzNumberValue(t *testing.T, bits uint64, bridge, scale uint8) (pubdecimal.Value, bool) {
	t.Helper()
	switch bridge {
	case 1:
		return pubdecimal.Int(int64(bits)), false
	case 2:
		return pubdecimal.Uint(bits), false
	case 3:
		return pubdecimal.BigInt(new(big.Int).Lsh(new(big.Int).SetUint64(bits), uint(scale%128))), false
	case 4:
		v, err := pubdecimal.Parse(strconv.FormatInt(int64(bits), 10) + "e-" + strconv.Itoa(int(scale%10)))
		if err != nil {
			t.Fatal(err)
		}
		return v, false
	default:
		value := math.Float64frombits(bits)
		if !math.IsNaN(value) && !math.IsInf(value, 0) && math.Abs(value) > 1e100 {
			value = math.Copysign(1e100, value)
		}
		return pubdecimal.Float(value), math.IsNaN(value)
	}
}

func FuzzNumberFormatRationalRounding(f *testing.F) {
	for _, n := range []int64{0, 5, -5, 15, -15, 1005, -1005, 999995, 9007199254740993} {
		for mode := range uint8(3) {
			f.Add(n, uint8(3), uint8(2), uint8(1), mode)
		}
	}
	f.Fuzz(func(t *testing.T, n int64, scale, digits, step, mode uint8) {
		power, fraction := int(scale%10), int(digits%4)
		increment := []int64{1, 5, 25}[step%3]
		rounding := []RoundingMode{HalfExpandRoundingMode, HalfEvenRoundingMode, TruncRoundingMode}[mode%3]
		denominator := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(power)), nil)
		rat := new(big.Rat).SetFrac(big.NewInt(n), denominator)
		input, err := pubdecimal.Parse(strconv.FormatInt(n, 10) + "e-" + strconv.Itoa(power))
		if err != nil {
			t.Fatal(err)
		}
		format, err := New("en", Options{
			UseGrouping: UseGroupingFalse, MinimumFractionDigits: new(fraction), MaximumFractionDigits: new(fraction),
			RoundingIncrement: int(increment), RoundingMode: rounding,
		})
		if err != nil {
			t.Fatal(err)
		}
		unit := new(big.Rat).SetFrac(big.NewInt(increment), new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(fraction)), nil))
		units := new(big.Rat).Quo(new(big.Rat).Abs(rat), unit)
		quotient, remainder := new(big.Int), new(big.Int)
		quotient.QuoRem(units.Num(), units.Denom(), remainder)
		cmp := new(big.Int).Lsh(remainder, 1).Cmp(units.Denom())
		if rounding != TruncRoundingMode && (cmp > 0 || cmp == 0 && (rounding == HalfExpandRoundingMode || quotient.Bit(0) == 1)) {
			quotient.Add(quotient, big.NewInt(1))
		}
		want := new(big.Rat).Mul(new(big.Rat).SetInt(quotient), unit).FloatString(fraction)
		if n < 0 {
			want = "-" + want
		}
		if got := format.Format(input); got != want {
			t.Fatalf("Format(%s, %s, increment %d, digits %d)=%q, want %q", rat, rounding, increment, fraction, got, want)
		}
	})
}
