package numberformat

import (
	"errors"
	"math"
	"math/big"
	"reflect"
	"strings"
	"sync"
	"testing"

	intl "github.com/agentable/go-intl"
	pubdecimal "github.com/agentable/go-intl/decimal"

	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
	"github.com/agentable/go-intl/internal/decimal"
	"github.com/agentable/go-intl/internal/testcontract"
)

func mustNumberSymbolsForLocale(t *testing.T, tag string) cldrnumber.NumberSymbols {
	t.Helper()

	loc := mustNumberLocale(t, tag)
	return loc.NumberSymbols("")
}

func mustNumberLocale(t *testing.T, tag string) cldrnumber.Locale {
	t.Helper()

	loc, ok := cldrnumber.ResolveLocale(tag)
	if !ok {
		t.Fatalf("cldrnumber.ResolveLocale(%q) = false", tag)
	}
	return loc
}

func TestNumberFormatFormat(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.Format(pubdecimal.Float(1234.5)); got != "1,234.5" {
		t.Fatalf("Format(1234.5) = %q, want 1,234.5", got)
	}
}

func TestNumberFormatFormatEqualsFormatToPartsJoin(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		locale string
		opts   Options
		value  float64
	}{
		{name: "decimal", locale: "en", opts: Options{}, value: 1234.5},
		{name: "german grouping", locale: "de-DE", opts: Options{}, value: 1234.5},
		{name: "non latin digits", locale: "en", opts: Options{NumberingSystem: "arab"}, value: 1234.5},
		{name: "localized carry", locale: "en", opts: Options{NumberingSystem: "hanidec", SignDisplay: AlwaysSignDisplay}, value: 999.9999},
		{name: "percent", locale: "en", opts: Options{Style: PercentStyle}, value: 0.5},
		{name: "currency", locale: "en", opts: Options{Style: CurrencyStyle, Currency: "USD"}, value: 1234.5},
		{name: "currency accounting", locale: "en-US", opts: Options{Style: CurrencyStyle, Currency: "USD", CurrencySign: AccountingCurrencySign}, value: -12},
		{name: "currency name", locale: "en-US", opts: Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayName}, value: 1},
		{name: "currency name accounting", locale: "en-US", opts: Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayName, CurrencySign: AccountingCurrencySign}, value: -12},
		{name: "unit", locale: "en", opts: Options{Style: UnitStyle, Unit: "meter"}, value: 2},
		{name: "scientific", locale: "en", opts: Options{Notation: ScientificNotation, MaximumFractionDigits: new(2)}, value: 0.0123},
		{name: "localized negative exponent", locale: "en", opts: Options{Notation: ScientificNotation, NumberingSystem: "mathbold"}, value: 0.0123},
		{name: "engineering", locale: "en", opts: Options{Notation: EngineeringNotation, MaximumFractionDigits: new(2)}, value: 12345},
		{name: "compact", locale: "en", opts: Options{Notation: CompactNotation, MaximumFractionDigits: new(1)}, value: 1500},
		{name: "compact long", locale: "en", opts: Options{Notation: CompactNotation, CompactDisplay: LongCompactDisplay, MaximumFractionDigits: new(1)}, value: 1500},
		{name: "negative zero auto", locale: "en", opts: Options{}, value: math.Copysign(0, -1)},
		{name: "negative zero always", locale: "en", opts: Options{SignDisplay: AlwaysSignDisplay}, value: math.Copysign(0, -1)},
		{name: "negative zero except zero", locale: "en", opts: Options{SignDisplay: ExceptZeroSignDisplay}, value: math.Copysign(0, -1)},
		{name: "negative zero negative", locale: "en", opts: Options{SignDisplay: NegativeSignDisplay}, value: math.Copysign(0, -1)},
		{name: "negative zero never", locale: "en", opts: Options{SignDisplay: NeverSignDisplay}, value: math.Copysign(0, -1)},
		{name: "positive always", locale: "en", opts: Options{SignDisplay: AlwaysSignDisplay}, value: 42},
		{name: "positive except zero", locale: "en", opts: Options{SignDisplay: ExceptZeroSignDisplay}, value: 42},
		{name: "positive infinity", locale: "en", opts: Options{}, value: math.Inf(1)},
		{name: "positive infinity always", locale: "en", opts: Options{SignDisplay: AlwaysSignDisplay}, value: math.Inf(1)},
		{name: "compact rounding boundary", locale: "en", opts: Options{Notation: CompactNotation, MaximumFractionDigits: new(0)}, value: 999500},
		{name: "nan", locale: "en", opts: Options{}, value: math.NaN()},
		{name: "negative infinity unit", locale: "en", opts: Options{Style: UnitStyle, Unit: "meter"}, value: math.Inf(-1)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := New(tc.locale, tc.opts)
			if err != nil {
				t.Fatalf("New(%s) error = %v", tc.name, err)
			}
			value := pubdecimal.Float(tc.value)
			want := joinNumberParts(format.FormatToParts(value))
			if got := format.Format(value); got != want {
				t.Fatalf("Format(%v) = %q, want joined FormatToParts %q", tc.value, got, want)
			}
			dst := append(make([]byte, 0, 128), "n="...)
			if got := string(format.AppendFormat(dst, value)); got != "n="+want {
				t.Fatalf("AppendFormat(%v) = %q, want %q", tc.value, got, "n="+want)
			}
		})
	}
}

func joinNumberParts(parts []Part) string {
	size := 0
	for _, part := range parts {
		size += len(part.Value)
	}
	var b strings.Builder
	b.Grow(size)
	for _, part := range parts {
		b.WriteString(part.Value)
	}
	return b.String()
}

func TestNumberFormatFractionDigitOptions(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{MinimumFractionDigits: new(2), MaximumFractionDigits: new(2)})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.Format(pubdecimal.Float(1.234)); got != "1.23" {
		t.Fatalf("Format(1.234) = %q, want 1.23", got)
	}
	if got := format.Format(pubdecimal.Float(1)); got != "1.00" {
		t.Fatalf("Format(1) = %q, want 1.00", got)
	}
}

func TestNumberFormatMinimumFractionDigitsOnly(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{MinimumFractionDigits: new(3)})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.Format(pubdecimal.Int(1)); got != "1.000" {
		t.Fatalf("Format(1) = %q, want 1.000", got)
	}
}

func TestNumberFormatUseGroupingFalse(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{UseGrouping: UseGroupingFalse})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.Format(pubdecimal.Float(1234.5)); got != "1234.5" {
		t.Fatalf("Format(1234.5) = %q, want 1234.5", got)
	}
}

func TestNumberFormatUseGroupingMin2(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{UseGrouping: UseGroupingMin2})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		value pubdecimal.Value
		want  string
	}{
		{value: pubdecimal.Float(9999), want: "9999"},
		{value: pubdecimal.Float(10000), want: "10,000"},
		{value: pubdecimal.Float(1000000), want: "1,000,000"},
	}
	for _, tc := range tests {
		if got := format.Format(tc.value); got != tc.want {
			t.Fatalf("Format() = %q, want %q", got, tc.want)
		}
	}
}

