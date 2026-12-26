package pluralrules

import (
	"math"
	"math/big"
	"testing"

	pubdecimal "github.com/agentable/go-intl/decimal"
)

func TestSelectRangeBridgeEquality(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		options      Options
		starts, ends []pubdecimal.Value
		want         Category
	}{
		{"opposite signs", Options{}, []pubdecimal.Value{pubdecimal.Int(-1), pubdecimal.Float(-1), pubdecimal.BigInt(big.NewInt(-1)), decimalValue("-1")}, []pubdecimal.Value{pubdecimal.Int(1), pubdecimal.Uint(1), pubdecimal.Float(1), pubdecimal.BigInt(big.NewInt(1)), decimalValue("1.00")}, One},
		{"visible zeros", Options{MinimumFractionDigits: new(2)}, []pubdecimal.Value{pubdecimal.Int(-1), pubdecimal.Float(-1), decimalValue("-1")}, []pubdecimal.Value{pubdecimal.Int(1), pubdecimal.Uint(1), pubdecimal.Float(1), decimalValue("1")}, Other},
		{"rounded equality", Options{MaximumFractionDigits: new(0)}, []pubdecimal.Value{pubdecimal.Float(-1.2), decimalValue("-1.2")}, []pubdecimal.Value{pubdecimal.Float(1.3), decimalValue("1.3")}, One},
		{"zero", Options{}, []pubdecimal.Value{pubdecimal.Int(0), pubdecimal.Float(math.Copysign(0, -1)), decimalValue("-0")}, []pubdecimal.Value{pubdecimal.Int(0), pubdecimal.Uint(0), pubdecimal.Float(0), decimalValue("0")}, Other},
		{"minimum signed integer", Options{}, []pubdecimal.Value{pubdecimal.Int(math.MinInt64), pubdecimal.Float(math.MinInt64), pubdecimal.BigInt(new(big.Int).SetInt64(math.MinInt64)), decimalValue("-9223372036854775808")}, []pubdecimal.Value{pubdecimal.Uint(1 << 63), pubdecimal.Float(1 << 63), pubdecimal.BigInt(new(big.Int).SetUint64(1 << 63)), decimalValue("9223372036854775808")}, Other},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rules, err := New("en", tc.options)
			if err != nil {
				t.Fatal(err)
			}
			for i, start := range tc.starts {
				for j, end := range tc.ends {
					got, err := rules.SelectRange(start, end)
					if err != nil || got != tc.want {
						t.Errorf("SelectRange(bridge %d, bridge %d) = %s, %v; want %s, nil", i, j, got, err, tc.want)
					}
				}
			}
		})
	}
}

func TestSelectRangeNotationIdentity(t *testing.T) {
	t.Parallel()
	for _, notation := range []Notation{ScientificNotation, EngineeringNotation} {
		for _, tc := range []struct {
			name, loc    string
			starts, ends []pubdecimal.Value
			maxFraction  *int
			want         Category
		}{
			{"different magnitudes", "en", []pubdecimal.Value{pubdecimal.Int(1), pubdecimal.Float(1), decimalValue("1")}, []pubdecimal.Value{pubdecimal.Int(1000), pubdecimal.Float(1000), decimalValue("1000")}, nil, Other},
			{"different magnitudes two", "ar", []pubdecimal.Value{pubdecimal.Int(2), pubdecimal.Float(2), decimalValue("2")}, []pubdecimal.Value{pubdecimal.Int(2000), pubdecimal.Float(2000), decimalValue("2000")}, nil, Other},
			{"other control", "en", []pubdecimal.Value{pubdecimal.Int(2), pubdecimal.Float(2), decimalValue("2")}, []pubdecimal.Value{pubdecimal.Int(2000), pubdecimal.Float(2000), decimalValue("2000")}, nil, Other},
			{"rounded equality", "en", []pubdecimal.Value{pubdecimal.Float(1.1), decimalValue("1.1")}, []pubdecimal.Value{pubdecimal.Float(1.2), decimalValue("1.2")}, new(0), One},
			{"rounded equality two", "ar", []pubdecimal.Value{pubdecimal.Float(2.1), decimalValue("2.1")}, []pubdecimal.Value{pubdecimal.Float(2.2), decimalValue("2.2")}, new(0), Two},
		} {
			t.Run(string(notation)+"/"+tc.name, func(t *testing.T) {
				t.Parallel()
				rules, err := New(tc.loc, Options{
					Notation:              notation,
					MaximumFractionDigits: tc.maxFraction,
				})
				if err != nil {
					t.Fatal(err)
				}
				for i, start := range tc.starts {
					for j, end := range tc.ends {
						if got, err := rules.SelectRange(start, end); err != nil || got != tc.want {
							t.Errorf("SelectRange(bridges %d/%d) = %s, %v; want %s, nil", i, j, got, err, tc.want)
						}
					}
				}
			})
		}
	}
}

func TestOrdinalRangeCategoryPairs(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, loc  string
		start, end int64
		want       Category
	}{
		{"english sparse", "en", 1, 2, Other},
		{"welsh explicit", "cy", 1, 2, Two},
		{"welsh sparse", "cy", 3, 2, Other},
		{"english equal", "en", 2, 2, Two},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rules, err := New(tc.loc, Options{Type: Ordinal})
			if err != nil {
				t.Fatal(err)
			}
			got, err := rules.SelectRange(pubdecimal.Int(tc.start), pubdecimal.Int(tc.end))
			if err != nil || got != tc.want {
				t.Fatalf("SelectRange(%d,%d) = %s, %v; want %s, nil", tc.start, tc.end, got, err, tc.want)
			}
		})
	}
}

func TestStripIfIntegerBridgeValues(t *testing.T) {
	t.Parallel()
	rules, err := New("en", Options{TrailingZeroDisplay: StripIfIntegerTrailingZeroDisplay})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		n    int64
		text string
	}{
		{10, "10"}, {100, "100"}, {1000, "1000"}, {-100, "-100"},
	} {
		values := []pubdecimal.Value{pubdecimal.Int(tc.n), pubdecimal.Float(float64(tc.n)), pubdecimal.BigInt(big.NewInt(tc.n)), decimalValue(tc.text)}
		if tc.n >= 0 {
			values = append(values, pubdecimal.Uint(uint64(tc.n)))
		}
		for i, value := range values {
			if got := rules.Select(value); got != Other {
				t.Errorf("Select(%s, bridge %d) = %s; want other", tc.text, i, got)
			}
			for j, end := range values {
				if got, err := rules.SelectRange(value, end); err != nil || got != Other {
					t.Errorf("SelectRange(%s, bridges %d/%d) = %s, %v; want other, nil", tc.text, i, j, got, err)
				}
			}
		}
	}
}
