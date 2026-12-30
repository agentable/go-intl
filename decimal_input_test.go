package intl_test

import (
	"encoding/json/v2"
	"errors"
	"math"
	"math/big"
	"strings"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/decimal"
	"github.com/agentable/go-intl/numberformat"
	"github.com/agentable/go-intl/pluralrules"
)

func TestDecimalParseRejectsBackendSpecialSpellings(t *testing.T) {
	t.Parallel()

	for _, input := range []string{"inf", "-inf", "+inf", "nan", "sNaN", "NAN", "infinity", "NaN42", "-NaN"} {
		t.Run(input, func(t *testing.T) {
			t.Parallel()
			_, err := decimal.Parse(input)
			if !errors.Is(err, intl.ErrInvalidValue) {
				t.Fatalf("decimal.Parse(%q) error = %v, want intl.ErrInvalidValue", input, err)
			}
			detail, ok := errors.AsType[*intl.Error](err)
			if !ok || detail.Owner != "decimal" || detail.Name != "value" || detail.Value != input {
				t.Fatalf("decimal.Parse(%q) error details = %#v", input, detail)
			}
		})
	}
}

func TestDecimalStringNumericGrammar(t *testing.T) {
	t.Parallel()
	nf, err := numberformat.New("en", numberformat.Options{UseGrouping: numberformat.UseGroupingFalse, MaximumFractionDigits: new(2)})
	if err != nil {
		t.Fatal(err)
	}
	pr, err := pluralrules.New("en", pluralrules.Options{})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ input, text, category string }{
		{"", "0", "other"}, {" \t\n\r\v\f\u00a0\u1680\u2000\u2028\u2029\u202f\u205f\u3000\ufeff", "0", "other"},
		{" 1 ", "1", "one"}, {"0b1", "1", "one"}, {"0B10", "2", "other"},
		{"0o10", "8", "other"}, {"0O1", "1", "one"}, {"0x10", "16", "other"}, {"0Xf", "15", "other"},
		{"+.5", "0.5", "other"}, {"1.e0", "1", "one"}, {"-0.0", "-0", "other"},
		{"9007199254740993.1", "9007199254740993.1", "other"}, {"0x20000000000001", "9007199254740993", "other"},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			t.Parallel()
			v, err := decimal.Parse(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if got := nf.Format(v); got != tc.text {
				t.Errorf("Format = %q, want %q", got, tc.text)
			}
			if got := pr.Select(v).String(); got != tc.category {
				t.Errorf("Select = %q, want %q", got, tc.category)
			}
		})
	}
	for _, input := range []string{"\u00851", "\u180e1", "\u200b1", "1_000", "0x", "0b2", "0o8", "+0x1", "-0b1", "0x+1", "1e", ".", "1 2", "1e1.2"} {
		if _, err := decimal.Parse(input); !errors.Is(err, intl.ErrInvalidValue) {
			t.Errorf("decimal.Parse(%q): %v", input, err)
		}
	}
}

func TestDecimalNormalizeStringExtremes(t *testing.T) {
	t.Parallel()
	nf, err := numberformat.New("en", numberformat.Options{UseGrouping: numberformat.UseGroupingFalse})
	if err != nil {
		t.Fatal(err)
	}
	pr, err := pluralrules.New("en", pluralrules.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ input, text string }{{"1e309", "∞"}, {"-1e309", "-∞"}, {"1e-400", "0"}, {"-1e-400", "-0"}} {
		v, err := decimal.Parse(tc.input)
		if err != nil {
			t.Fatal(err)
		}
		if got := nf.Format(v); got != tc.text {
			t.Errorf("Format(%s) = %q", tc.input, got)
		}
		var text string
		for _, part := range nf.FormatToParts(v) {
			text += part.Value
		}
		if text != tc.text {
			t.Errorf("parts(%s) = %q", tc.input, text)
		}
		ranged, err := nf.FormatRange(v, v)
		if err != nil || ranged != "~"+tc.text {
			t.Errorf("range(%s) = %q, %v", tc.input, ranged, err)
		}
		parts, err := nf.FormatRangeToParts(v, v)
		if err != nil {
			t.Fatal(err)
		}
		text = ""
		for _, part := range parts {
			text += part.Value
			if part.Source != intl.Shared {
				t.Errorf("range source = %s", part.Source)
			}
		}
		if text != ranged {
			t.Errorf("range parts = %q, want %q", text, ranged)
		}
		if got := pr.Select(v); got != pluralrules.Other {
			t.Errorf("Select(%s) = %s", tc.input, got)
		}
		if got, err := pr.SelectRange(v, v); err != nil || got != pluralrules.Other {
			t.Errorf("SelectRange(%s) = %s, %v", tc.input, got, err)
		}
	}
	integer := new(big.Int).Exp(big.NewInt(10), big.NewInt(309), nil)
	if got := nf.Format(decimal.BigInt(integer)); got != integer.String() {
		t.Errorf("BigInt was range-normalized: %s", got)
	}
}