func TestNumberFormatCLDRPrimarySecondaryGrouping(t *testing.T) {
	t.Parallel()

	format, err := New("hi", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.Format(pubdecimal.Int(123456789)); got != "12,34,56,789" {
		t.Fatalf("Format(123456789) = %q, want Indian grouping", got)
	}
	value, err := pubdecimal.Parse("123456.456")
	if err != nil {
		t.Fatal(err)
	}
	parts := format.FormatToParts(value)
	wantParts := []Part{
		{Type: PartInteger, Value: "1"},
		{Type: PartGroup, Value: ","},
		{Type: PartInteger, Value: "23"},
		{Type: PartGroup, Value: ","},
		{Type: PartInteger, Value: "456"},
		{Type: PartDecimal, Value: "."},
		{Type: PartFraction, Value: "456"},
	}
	if !reflect.DeepEqual(parts, wantParts) {
		t.Fatalf("FormatToParts(123456.456) = %#v, want %#v", parts, wantParts)
	}

	currency, err := New("hi", Options{Style: CurrencyStyle, Currency: "USD"})
	if err != nil {
		t.Fatal(err)
	}
	if got := currency.Format(pubdecimal.Int(123456)); got != "$1,23,456.00" {
		t.Fatalf("Currency Format(123456) = %q, want Indian currency grouping", got)
	}
}

func TestNumberFormatPublicIntegerBridges(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{UseGrouping: UseGroupingFalse})
	if err != nil {
		t.Fatal(err)
	}
	maxUint64 := ^uint64(0)

	tests := []struct {
		name   string
		format func() string
		want   string
	}{
		{name: "int", format: func() string { return format.Format(pubdecimal.Int(int64(-12))) }, want: "-12"},
		{name: "int64", format: func() string { return format.Format(pubdecimal.Int(-12)) }, want: "-12"},
		{name: "uint", format: func() string { return format.Format(pubdecimal.Uint(uint64(12))) }, want: "12"},
		{name: "uint64 max", format: func() string { return format.Format(pubdecimal.Uint(maxUint64)) }, want: "18446744073709551615"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.format(); got != tc.want {
				t.Fatalf("%s format = %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestNumberFormatDecimalInputUsesMathematicalValue(t *testing.T) {
	t.Parallel()

	defaultFormat, err := New("en", Options{UseGrouping: UseGroupingFalse})
	if err != nil {
		t.Fatal(err)
	}
	fixedFormat, err := New("en", Options{
		UseGrouping:           UseGroupingFalse,
		MinimumFractionDigits: new(2),
		MaximumFractionDigits: new(2),
	})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		input       string
		wantDefault string
		wantFixed   string
	}{
		{input: "1", wantDefault: "1", wantFixed: "1.00"},
		{input: "1.0", wantDefault: "1", wantFixed: "1.00"},
		{input: "1.00", wantDefault: "1", wantFixed: "1.00"},
		{input: "1.50", wantDefault: "1.5", wantFixed: "1.50"},
		{input: "-0.00", wantDefault: "-0", wantFixed: "-0.00"},
	}
	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			t.Parallel()
			value, err := pubdecimal.Parse(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if got := defaultFormat.Format(value); got != tc.wantDefault {
				t.Errorf("default Format(pubdecimal.Parse(%q)) = %q, want %q", tc.input, got, tc.wantDefault)
			}
			if got := fixedFormat.Format(value); got != tc.wantFixed {
				t.Errorf("fixed Format(pubdecimal.Parse(%q)) = %q, want %q", tc.input, got, tc.wantFixed)
			}
		})
	}
}

func TestNumberFormatPublicIntegerBridgesPreserveExactGroupedValues(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		format func() string
		want   string
	}{
		{name: "int64 min", format: func() string { return format.Format(pubdecimal.Int(math.MinInt64)) }, want: "-9,223,372,036,854,775,808"},
		{name: "uint64 max", format: func() string { return format.Format(pubdecimal.Uint(^uint64(0))) }, want: "18,446,744,073,709,551,615"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.format(); got != tc.want {
				t.Fatalf("%s format = %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestNumberFormatPublicToPartsBridges(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{UseGrouping: UseGroupingFalse})
	if err != nil {
		t.Fatal(err)
	}

	intParts := format.FormatToParts(pubdecimal.Int(int64(-12)))
	if len(intParts) != 2 || intParts[0].Type != PartMinusSign || intParts[1].Type != PartInteger || intParts[1].Value != "12" {
		t.Fatalf("FormatToParts(-12) = %#v, want minus sign and integer 12", intParts)
	}

	uintParts := format.FormatToParts(pubdecimal.Uint(uint64(12)))
	if len(uintParts) != 1 || uintParts[0].Type != PartInteger || uintParts[0].Value != "12" {
		t.Fatalf("FormatToParts(12) = %#v, want integer 12", uintParts)
	}

	maxUintParts := format.FormatToParts(pubdecimal.Uint(^uint64(0)))
	if len(maxUintParts) != 1 || maxUintParts[0].Type != PartInteger || maxUintParts[0].Value != "18446744073709551615" {
		t.Fatalf("FormatToParts(max) = %#v, want exact uint64 integer", maxUintParts)
	}

	floatParts := format.FormatToParts(pubdecimal.Float(1.5))
	if len(floatParts) != 3 || floatParts[0].Value != "1" || floatParts[1].Type != PartDecimal || floatParts[2].Value != "5" {
		t.Fatalf("FormatToParts(1.5) = %#v, want integer/decimal/fraction", floatParts)
	}
}

func TestNumberFormatToPartsLocalizesDigitsWithoutMutatingSource(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{NumberingSystem: "arab"})
	if err != nil {
		t.Fatal(err)
	}
	parts := format.FormatToParts(pubdecimal.Int(1234))
	if len(parts) != 3 || parts[0].Value != "١" || parts[1].Type != PartGroup || parts[2].Value != "٢٣٤" {
		t.Fatalf("FormatToParts(1234) = %#v, want Arabic-Indic grouped integer parts", parts)
	}
	parts[0].Value = "mutated"
	next := format.FormatToParts(pubdecimal.Int(1234))
	if next[0].Value != "١" {
		t.Fatalf("FormatToParts reused mutable backing data, got %#v", next)
	}
}

func TestNumberFormatLocalizedGroups(t *testing.T) {
	t.Parallel()

	// Exercise every digit across group boundaries and a final fraction.
	const repeats = 5
	value, err := pubdecimal.Parse(strings.Repeat("102345678912", repeats) + ".34")
	if err != nil {
		t.Fatal(err)
	}
	for _, system := range SupportedNumberingSystems() {
		f, err := New("en", Options{NumberingSystem: system})
		if err != nil {
			t.Fatal(err)
		}
		groups := [...]string{f.FormatInt(102), f.FormatInt(345), f.FormatInt(678), f.FormatInt(912)}
		count := repeats * len(groups)
		parts := f.FormatToParts(value)
		if len(parts) != 2*count+1 || parts[2*count].Value != f.FormatInt(34) {
			t.Fatalf("%s: expected %d groups and a fraction, got %v", system, count, parts)
		}
		for i := range count {
			if got, want := parts[2*i].Value, groups[i%len(groups)]; got != want {
				t.Fatalf("%s group %d = %q, want %q", system, i, got, want)
			}
		}
		want := "n=" + joinNumberParts(parts)
		dst := append(make([]byte, 0, len(want)), "n="...)
		if got := string(f.AppendFormat(dst, value)); got != want {
			t.Fatalf("%s AppendFormat = %q, want %q", system, got, want)
		}
	}
}

func TestNumberFormatFormatToPartsDecimal(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := []Part{
		{Type: PartInteger, Value: "1"},
		{Type: PartGroup, Value: ","},
		{Type: PartInteger, Value: "234"},
		{Type: PartDecimal, Value: "."},
		{Type: PartFraction, Value: "5"},
	}
	if got := format.FormatToParts(pubdecimal.Float(1234.5)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts(1234.5) = %#v, want %#v", got, want)
	}
}

func TestNumberFormatFormatToPartsNegative(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := []Part{
		{Type: PartMinusSign, Value: "-"},
		{Type: PartInteger, Value: "5"},
	}
	if got := format.FormatToParts(pubdecimal.Float(-5)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts(-5) = %#v, want %#v", got, want)
	}
}

func TestNumberFormatFormatInvalidValue(t *testing.T) {
	t.Parallel()

	if _, err := pubdecimal.Parse("not a number"); !errors.Is(err, intl.ErrInvalidValue) || !errors.Is(err, decimal.ErrInvalidDecimal) {
		t.Fatalf("pubdecimal.Parse() error = %v, want intl.ErrInvalidValue and ErrInvalidDecimal", err)
	} else {
		testcontract.AssertIntlError(t, err, intl.InvalidValue, "decimal", "value", "not a number", "")
		testcontract.AssertErrorExpected(t, err, "an Intl numeric string (decimal, binary, octal, hexadecimal, or Infinity), or NaN")
	}
}

func TestNumberFormatSignDisplayAlways(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{SignDisplay: AlwaysSignDisplay})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.Format(pubdecimal.Float(5)); got != "+5" {
		t.Fatalf("Format(5) = %q, want +5", got)
	}
	want := []Part{{Type: PartPlusSign, Value: "+"}, {Type: PartInteger, Value: "5"}}
	if got := format.FormatToParts(pubdecimal.Float(5)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts(5) = %#v, want %#v", got, want)
	}
}

func TestNumberFormatSignDisplayModes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		mode  string
		value pubdecimal.Value
		want  string
	}{
		{name: "always zero", mode: "always", value: pubdecimal.Float(0), want: "+0"},
		{name: "always negative zero", mode: "always", value: pubdecimal.Float(math.Copysign(0, -1)), want: "-0"},
		{name: "except zero positive", mode: "exceptZero", value: pubdecimal.Float(5), want: "+5"},
		{name: "except zero zero", mode: "exceptZero", value: pubdecimal.Float(0), want: "0"},
		{name: "except zero negative zero", mode: "exceptZero", value: pubdecimal.Float(math.Copysign(0, -1)), want: "0"},
		{name: "negative positive", mode: "negative", value: pubdecimal.Float(5), want: "5"},
		{name: "negative negative", mode: "negative", value: pubdecimal.Float(-5), want: "-5"},
		{name: "negative negative zero", mode: "negative", value: pubdecimal.Float(math.Copysign(0, -1)), want: "0"},
		{name: "never negative", mode: "never", value: pubdecimal.Float(-5), want: "5"},
		{name: "never negative zero", mode: "never", value: pubdecimal.Float(math.Copysign(0, -1)), want: "0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := New("en", Options{SignDisplay: SignDisplay(tc.mode)})
			if err != nil {
				t.Fatal(err)
			}
			if got := format.Format(tc.value); got != tc.want {
				t.Fatalf("Format() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNumberFormatRoundedNegativeZeroSignDisplayAndParts(t *testing.T) {
	t.Parallel()

	auto, err := New("en", Options{MaximumFractionDigits: new(0)})
	if err != nil {
		t.Fatal(err)
	}
	if got := auto.Format(pubdecimal.Float(-0.1)); got != "-0" {
		t.Fatalf("Format(-0.1) = %q, want -0", got)
	}
	wantParts := []Part{{Type: PartMinusSign, Value: "-"}, {Type: PartInteger, Value: "0"}}
	if got := auto.FormatToParts(pubdecimal.Float(-0.1)); !reflect.DeepEqual(got, wantParts) {
		t.Fatalf("FormatToParts(-0.1) = %#v, want %#v", got, wantParts)
	}

	negative, err := New("en", Options{
		MaximumFractionDigits: new(0),
		SignDisplay:           NegativeSignDisplay,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := negative.Format(pubdecimal.Float(-0.1)); got != "0" {
		t.Fatalf("negative signDisplay Format(-0.1) = %q, want 0", got)
	}
}

func TestNumberFormatFormatInfinity(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.Format(pubdecimal.Float(math.Inf(1))); got != "∞" {
		t.Fatalf("Format(+Inf) = %q, want ∞", got)
	}
	if got := format.Format(pubdecimal.Float(math.Inf(-1))); got != "-∞" {
		t.Fatalf("Format(-Inf) = %q, want -∞", got)
	}
	want := []Part{{Type: PartMinusSign, Value: "-"}, {Type: PartInfinity, Value: "∞"}}
	if got := format.FormatToParts(pubdecimal.Float(math.Inf(-1))); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts(-Inf) = %#v, want %#v", got, want)
	}
}

func TestNumberFormatSignDisplaySpecialValues(t *testing.T) {
	t.Parallel()

	always, err := New("en", Options{SignDisplay: AlwaysSignDisplay})
	if err != nil {
		t.Fatal(err)
	}
	if got := always.Format(pubdecimal.Float(math.NaN())); got != "+NaN" {
		t.Fatalf("always Format(NaN) = %q, want +NaN", got)
	}
	if got := always.Format(pubdecimal.Float(math.Inf(1))); got != "+∞" {
		t.Fatalf("always Format(+Inf) = %q, want +∞", got)
	}

	never, err := New("en", Options{SignDisplay: NeverSignDisplay})
	if err != nil {
		t.Fatal(err)
	}
	if got := never.Format(pubdecimal.Float(math.Inf(-1))); got != "∞" {
		t.Fatalf("never Format(-Inf) = %q, want ∞", got)
	}
}

func TestNumberFormatSignDisplayNotation(t *testing.T) {
	t.Parallel()

	scientific, err := New("en", Options{Notation: ScientificNotation, SignDisplay: AlwaysSignDisplay, MaximumFractionDigits: new(1)})
	if err != nil {
		t.Fatal(err)
	}
	if got := scientific.Format(pubdecimal.Float(1200)); got != "+1.2E3" {
		t.Fatalf("scientific Format(1200) = %q, want +1.2E3", got)
	}

	compact, err := New("en", Options{Notation: CompactNotation, SignDisplay: NeverSignDisplay, MaximumFractionDigits: new(1)})
	if err != nil {
		t.Fatal(err)
	}
	if got := compact.Format(pubdecimal.Float(-1500)); got != "1.5K" {
		t.Fatalf("compact Format(-1500) = %q, want 1.5K", got)
	}
}

func TestNumberFormatFormatPercent(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{Style: PercentStyle})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.Format(pubdecimal.Float(0.123)); got != "12%" {
		t.Fatalf("Format(0.123) = %q, want 12%%", got)
	}
	want := []Part{{Type: PartInteger, Value: "12"}, {Type: PartPercentSign, Value: "%"}}
	if got := format.FormatToParts(pubdecimal.Float(0.123)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts(0.123) = %#v, want %#v", got, want)
	}
}

func TestNumberFormatPercentPreservesDecimalMagnitude(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{Style: PercentStyle, UseGrouping: UseGroupingFalse})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := format.Format(mustDecimalValue(t, "9007199254740993")), "900719925474099300%"; got != want {
		t.Fatalf("Format(large percent) = %q, want %q", got, want)
	}
}

func TestNumberFormatPercentPreservesArbitraryPrecisionBigInt(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{Style: PercentStyle, UseGrouping: UseGroupingFalse})
	if err != nil {
		t.Fatal(err)
	}
	inputText := "1" + strings.Repeat("0", 99) + "5"
	input, ok := new(big.Int).SetString(inputText, 10)
	if !ok {
		t.Fatalf("SetString(%q) failed", inputText)
	}
	if got, want := format.Format(pubdecimal.BigInt(input)), inputText+"00%"; got != want {
		t.Fatalf("Format(%s) = %q, want %q", inputText, got, want)
	}
}

func TestNumberFormatScientificPreservesDecimalMagnitude(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{Notation: ScientificNotation, MaximumSignificantDigits: 16, UseGrouping: UseGroupingFalse})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := format.Format(mustDecimalValue(t, "9007199254740993")), "9.007199254740993E15"; got != want {
		t.Fatalf("Format(large scientific) = %q, want %q", got, want)
	}
}

func TestNumberFormatFormatCurrencyUSD(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{Style: CurrencyStyle, Currency: "USD"})
	if err != nil {
		t.Fatal(err)
	}
	resolved := format.ResolvedOptions()
	if resolved.MinimumFractionDigits == nil || resolved.MaximumFractionDigits == nil ||
		*resolved.MinimumFractionDigits != 2 || *resolved.MaximumFractionDigits != 2 {
		t.Fatalf("currency fraction digits = %v/%v, want 2/2", resolved.MinimumFractionDigits, resolved.MaximumFractionDigits)
	}
	if got := format.Format(pubdecimal.Float(1234.5)); got != "$1,234.50" {
		t.Fatalf("Format(1234.5) = %q, want $1,234.50", got)
	}
	want := []Part{{Type: PartCurrency, Value: "$"}, {Type: PartInteger, Value: "1"}, {Type: PartGroup, Value: ","}, {Type: PartInteger, Value: "234"}, {Type: PartDecimal, Value: "."}, {Type: PartFraction, Value: "50"}}
	if got := format.FormatToParts(pubdecimal.Float(1234.5)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts(1234.5) = %#v, want %#v", got, want)
	}
}

