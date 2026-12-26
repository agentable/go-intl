package numberformat

import (
	"errors"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/testcontract"
)

func TestOptionsPointerValuesCopiedDuringConstruction(t *testing.T) {
	t.Parallel()

	digits := 2
	format, err := New("en", Options{
		MinimumFractionDigits: &digits,
		MaximumFractionDigits: &digits,
	})
	if err != nil {
		t.Fatal(err)
	}
	digits = 0

	if got := format.FormatInt(1); got != "1.00" {
		t.Fatalf("FormatInt(1) = %q, want 1.00", got)
	}
}

func TestNumberFormatOptionErrorsUseCanonicalLocaleName(t *testing.T) {
	t.Parallel()

	_, err := New("en-US-u-nu-latn", Options{Style: CurrencyStyle})
	if err == nil {
		t.Fatal("New() error = nil, want invalid option")
	}
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("New() error = %v, want intl.ErrInvalidOption", err)
	}
	testcontract.AssertOptionError(t, err, "numberformat", intl.InvalidOption, "currency", "", "en-US-u-nu-latn")
	testcontract.AssertOptionExpected(t, err, `a currency code when style is "currency"`)
}

func TestNumberFormatStringOptionErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		opts      Options
		wantName  string
		wantValue string
	}{
		{name: "style", opts: Options{Style: Style("bad")}, wantName: "style", wantValue: "bad"},
		{name: "currency display", opts: Options{CurrencyDisplay: CurrencyDisplay("bad")}, wantName: "currencyDisplay", wantValue: "bad"},
		{name: "currency sign", opts: Options{CurrencySign: CurrencySign("bad")}, wantName: "currencySign", wantValue: "bad"},
		{name: "unit display", opts: Options{UnitDisplay: UnitDisplay("bad")}, wantName: "unitDisplay", wantValue: "bad"},
		{name: "sign display", opts: Options{SignDisplay: SignDisplay("bad")}, wantName: "signDisplay", wantValue: "bad"},
		{name: "use grouping", opts: Options{UseGrouping: UseGrouping("sometimes")}, wantName: "useGrouping", wantValue: "sometimes"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := New("en", tc.opts)
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("New() error = %v, want intl.ErrInvalidOption", err)
			}
			testcontract.AssertOptionError(t, err, "numberformat", intl.InvalidOption, tc.wantName, tc.wantValue, "en")
		})
	}
}

func TestInactiveFractionOptions(t *testing.T) {
	t.Parallel()
	control, err := New("en", Options{MaximumSignificantDigits: 2})
	if err != nil {
		t.Fatal(err)
	}
	for _, digits := range [][2]int{{-1, 2}, {0, 101}, {5, 2}} {
		for _, priority := range []RoundingPriority{AutoRoundingPriority, MorePrecisionRoundingPriority, LessPrecisionRoundingPriority} {
			f, err := New("en", Options{MaximumSignificantDigits: 2, MinimumFractionDigits: new(digits[0]), MaximumFractionDigits: new(digits[1]), RoundingPriority: priority})
			if priority != AutoRoundingPriority {
				if !errors.Is(err, intl.ErrInvalidOption) {
					t.Fatalf("%s %v: error = %v", priority, digits, err)
				}
				continue
			}
			if err != nil {
				t.Fatalf("inactive %v: %v", digits, err)
			}
			resolved := f.ResolvedOptions()
			if resolved.MinimumFractionDigits != nil || resolved.MaximumFractionDigits != nil {
				t.Fatal("inactive fraction slots present")
			}
			for _, value := range []int64{1, 12, 123} {
				if got, want := f.FormatInt(value), control.FormatInt(value); got != want {
					t.Fatalf("%v: got %v, want %v", digits, got, want)
				}
			}
		}
	}
}

func TestNumberFormatOptionErrorOrder(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		opts  Options
		value string
	}{
		{"localeMatcher", Options{LocaleMatcher: intl.LocaleMatcher("bad"), Style: Style("bad")}, "bad"},
		{"numberingSystem", Options{NumberingSystem: "!", Style: Style("bad")}, "!"},
		{"style", Options{Style: Style("bad"), Currency: "!"}, "bad"},
		{"currency", Options{Style: CurrencyStyle, Notation: Notation("bad")}, ""},
		{"currency", Options{Currency: "!", CurrencyDisplay: CurrencyDisplay("bad")}, "!"},
		{"currencyDisplay", Options{CurrencyDisplay: CurrencyDisplay("bad"), CurrencySign: CurrencySign("bad")}, "bad"},
		{"currencySign", Options{CurrencySign: CurrencySign("bad"), Unit: "bad"}, "bad"},
		{"unit", Options{Style: UnitStyle, UnitDisplay: UnitDisplay("bad")}, ""},
		{"unit", Options{Unit: "bad", UnitDisplay: UnitDisplay("bad")}, "bad"},
		{"unitDisplay", Options{UnitDisplay: UnitDisplay("bad"), Notation: Notation("bad")}, "bad"},
		{"notation", Options{Notation: Notation("bad"), MinimumIntegerDigits: -1}, "bad"},
		{"minimumIntegerDigits", Options{MinimumIntegerDigits: -1, CompactDisplay: CompactDisplay("bad")}, "-1"},
		{"roundingIncrement", Options{RoundingIncrement: 3, RoundingMode: RoundingMode("bankers"), RoundingPriority: RoundingPriority("bad")}, "3"},
		{"roundingMode", Options{RoundingMode: RoundingMode("bankers"), RoundingPriority: RoundingPriority("bad")}, "bankers"},
		{"compactDisplay", Options{CompactDisplay: CompactDisplay("bad"), UseGrouping: UseGrouping("bad")}, "bad"},
		{"useGrouping", Options{UseGrouping: UseGrouping("bad"), SignDisplay: SignDisplay("bad")}, "bad"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := New("en", tc.opts)
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("error = %v, want ErrInvalidOption", err)
			}
			testcontract.AssertOptionError(t, err, "numberformat", intl.InvalidOption, tc.name, tc.value, "en")
		})
	}
}