func decimalRoundTrips(t *testing.T, v decimal.Value) []decimal.Value {
	t.Helper()
	text, err := v.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	var restored decimal.Value
	if err := restored.UnmarshalText(text); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var decoded decimal.Value
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	return []decimal.Value{v, restored, decoded}
}

func TestDecimalRangeAtHalfCent(t *testing.T) {
	t.Parallel()
	nf, err := numberformat.New("en", numberformat.Options{Style: numberformat.CurrencyStyle, Currency: "USD"})
	if err != nil {
		t.Fatal(err)
	}
	floats := decimalRoundTrips(t, decimal.Float(1.005))
	for _, tc := range []struct{ text, forward, reverse string }{
		{"1.0049999999999999", "$1.00–$1.01", "$1.01–$1.00"},
		{"1.005", "~$1.01", "~$1.01"},
	} {
		v, err := decimal.Parse(tc.text)
		if err != nil {
			t.Fatal(err)
		}
		for i, value := range decimalRoundTrips(t, v) {
			other := floats[i]
			if got, err := nf.FormatRange(value, other); err != nil || got != tc.forward {
				t.Errorf("FormatRange(%s, 1.005) = %q, %v, want %q", tc.text, got, err, tc.forward)
			}
			if got, err := nf.FormatRange(other, value); err != nil || got != tc.reverse {
				t.Errorf("FormatRange(1.005, %s) = %q, %v, want %q", tc.text, got, err, tc.reverse)
			}
		}
	}
}

func TestDecimalJSONPreservesOptionalAmounts(t *testing.T) {
	t.Parallel()

	type row struct {
		Total   *decimal.Value   `json:"total,omitzero"`
		Amounts []*decimal.Value `json:"amounts"`
	}
	for _, zero := range []decimal.Value{decimal.Int(0), decimal.Uint(0)} {
		input := row{&zero, []*decimal.Value{nil, &zero, new(decimal.Float(math.Copysign(0, -1)))}}
		data, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		var decoded row
		if err := json.Unmarshal(data, &decoded); err != nil {
			t.Fatal(err)
		}
		const want = `{"total":"0","amounts":[null,"0","-0"]}`
		if got, err := json.Marshal(decoded); err != nil || string(data) != want || string(got) != want {
			t.Errorf("optional amounts round trip = %s -> %s, %v", data, got, err)
		}
	}
}