func TestNumberingSystemPatterns(t *testing.T) {
	t.Parallel()
	usd := Options{Style: CurrencyStyle, Currency: "USD"}
	accounting := Options{Style: CurrencyStyle, Currency: "USD", CurrencySign: AccountingCurrencySign}
	percent := Options{Style: PercentStyle}
	for _, tc := range []struct {
		tag, system string
		opts        Options
		value       int64
		want        []Part
	}{
		{"en", "arab", usd, 1, []Part{
			{PartInteger, "١"}, {PartDecimal, "٫"}, {PartFraction, "٠٠"},
			{PartLiteral, "\u00a0"}, {PartCurrency, "$"},
		}},
		{"en", "arab", accounting, -1, []Part{
			{PartLiteral, "\u061c"}, {PartMinusSign, "-"}, {PartInteger, "١"},
			{PartDecimal, "٫"}, {PartFraction, "٠٠"}, {PartLiteral, "\u00a0"},
			{PartCurrency, "$"},
		}},
		{"tr", "arab", percent, 1, []Part{
			{PartInteger, "١٠٠"}, {PartPercentSign, "٪"}, {PartLiteral, "\u061c"},
		}},
		{"ar-EG", "deva", accounting, -1234, []Part{
			{PartLiteral, "(\u061c"}, {PartInteger, "१"}, {PartGroup, ","},
			{PartInteger, "२३४"}, {PartDecimal, "."}, {PartFraction, "००"},
			{PartLiteral, "\u00a0"}, {PartCurrency, "US$"}, {PartLiteral, ")"},
		}},
		{"bn", "deva", percent, -1234, []Part{
			{PartMinusSign, "-"}, {PartInteger, "१"}, {PartGroup, ","},
			{PartInteger, "२३"}, {PartGroup, ","}, {PartInteger, "४००"},
			{PartPercentSign, "%"},
		}},
		{"ar-EG", "arab", usd, 1, []Part{
			{PartLiteral, "\u200f"}, {PartInteger, "١"}, {PartDecimal, "٫"},
			{PartFraction, "٠٠"}, {PartLiteral, "\u00a0"}, {PartCurrency, "US$"},
		}},
		{"gu", "gujr", percent, 1234, []Part{
			{PartInteger, "૧૨૩"}, {PartGroup, ","}, {PartInteger, "૪૦૦"},
			{PartPercentSign, "%"},
		}},
	} {
		for _, tag := range []string{tc.tag, tc.tag + "-u-nu-" + tc.system} {
			opts := tc.opts
			if tag == tc.tag {
				opts.NumberingSystem = tc.system
			}
			f, err := New(tag, opts)
			if err != nil {
				t.Fatal(err)
			}
			if got := f.ResolvedOptions().NumberingSystem; got != tc.system {
				t.Errorf("%s numberingSystem = %s, want %s", tag, got, tc.system)
			}
			v, want := pubdecimal.Int(tc.value), partsText(tc.want)
			if got := f.FormatInt(tc.value); got != want {
				t.Errorf("%s FormatInt = %q, want %q", tag, got, want)
			}
			if got := string(f.AppendFormat([]byte("n="), v)); got != "n="+want {
				t.Errorf("%s AppendFormat = %q, want %q", tag, got, "n="+want)
			}
			if got := f.FormatToParts(v); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("%s FormatToParts = %#v, want %#v", tag, got, tc.want)
			}
		}
	}
}

// CLDR currency-specific rows override locale-wide placement and separators.
func TestNumberFormatCurrencyOverrides(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		locale, code, want, group, decimal, rangeText string
	}{
		{"it", "ITL", "ITL\u00a012.345,67", ".", ",", "ITL\u00a012,00-13,00"},
		{"pt-PT", "PTE", "12,345$67\u00a0PTE", ",", "$", "12$00 - 13$00\u00a0PTE"},
		{"et", "EEK", "12\u00a0345.67\u00a0EEK", "\u00a0", ".", "12.00‒13.00\u00a0EEK"},
	} {
		t.Run(tc.locale+"/"+tc.code, func(t *testing.T) {
			t.Parallel()
			format, err := New(tc.locale, Options{
				Style: CurrencyStyle, Currency: tc.code,
				CurrencyDisplay:       CurrencyDisplayCode,
				MinimumFractionDigits: new(2), MaximumFractionDigits: new(2),
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := format.Format(pubdecimal.Float(12345.67)); got != tc.want {
				t.Fatalf("Format() = %q, want %q", got, tc.want)
			}
			wantParts := []Part{{Type: PartInteger, Value: "12"}, {Type: PartGroup, Value: tc.group}, {Type: PartInteger, Value: "345"}, {Type: PartDecimal, Value: tc.decimal}, {Type: PartFraction, Value: "67"}}
			if tc.code == "ITL" {
				wantParts = append([]Part{{Type: PartCurrency, Value: tc.code}, {Type: PartLiteral, Value: "\u00a0"}}, wantParts...)
			} else {
				wantParts = append(wantParts, Part{Type: PartLiteral, Value: "\u00a0"}, Part{Type: PartCurrency, Value: tc.code})
			}
			if got := format.FormatToParts(pubdecimal.Float(12345.67)); !reflect.DeepEqual(got, wantParts) {
				t.Fatalf("FormatToParts() = %#v, want %#v", got, wantParts)
			}
			if got, err := format.FormatRange(pubdecimal.Int(12), pubdecimal.Int(13)); err != nil || got != tc.rangeText {
				t.Fatalf("FormatRange() = %q, %v, want %q", got, err, tc.rangeText)
			}
			parts, err := format.FormatRangeToParts(pubdecimal.Int(12), pubdecimal.Int(13))
			if err != nil {
				t.Fatal(err)
			}
			for _, part := range parts {
				if part.Type == PartCurrency && (part.Value != tc.code || part.Source != intl.Shared) {
					t.Errorf("currency range part = %+v, want shared %s", part, tc.code)
				}
			}
		})
	}
}

func TestNumberFormatFormatCurrencyJPY(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{Style: CurrencyStyle, Currency: "JPY"})
	if err != nil {
		t.Fatal(err)
	}
	resolved := format.ResolvedOptions()
	if resolved.MinimumFractionDigits == nil || resolved.MaximumFractionDigits == nil ||
		*resolved.MinimumFractionDigits != 0 || *resolved.MaximumFractionDigits != 0 {
		t.Fatalf("currency fraction digits = %v/%v, want 0/0", resolved.MinimumFractionDigits, resolved.MaximumFractionDigits)
	}
	if got := format.Format(pubdecimal.Float(1234.5)); got != "¥1,235" {
		t.Fatalf("Format(1234.5) = %q, want ¥1,235", got)
	}
}