func TestDecimalParseScientificRoundTrip(t *testing.T) {
	t.Parallel()
	nf, err := numberformat.New("en", numberformat.Options{
		Notation: numberformat.ScientificNotation, MaximumSignificantDigits: 6,
	})
	if err != nil {
		t.Fatal(err)
	}
	check := func(input, canonical, formatted string) {
		t.Helper()
		v, err := decimal.Parse(input)
		if err != nil {
			t.Fatal(err)
		}
		for _, value := range decimalRoundTrips(t, v) {
			if got := value.String(); got != canonical {
				t.Errorf("Parse(%q).String() = %q, want %q", input, got, canonical)
			}
			if got := nf.Format(value); got != formatted {
				t.Errorf("Format(%q) = %q, want %q", input, got, formatted)
			}
		}
	}

	check("1.2e-9", "1.2e-9", "1.2E-9")
	check("-1.2e25", "-1.2e25", "-1.2E25")

	// 2^-1075 = 5^1075 × 10^-1075. Keep the last digit on either side of the tie.
	lo := new(big.Int).Exp(big.NewInt(5), big.NewInt(1075), nil)
	hi := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 1024), new(big.Int).Lsh(big.NewInt(1), 970))
	tail := strings.Repeat("0", 1024) + "1"
	check("-0."+lo.String()+"e-323", "-0", "-0E0")
	check(lo.String()+"."+tail+"e-1075", "2."+lo.String()[1:]+tail+"e-324", "2.47033E-324")
	check(hi.String()+"."+tail, "Infinity", "∞")
	check(hi.String()+"1e-1", "Infinity", "∞")
	for _, delta := range []int64{-1, 0, 1} {
		digits := new(big.Int).Add(lo, big.NewInt(delta)).String()
		text, formatted := "0", "0E0"
		if delta > 0 {
			text, formatted = digits[:1]+"."+digits[1:]+"e-324", "2.47033E-324"
		}
		for _, sign := range []string{"", "-"} {
			check(sign+digits+"e-1075", sign+text, sign+formatted)
		}

		n := new(big.Int).Add(hi, big.NewInt(delta))
		text, formatted = "Infinity", "∞"
		if delta < 0 {
			text, formatted = decimal.BigInt(n).String(), "1.79769E308"
		}
		check(n.String(), text, formatted)
		check("-"+n.String(), "-"+text, "-"+formatted)
		for base, prefix := range map[int]string{2: "0b", 8: "0o", 16: "0x"} {
			check(prefix+n.Text(base), text, formatted)
		}
	}
}

func TestDecimalSignificantRounding(t *testing.T) {
	t.Parallel()
	v, err := decimal.Parse("-1.05")
	if err != nil {
		t.Fatal(err)
	}
	// Each priority selects the two-significant-digit candidate at this midpoint.
	for priority, maxFraction := range map[numberformat.RoundingPriority]*int{
		numberformat.AutoRoundingPriority:          nil,
		numberformat.MorePrecisionRoundingPriority: new(0),
		numberformat.LessPrecisionRoundingPriority: new(3),
	} {
		for _, tc := range []struct {
			mode     numberformat.RoundingMode
			text     string
			category pluralrules.Category
		}{
			{numberformat.HalfCeilRoundingMode, "-1", pluralrules.One},
			{numberformat.HalfFloorRoundingMode, "-1.1", pluralrules.Other},
		} {
			nf, err := numberformat.New("en", numberformat.Options{
				MaximumSignificantDigits: 2, MaximumFractionDigits: maxFraction,
				RoundingPriority: priority, RoundingMode: tc.mode,
			})
			if err != nil {
				t.Fatal(err)
			}
			pr, err := pluralrules.New("en", pluralrules.Options{
				MaximumSignificantDigits: 2, MaximumFractionDigits: maxFraction,
				RoundingPriority: pluralrules.RoundingPriority(priority), RoundingMode: pluralrules.RoundingMode(tc.mode),
			})
			if err != nil {
				t.Fatal(err)
			}
			if got, category := nf.Format(v), pr.Select(v); got != tc.text || category != tc.category {
				t.Errorf("%s %s: got %q, %s, want %q, %s", priority, tc.mode, got, category, tc.text, tc.category)
			}
		}
	}
}