func TestNumberFormatCurrencyOverrideAccounting(t *testing.T) {
	t.Parallel()
	format, err := New("pt-PT", Options{
		Style: CurrencyStyle, Currency: "PTE",
		CurrencyDisplay: CurrencyDisplayCode, CurrencySign: AccountingCurrencySign,
		MinimumFractionDigits: new(2), MaximumFractionDigits: new(2),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := format.Format(pubdecimal.Float(-12345.67)), "-12,345$67\u00a0PTE"; got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
}

func TestNumberFormatCurrencyOverrideValues(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		locale, code, display, system, want string
		value                               float64
		digits                              *int
	}{
		{"it", "ITL", "code", "latn", "ITL\u00a00,00", 0, new(2)},
		{"it", "ITL", "code", "latn", "ITL\u00a012.346", 12345.67, nil},
		{"pt-PT", "PTE", "code", "latn", "0$00\u00a0PTE", 0, new(2)},
		{"et", "EEK", "symbol", "latn", "−12\u00a0345.67\u00a0kr", -12345.67, new(2)},
		{"pt-PT", "PTE", "code", "arab", "١٢,٣٤٥$٦٧\u00a0PTE", 12345.67, new(2)},
		{"ca", "ESP", "narrowSymbol", "latn", "₧\u00a012.345,67", 12345.67, new(2)},
	} {
		t.Run(tc.locale+"/"+tc.code+"/"+tc.system, func(t *testing.T) {
			t.Parallel()
			format, err := New(tc.locale, Options{
				Style: CurrencyStyle, Currency: tc.code,
				CurrencyDisplay: CurrencyDisplay(tc.display), NumberingSystem: tc.system,
				MinimumFractionDigits: tc.digits, MaximumFractionDigits: tc.digits,
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := format.Format(pubdecimal.Float(tc.value)); got != tc.want {
				t.Fatalf("Format() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNumberFormatFormatCurrencyCode(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayCode})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.Format(pubdecimal.Float(12)); got != "USD\u00a012.00" {
		t.Fatalf("Format(12) = %q, want USD\u00a012.00", got)
	}
	want := []Part{{Type: PartCurrency, Value: "USD"}, {Type: PartLiteral, Value: "\u00a0"}, {Type: PartInteger, Value: "12"}, {Type: PartDecimal, Value: "."}, {Type: PartFraction, Value: "00"}}
	if got := format.FormatToParts(pubdecimal.Float(12)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts(12) = %#v, want %#v", got, want)
	}
}

func TestNumberFormatCurrencySignPlacement(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		opts  Options
		value pubdecimal.Value
		want  string
	}{
		{name: "standard negative", opts: Options{Style: CurrencyStyle, Currency: "USD"}, value: pubdecimal.Float(-12), want: "-$12.00"},
		{name: "standard positive sign", opts: Options{Style: CurrencyStyle, Currency: "USD", SignDisplay: AlwaysSignDisplay}, value: pubdecimal.Float(12), want: "+$12.00"},
		{name: "accounting negative", opts: Options{Style: CurrencyStyle, Currency: "USD", CurrencySign: AccountingCurrencySign}, value: pubdecimal.Float(-12), want: "($12.00)"},
		{name: "accounting hidden sign", opts: Options{Style: CurrencyStyle, Currency: "USD", CurrencySign: AccountingCurrencySign, SignDisplay: NeverSignDisplay}, value: pubdecimal.Float(-12), want: "$12.00"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := New("en-US", tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			if got := format.Format(tc.value); got != tc.want {
				t.Fatalf("Format() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNumberFormatCurrencyAccountingParts(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{Style: CurrencyStyle, Currency: "USD", CurrencySign: AccountingCurrencySign})
	if err != nil {
		t.Fatal(err)
	}
	want := []Part{
		{Type: PartLiteral, Value: "("},
		{Type: PartCurrency, Value: "$"},
		{Type: PartInteger, Value: "12"},
		{Type: PartDecimal, Value: "."},
		{Type: PartFraction, Value: "00"},
		{Type: PartLiteral, Value: ")"},
	}
	if got := format.FormatToParts(pubdecimal.Float(-12)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts(-12) = %#v, want %#v", got, want)
	}
}

func TestNumberFormatFormatCurrencyName(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayName})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.Format(pubdecimal.Float(12)); got != "12.00 US dollars" {
		t.Fatalf("Format(12) = %q, want 12.00 US dollars", got)
	}
	want := []Part{{Type: PartInteger, Value: "12"}, {Type: PartDecimal, Value: "."}, {Type: PartFraction, Value: "00"}, {Type: PartLiteral, Value: " "}, {Type: PartCurrency, Value: "US dollars"}}
	if got := format.FormatToParts(pubdecimal.Float(12)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts(12) = %#v, want %#v", got, want)
	}
}

func TestNumberFormatFormatCurrencyNamePlural(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayName})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.Format(pubdecimal.Float(1)); got != "1.00 US dollars" {
		t.Fatalf("Format(1) = %q, want 1.00 US dollars", got)
	}
	if got := format.Format(pubdecimal.Float(2)); got != "2.00 US dollars" {
		t.Fatalf("Format(2) = %q, want 2.00 US dollars", got)
	}
}

func TestNumberFormatCurrencyDisplayNameUsesRoundedPlural(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{
		Style:                 CurrencyStyle,
		Currency:              "USD",
		CurrencyDisplay:       CurrencyDisplayName,
		MinimumFractionDigits: new(0), MaximumFractionDigits: new(0),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := format.Format(pubdecimal.Float(1.2)), "1 US dollar"; got != want {
		t.Fatalf("Format(1.2) = %q, want %q", got, want)
	}
}

func TestNumberFormatFormatCurrencyNarrowSymbol(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{Style: CurrencyStyle, Currency: "USD", CurrencyDisplay: CurrencyDisplayNarrowSymbol})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.Format(pubdecimal.Float(12)); got != "$12.00" {
		t.Fatalf("Format(12) = %q, want $12.00", got)
	}
	want := []Part{{Type: PartCurrency, Value: "$"}, {Type: PartInteger, Value: "12"}, {Type: PartDecimal, Value: "."}, {Type: PartFraction, Value: "00"}}
	if got := format.FormatToParts(pubdecimal.Float(12)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts(12) = %#v, want %#v", got, want)
	}
}

func TestNumberFormatFormatUnitMeter(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{Style: UnitStyle, Unit: "meter"})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.Format(pubdecimal.Float(1)); got != "1 m" {
		t.Fatalf("Format(1) = %q, want 1 m", got)
	}
	want := []Part{{Type: PartInteger, Value: "1"}, {Type: PartLiteral, Value: " "}, {Type: PartUnit, Value: "m"}}
	if got := format.FormatToParts(pubdecimal.Float(1)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts(1) = %#v, want %#v", got, want)
	}
}

func TestNumberFormatRejectsUnitStyleWithoutUnit(t *testing.T) {
	t.Parallel()

	_, err := New("en", Options{Style: UnitStyle})
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("New(unit style without unit) error = %v, want intl.ErrInvalidOption", err)
	}
	testcontract.AssertOptionError(t, err, "numberformat", intl.InvalidOption, "unit", "", "en")
	testcontract.AssertOptionExpected(t, err, `a sanctioned unit identifier when style is "unit"`)
}

func TestNumberFormatFormatScientific(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{Notation: ScientificNotation, MaximumFractionDigits: new(2)})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.Format(pubdecimal.Float(12345)); got != "1.23E4" {
		t.Fatalf("Format(12345) = %q, want 1.23E4", got)
	}
	want := []Part{{Type: PartInteger, Value: "1"}, {Type: PartDecimal, Value: "."}, {Type: PartFraction, Value: "23"}, {Type: PartExponentSeparator, Value: "E"}, {Type: PartExponentInteger, Value: "4"}}
	if got := format.FormatToParts(pubdecimal.Float(12345)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts(12345) = %#v, want %#v", got, want)
	}
}

func TestNumberFormatFormatEngineering(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{Notation: EngineeringNotation, MaximumFractionDigits: new(2)})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.Format(pubdecimal.Float(12345)); got != "12.35E3" {
		t.Fatalf("Format(12345) = %q, want 12.35E3", got)
	}
}

func TestNumberFormatFormatScientificNegativeExponent(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{Notation: ScientificNotation, MaximumFractionDigits: new(2)})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.Format(pubdecimal.Float(0.0123)); got != "1.23E-2" {
		t.Fatalf("Format(0.0123) = %q, want 1.23E-2", got)
	}
	want := []Part{{Type: PartInteger, Value: "1"}, {Type: PartDecimal, Value: "."}, {Type: PartFraction, Value: "23"}, {Type: PartExponentSeparator, Value: "E"}, {Type: PartExponentMinusSign, Value: "-"}, {Type: PartExponentInteger, Value: "2"}}
	if got := format.FormatToParts(pubdecimal.Float(0.0123)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts(0.0123) = %#v, want %#v", got, want)
	}
}

func TestNumberFormatFormatCompact(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{Notation: CompactNotation, MaximumFractionDigits: new(1)})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.Format(pubdecimal.Float(1500)); got != "1.5K" {
		t.Fatalf("Format(1500) = %q, want 1.5K", got)
	}
	want := []Part{{Type: PartInteger, Value: "1"}, {Type: PartDecimal, Value: "."}, {Type: PartFraction, Value: "5"}, {Type: PartCompact, Value: "K"}}
	if got := format.FormatToParts(pubdecimal.Float(1500)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts(1500) = %#v, want %#v", got, want)
	}
}

func TestNumberFormatFormatCompactDefaultPrecision(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{Notation: CompactNotation})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		in   int
		want string
	}{
		{in: 1500, want: "1.5K"},
		{in: 999950, want: "1M"},
		{in: 1234567, want: "1.2M"},
	}
	for _, tc := range tests {
		if got := format.Format(pubdecimal.Int(int64(tc.in))); got != tc.want {
			t.Fatalf("Format(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNumberFormatNotationCombinesWithStyle(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		opts  Options
		value float64
		want  string
	}{
		{
			name:  "compact percent",
			opts:  Options{Style: PercentStyle, Notation: CompactNotation},
			value: 12345,
			want:  "1.2M%",
		},
		{
			name:  "scientific percent",
			opts:  Options{Style: PercentStyle, Notation: ScientificNotation},
			value: 0.0123,
			want:  "1E0%",
		},
		{
			name:  "compact currency",
			opts:  Options{Style: CurrencyStyle, Currency: "USD", Notation: CompactNotation},
			value: 1234567,
			want:  "$1.2M",
		},
		{
			name:  "scientific currency",
			opts:  Options{Style: CurrencyStyle, Currency: "USD", Notation: ScientificNotation},
			value: 1234,
			want:  "$1.234E3",
		},
		{
			name:  "compact unit",
			opts:  Options{Style: UnitStyle, Unit: "meter", Notation: CompactNotation},
			value: 1234567,
			want:  "1.2M m",
		},
		{
			name:  "scientific unit",
			opts:  Options{Style: UnitStyle, Unit: "meter", Notation: ScientificNotation},
			value: 1234,
			want:  "1.234E3 m",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := New("en", tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			if got := format.Format(pubdecimal.Float(tc.value)); got != tc.want {
				t.Fatalf("Format(%v) = %q, want %q", tc.value, got, tc.want)
			}
		})
	}
}

func TestNumberFormatSpecialValuesUseStylePatterns(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		opts  Options
		value float64
		want  string
	}{
		{
			name:  "percent NaN",
			opts:  Options{Style: PercentStyle},
			value: math.NaN(),
			want:  "NaN%",
		},
		{
			name:  "scientific percent infinity",
			opts:  Options{Style: PercentStyle, Notation: ScientificNotation},
			value: math.Inf(1),
			want:  "∞%",
		},
		{
			name:  "accounting currency negative infinity",
			opts:  Options{Style: CurrencyStyle, Currency: "USD", CurrencySign: AccountingCurrencySign},
			value: math.Inf(-1),
			want:  "($∞)",
		},
		{
			name:  "unit infinity",
			opts:  Options{Style: UnitStyle, Unit: "meter"},
			value: math.Inf(1),
			want:  "∞ m",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := New("en", tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			if got := format.Format(pubdecimal.Float(tc.value)); got != tc.want {
				t.Fatalf("Format(%v) = %q, want %q", tc.value, got, tc.want)
			}
		})
	}
}

func TestNumberFormatFormatCompactLong(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{Notation: CompactNotation, CompactDisplay: LongCompactDisplay, MaximumFractionDigits: new(1)})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.Format(pubdecimal.Float(1500)); got != "1.5 thousand" {
		t.Fatalf("Format(1500) = %q, want 1.5 thousand", got)
	}
	want := []Part{{Type: PartInteger, Value: "1"}, {Type: PartDecimal, Value: "."}, {Type: PartFraction, Value: "5"}, {Type: PartLiteral, Value: " "}, {Type: PartCompact, Value: "thousand"}}
	if got := format.FormatToParts(pubdecimal.Float(1500)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts(1500) = %#v, want %#v", got, want)
	}
}

func TestNumberFormatNotationPartsRemainStyleAware(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		locale  string
		options Options
		value   pubdecimal.Value
		want    string
		parts   []Part
	}{
		{
			name:   "negative scientific percent",
			locale: "en",
			options: Options{
				Style:                 PercentStyle,
				Notation:              ScientificNotation,
				MaximumFractionDigits: new(0),
			},
			value: pubdecimal.Float(-0.0012),
			want:  "-1E-1%",
			parts: []Part{{Type: PartMinusSign, Value: "-"}, {Type: PartInteger, Value: "1"}, {Type: PartExponentSeparator, Value: "E"}, {Type: PartExponentMinusSign, Value: "-"}, {Type: PartExponentInteger, Value: "1"}, {Type: PartPercentSign, Value: "%"}},
		},
		{
			name:   "engineering currency name",
			locale: "en-US",
			options: Options{
				Style:                 CurrencyStyle,
				Currency:              "USD",
				CurrencyDisplay:       CurrencyDisplayName,
				Notation:              EngineeringNotation,
				MaximumFractionDigits: new(1),
			},
			value: pubdecimal.Int(12_345),
			want:  "12.3E3 US dollars",
			parts: []Part{{Type: PartInteger, Value: "12"}, {Type: PartDecimal, Value: "."}, {Type: PartFraction, Value: "3"}, {Type: PartExponentSeparator, Value: "E"}, {Type: PartExponentInteger, Value: "3"}, {Type: PartLiteral, Value: " "}, {Type: PartCurrency, Value: "US dollars"}},
		},
		{
			name:   "long compact unit",
			locale: "en",
			options: Options{
				Style:          UnitStyle,
				Unit:           "meter",
				UnitDisplay:    LongUnitDisplay,
				Notation:       CompactNotation,
				CompactDisplay: LongCompactDisplay,
			},
			value: pubdecimal.Int(2_000_000),
			want:  "2 million meters",
			parts: []Part{{Type: PartInteger, Value: "2"}, {Type: PartLiteral, Value: " "}, {Type: PartCompact, Value: "million"}, {Type: PartLiteral, Value: " "}, {Type: PartUnit, Value: "meters"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := New(tc.locale, tc.options)
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}
			if got := format.Format(tc.value); got != tc.want {
				t.Fatalf("Format() = %q, want %q", got, tc.want)
			}
			if got := format.FormatToParts(tc.value); !reflect.DeepEqual(got, tc.parts) {
				t.Fatalf("FormatToParts() = %#v, want %#v", got, tc.parts)
			}
		})
	}
}