func TestDecimalIntegerRoundTrip(t *testing.T) {
	t.Parallel()

	standard, err := numberformat.New("en", numberformat.Options{UseGrouping: numberformat.UseGroupingFalse})
	if err != nil {
		t.Fatal(err)
	}
	scientific, err := numberformat.New("en", numberformat.Options{Notation: numberformat.ScientificNotation})
	if err != nil {
		t.Fatal(err)
	}
	rules, err := pluralrules.New("ru", pluralrules.Options{})
	if err != nil {
		t.Fatal(err)
	}
	const n = 1 << 57
	const digits = "144115188075855872"
	parsed, err := decimal.Parse(digits)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := standard.FormatFloat(n), standard.Format(decimal.Float(n)); got != want {
		t.Errorf("FormatFloat(1<<57) = %q, want %q", got, want)
	}
	if got, want := rules.SelectFloat(n), rules.Select(decimal.Float(n)); got != want {
		t.Errorf("SelectFloat(1<<57) = %v, want %v", got, want)
	}
	power := new(big.Int).Exp(big.NewInt(10), big.NewInt(400), nil)
	next := new(big.Int).Add(power, big.NewInt(1))
	for _, tc := range []struct {
		value            decimal.Value
		text, scientific string
		want             pluralrules.Category
	}{
		{decimal.Int(99), "99", "9.9E1", pluralrules.Many},
		{decimal.Uint(99), "99", "9.9E1", pluralrules.Many},
		{decimal.Float(math.Copysign(0, -1)), "-0", "-0E0", pluralrules.Many},
		{decimal.Int(math.MinInt64), "-9223372036854775808", "-9.223E18", pluralrules.Many},
		{decimal.Int(math.MaxInt64), "9223372036854775807", "9.223E18", pluralrules.Many},
		{decimal.Uint(math.MaxUint64), "18446744073709551615", "1.845E19", pluralrules.Many},
		{decimal.Int(n), digits, "1.441E17", pluralrules.Few},
		{decimal.Uint(n), digits, "1.441E17", pluralrules.Few},
		{decimal.BigInt(big.NewInt(n)), digits, "1.441E17", pluralrules.Few},
		{parsed, digits, "1.441E17", pluralrules.Few},
		{decimal.Float(n), "144115188075855870", "1.441E17", pluralrules.Many},
		{decimal.BigInt(power), power.String(), "1E400", pluralrules.Many},
		{decimal.BigInt(next), next.String(), "1E400", pluralrules.One},
	} {
		for _, value := range decimalRoundTrips(t, tc.value) {
			if got := value.String(); got != tc.text {
				t.Errorf("String() = %q, want %q", got, tc.text)
			}
			if got, err := rules.SelectRange(value, value); err != nil || got != tc.want {
				t.Errorf("SelectRange(%v, %v) = %v, %v, want %v", value, value, got, err, tc.want)
			}
			if got := standard.Format(value); got != tc.text {
				t.Errorf("Format() = %q, want %s", got, tc.text)
			}
			if got := scientific.Format(value); got != tc.scientific {
				t.Errorf("scientific Format(%v) = %q, want %q", value, got, tc.scientific)
			}
			if got := rules.Select(value); got != tc.want {
				t.Errorf("Select(%s) = %s, want %s", value, got, tc.want)
			}
		}
	}
}

func TestDecimalNegativeHalfTrunc(t *testing.T) {
	t.Parallel()
	nf := mustNumberFormat(t, numberformat.Options{MaximumFractionDigits: new(0), RoundingMode: numberformat.HalfTruncRoundingMode})
	pr := mustPluralRules(t, pluralrules.Options{MaximumFractionDigits: new(0), RoundingMode: pluralrules.HalfTruncRoundingMode})
	for _, tc := range []struct {
		input, text string
		category    pluralrules.Category
	}{
		{"-1.5000000000000000000000001", "-2", pluralrules.Other},
		{"-1.5", "-1", pluralrules.One},
		{"-1.4999999999999999999999999", "-1", pluralrules.One},
		{"-0.5", "-0", pluralrules.Other},
	} {
		v, err := decimal.Parse(tc.input)
		if err != nil {
			t.Fatal(err)
		}
		if got, category := nf.Format(v), pr.Select(v); got != tc.text || category != tc.category {
			t.Errorf("%s: got %q and %s, want %q and %s", tc.input, got, category, tc.text, tc.category)
		}
	}
}

func TestDecimalSubnormalRoundTrip(t *testing.T) {
	t.Parallel()
	f := mustNumberFormat(t, numberformat.Options{Notation: numberformat.ScientificNotation, MaximumSignificantDigits: 17})
	for _, tc := range []struct {
		x    float64
		want string
	}{
		{math.SmallestNonzeroFloat64, "5E-324"},
		{-math.SmallestNonzeroFloat64, "-5E-324"},
		{math.Float64frombits(1<<52 - 1), "2.225073858507201E-308"},
		{math.Float64frombits(1 << 52), "2.2250738585072014E-308"},
	} {
		if got := f.FormatFloat(tc.x); got != tc.want {
			t.Errorf("FormatFloat(%v) = %q, want %q", tc.x, got, tc.want)
		}
		for _, v := range decimalRoundTrips(t, decimal.Float(tc.x)) {
			if got := f.Format(v); got != tc.want {
				t.Errorf("round trip of %v = %q, want %q", tc.x, got, tc.want)
			}
		}
	}
}