func TestNumberFormatRoundingOptions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		opts  Options
		value pubdecimal.Value
		want  string
	}{
		{name: "half expand", opts: Options{MaximumFractionDigits: new(0)}, value: pubdecimal.Float(1.5), want: "2"},
		{name: "half trunc", opts: Options{MaximumFractionDigits: new(0), RoundingMode: HalfTruncRoundingMode}, value: pubdecimal.Float(1.5), want: "1"},
		{name: "half even lower", opts: Options{MaximumFractionDigits: new(0), RoundingMode: HalfEvenRoundingMode}, value: pubdecimal.Float(2.5), want: "2"},
		{name: "half even upper", opts: Options{MaximumFractionDigits: new(0), RoundingMode: HalfEvenRoundingMode}, value: pubdecimal.Float(3.5), want: "4"},
		{name: "ceil negative", opts: Options{MaximumFractionDigits: new(0), RoundingMode: CeilRoundingMode}, value: pubdecimal.Float(-1.9), want: "-1"},
		{name: "floor negative", opts: Options{MaximumFractionDigits: new(0), RoundingMode: FloorRoundingMode}, value: pubdecimal.Float(-1.1), want: "-2"},
		{name: "rounding increment", opts: Options{MinimumFractionDigits: new(2), MaximumFractionDigits: new(2), RoundingIncrement: 5}, value: pubdecimal.Float(1.23), want: "1.25"},
		{name: "strip integer zeros", opts: Options{MinimumFractionDigits: new(2), MaximumFractionDigits: new(2), TrailingZeroDisplay: StripIfIntegerTrailingZeroDisplay}, value: pubdecimal.Float(1), want: "1"},
		{name: "minimum integer digits", opts: Options{MinimumIntegerDigits: 3, MaximumFractionDigits: new(0)}, value: pubdecimal.Float(5), want: "005"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := New("en", tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			if got := format.Format(tc.value); got != tc.want {
				t.Fatalf("Format() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNumberFormatRoundingPreservesArbitraryPrecisionBigInt(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{
		MinimumFractionDigits: new(0),
		MaximumFractionDigits: new(0),
		RoundingIncrement:     10,
		RoundingMode:          TruncRoundingMode,
		UseGrouping:           UseGroupingFalse,
	})
	if err != nil {
		t.Fatal(err)
	}
	inputText := "1" + strings.Repeat("0", 99) + "5"
	input, ok := new(big.Int).SetString(inputText, 10)
	if !ok {
		t.Fatalf("SetString(%q) failed", inputText)
	}
	want := "1" + strings.Repeat("0", 100)
	if got := format.Format(pubdecimal.BigInt(input)); got != want {
		t.Fatalf("Format(%s) = %q, want %q", inputText, got, want)
	}
}

func TestNumberFormatSignificantDigitOptions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		opts  Options
		value pubdecimal.Value
		want  string
	}{
		{name: "minimum significant zero", opts: Options{MinimumSignificantDigits: 3}, value: pubdecimal.Float(0), want: "0.00"},
		{name: "minimum significant decimal", opts: Options{MinimumSignificantDigits: 3}, value: pubdecimal.Float(1.2), want: "1.20"},
		{name: "maximum significant rounds integer", opts: Options{MaximumSignificantDigits: 3}, value: pubdecimal.Float(1234.5), want: "1,230"},
		{name: "minimum and maximum significant small decimal", opts: Options{MinimumSignificantDigits: 2, MaximumSignificantDigits: 4}, value: pubdecimal.Float(0.0012345), want: "0.001235"},
		{name: "minimum integer digits", opts: Options{MinimumIntegerDigits: 3, MinimumSignificantDigits: 3}, value: pubdecimal.Float(1.2), want: "001.20"},
		{name: "strip integer zeros", opts: Options{MinimumSignificantDigits: 3, TrailingZeroDisplay: StripIfIntegerTrailingZeroDisplay}, value: pubdecimal.Float(1), want: "1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := New("en", tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			if got := format.Format(tc.value); got != tc.want {
				t.Fatalf("Format() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNumberFormatRoundingPriority(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		opts  Options
		value pubdecimal.Value
		want  string
	}{
		{name: "more precision chooses significant", opts: Options{MinimumFractionDigits: new(2), MaximumFractionDigits: new(2), MinimumSignificantDigits: 2, MaximumSignificantDigits: 4, RoundingPriority: MorePrecisionRoundingPriority}, value: pubdecimal.Float(1.2345), want: "1.235"},
		{name: "less precision chooses fraction", opts: Options{MinimumFractionDigits: new(2), MaximumFractionDigits: new(2), MinimumSignificantDigits: 2, MaximumSignificantDigits: 4, RoundingPriority: LessPrecisionRoundingPriority}, value: pubdecimal.Float(1.2345), want: "1.23"},
		{name: "more precision keeps integer fraction", opts: Options{MinimumFractionDigits: new(2), MaximumFractionDigits: new(2), MinimumSignificantDigits: 2, MaximumSignificantDigits: 4, RoundingPriority: MorePrecisionRoundingPriority}, value: pubdecimal.Float(12345), want: "12,345.00"},
		{name: "less precision rounds integer significant", opts: Options{MinimumFractionDigits: new(2), MaximumFractionDigits: new(2), MinimumSignificantDigits: 2, MaximumSignificantDigits: 4, RoundingPriority: LessPrecisionRoundingPriority}, value: pubdecimal.Float(12345), want: "12,350"},
		{name: "more precision default significant", opts: Options{MaximumFractionDigits: new(2), RoundingPriority: MorePrecisionRoundingPriority}, value: pubdecimal.Float(1.2345), want: "1.2345"},
		{name: "less precision default significant", opts: Options{MaximumFractionDigits: new(2), RoundingPriority: LessPrecisionRoundingPriority}, value: pubdecimal.Float(1.2345), want: "1.23"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			format, err := New("en", tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			if got := format.Format(tc.value); got != tc.want {
				t.Fatalf("Format() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNumberFormatRoundingIncrementRequiresFixedFractionDigits(t *testing.T) {
	t.Parallel()

	fixed, err := New("en", Options{RoundingIncrement: 5, MinimumFractionDigits: new(2)})
	if err != nil {
		t.Fatal(err)
	}
	exact, err := pubdecimal.Parse("-1.025")
	if err != nil {
		t.Fatal(err)
	}
	if opts := fixed.ResolvedOptions(); opts.MaximumFractionDigits == nil || *opts.MaximumFractionDigits != 2 || fixed.Format(exact) != "-1.05" {
		t.Errorf("minimum-only increment: got %q, %+v", fixed.Format(exact), opts)
	}
	for _, opts := range []Options{
		{RoundingIncrement: 5, MaximumFractionDigits: new(2)},
		{Style: CurrencyStyle, Currency: "USD", RoundingIncrement: 5, MinimumFractionDigits: new(1)},
	} {
		if _, err := New("en", opts); !errors.Is(err, intl.ErrInvalidOption) || errors.Is(err, intl.ErrRoundingTypeConflict) {
			t.Errorf("unequal fraction limits: %v", err)
		}
	}

	defaults, err := New("en", Options{RoundingIncrement: 5})
	if err != nil {
		t.Fatalf("New() error = %v, want nil", err)
	}
	resolved := defaults.ResolvedOptions()
	if resolved.MinimumFractionDigits == nil || resolved.MaximumFractionDigits == nil ||
		*resolved.MinimumFractionDigits != 0 || *resolved.MaximumFractionDigits != 0 {
		t.Fatalf("fraction digits = %v/%v, want 0/0", resolved.MinimumFractionDigits, resolved.MaximumFractionDigits)
	}
	if _, err := New("en", Options{MinimumFractionDigits: new(2), MaximumFractionDigits: new(2), RoundingIncrement: 5}); err != nil {
		t.Fatalf("New() error = %v, want nil", err)
	}
	if _, err := New("en", Options{MinimumFractionDigits: new(2), MaximumFractionDigits: new(2), RoundingIncrement: 5, RoundingPriority: MorePrecisionRoundingPriority}); !errors.Is(err, intl.ErrInvalidOption) || !errors.Is(err, intl.ErrRoundingTypeConflict) {
		t.Fatalf("New() error = %v, want intl.ErrInvalidOption and intl.ErrRoundingTypeConflict", err)
	} else {
		testcontract.AssertOptionError(t, err, "numberformat", intl.InvalidOption, "roundingIncrement", "5", "en")
		testcontract.AssertOptionExpected(t, err, "roundingIncrement 1 when not using fraction digit rounding")
	}
	usd, err := New("en", Options{Style: CurrencyStyle, Currency: "USD", MaximumFractionDigits: new(2), RoundingIncrement: 5})
	if err != nil {
		t.Fatal(err)
	}
	resolved = usd.ResolvedOptions()
	if resolved.MinimumFractionDigits == nil || resolved.MaximumFractionDigits == nil ||
		*resolved.MinimumFractionDigits != 2 || *resolved.MaximumFractionDigits != 2 {
		t.Fatalf("USD fraction digits = %v/%v, want 2/2", resolved.MinimumFractionDigits, resolved.MaximumFractionDigits)
	}
}

func TestNumberFormatToPartsUsesCLDRNumberSymbols(t *testing.T) {
	t.Parallel()

	format, err := New("de-DE", Options{})
	if err != nil {
		t.Fatal(err)
	}
	value, err := pubdecimal.Parse("-1234.5")
	if err != nil {
		t.Fatal(err)
	}
	symbols := mustNumberSymbolsForLocale(t, "de-DE")
	want := []Part{
		{Type: PartMinusSign, Value: symbols.Minus},
		{Type: PartInteger, Value: "1"},
		{Type: PartGroup, Value: symbols.Group},
		{Type: PartInteger, Value: "234"},
		{Type: PartDecimal, Value: symbols.Decimal},
		{Type: PartFraction, Value: "5"},
	}
	if got := format.FormatToParts(value); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts(-1234.5) = %#v, want %#v", got, want)
	}
}

func TestNumberFormatUsesCLDRNumberSymbols(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{SignDisplay: AlwaysSignDisplay})
	if err != nil {
		t.Fatal(err)
	}
	symbols := mustNumberSymbolsForLocale(t, "en")
	if got := format.Format(pubdecimal.Float(math.NaN())); got != symbols.Plus+symbols.NaN {
		t.Fatalf("Format(NaN) = %q, want CLDR signed NaN %q", got, symbols.Plus+symbols.NaN)
	}
	if got := format.Format(pubdecimal.Float(math.Inf(-1))); got != symbols.Minus+symbols.Infinity {
		t.Fatalf("Format(-Inf) = %q, want CLDR infinity %q", got, symbols.Minus+symbols.Infinity)
	}
	want := []Part{{Type: PartPlusSign, Value: symbols.Plus}, {Type: PartInteger, Value: "5"}}
	if got := format.FormatToParts(pubdecimal.Float(5)); !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatToParts(5) = %#v, want %#v", got, want)
	}

	percent, err := New("en", Options{Style: PercentStyle})
	if err != nil {
		t.Fatal(err)
	}
	want = []Part{{Type: PartInteger, Value: "12"}, {Type: PartPercentSign, Value: symbols.Percent}}
	if got := percent.FormatToParts(pubdecimal.Float(0.123)); !reflect.DeepEqual(got, want) {
		t.Fatalf("percent FormatToParts() = %#v, want %#v", got, want)
	}

	scientific, err := New("en", Options{Notation: ScientificNotation, MaximumFractionDigits: new(2)})
	if err != nil {
		t.Fatal(err)
	}
	want = []Part{{Type: PartInteger, Value: "1"}, {Type: PartDecimal, Value: symbols.Decimal}, {Type: PartFraction, Value: "23"}, {Type: PartExponentSeparator, Value: symbols.Exponential}, {Type: PartExponentMinusSign, Value: symbols.Minus}, {Type: PartExponentInteger, Value: "2"}}
	if got := scientific.FormatToParts(pubdecimal.Float(0.0123)); !reflect.DeepEqual(got, want) {
		t.Fatalf("scientific FormatToParts() = %#v, want %#v", got, want)
	}
}

func TestNumberFormatEqualRangeUsesCLDRApproximateSign(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	symbols := mustNumberSymbolsForLocale(t, "en")
	if got := mustFormatRange(t, format, pubdecimal.Float(2), pubdecimal.Float(2)); got != symbols.ApproxSign+"2" {
		t.Fatalf("FormatRange(2, 2) = %q, want %q", got, symbols.ApproxSign+"2")
	}
	parts := mustFormatRangeToParts(t, format, pubdecimal.Float(2), pubdecimal.Float(2))
	if len(parts) == 0 || parts[0] != (RangePart{Type: PartApproximatelySign, Value: symbols.ApproxSign, Source: intl.Shared}) {
		t.Fatalf("FormatRangeToParts(2, 2) = %#v, want CLDR approximate sign first", parts)
	}
}

func TestNumberFormatConcurrentFormat(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{MinimumFractionDigits: new(2), MaximumFractionDigits: new(2)})
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			if got := format.Format(pubdecimal.Float(1234 + float64(i)/100)); got == "" {
				t.Error("Format() returned empty string")
			}
		})
	}
	wg.Wait()
}

func TestNumberFormatStripIfIntegerPreservesIntegerDigits(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		opts Options
	}{
		{"default", Options{}},
		{"fraction padding", Options{MinimumFractionDigits: new(1), MaximumFractionDigits: new(3)}},
		{"more precision", Options{RoundingPriority: MorePrecisionRoundingPriority, MaximumSignificantDigits: 4, MaximumFractionDigits: new(3)}},
		{"less precision", Options{RoundingPriority: LessPrecisionRoundingPriority, MaximumSignificantDigits: 6, MaximumFractionDigits: new(1)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.opts.TrailingZeroDisplay = StripIfIntegerTrailingZeroDisplay
			f, err := New("en", tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			for _, input := range []struct{ in, want string }{
				{"10", "10"}, {"100", "100"}, {"1000", "1,000"}, {"-100", "-100"},
				{"0", "0"}, {"-0", "-0"}, {"12.5", "12.5"},
			} {
				value := mustDecimalValue(t, input.in)
				if got := f.Format(value); got != input.want {
					t.Errorf("Format(%s) = %q; want %q", input.in, got, input.want)
				}
				if got := joinNumberParts(f.FormatToParts(value)); got != input.want {
					t.Errorf("parts(%s) = %q; want %q", input.in, got, input.want)
				}
			}
		})
	}
}

// The Number witness rounds before Intl receives the value; exact bridges do not.
func TestNumberFormatNumericBridgesAtNumberPrecisionBoundary(t *testing.T) {
	t.Parallel()
	f, err := New("en", Options{UseGrouping: UseGroupingFalse})
	if err != nil {
		t.Fatal(err)
	}
	exact, err := pubdecimal.Parse("9007199254740993")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name  string
		value pubdecimal.Value
		want  string
	}{
		{"Number", pubdecimal.Float(9007199254740993), "9007199254740992"},
		{"Int", pubdecimal.Int(9007199254740993), "9007199254740993"},
		{"Uint", pubdecimal.Uint(9007199254740993), "9007199254740993"},
		{"BigInt", pubdecimal.BigInt(big.NewInt(9007199254740993)), "9007199254740993"},
		{"string", exact, "9007199254740993"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := f.Format(tt.value); got != tt.want {
				t.Fatalf("Format = %q, want %q", got, tt.want)
			}
		})
	}
}
