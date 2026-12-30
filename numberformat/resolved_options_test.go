package numberformat

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/ecma402"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/internal/testcontract"
	"github.com/agentable/go-intl/locale"
)

func TestNumberFormatUsesDefaultLocaleProvider(t *testing.T) {
	restore := ecma402.OverrideDefaultLocaleForTest("fr")
	t.Cleanup(restore)

	format, err := New("", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.ResolvedOptions().Locale.String(); got != "fr" {
		t.Fatalf("Locale = %q, want fr", got)
	}

	format, err = NewForLocales(locale.List{}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.ResolvedOptions().Locale.String(); got != "fr" {
		t.Fatalf("Locale for empty list = %q, want fr", got)
	}
}

func TestNumberFormatResolvedOptionsDefaults(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	got := format.ResolvedOptions()

	if got.Locale.String() != "en" {
		t.Fatalf("Locale = %s, want en", got.Locale.String())
	}
	if got.NumberingSystem != "latn" {
		t.Fatalf("NumberingSystem = %q, want latn", got.NumberingSystem)
	}
	if got.Style != DecimalStyle {
		t.Fatalf("Style = %q, want decimal", got.Style)
	}
	if got.MinimumIntegerDigits != 1 {
		t.Fatalf("MinimumIntegerDigits = %d, want 1", got.MinimumIntegerDigits)
	}
	if got.MinimumFractionDigits == nil || got.MaximumFractionDigits == nil ||
		*got.MinimumFractionDigits != 0 || *got.MaximumFractionDigits != 3 {
		t.Fatalf("fraction digits = %v/%v, want 0/3", got.MinimumFractionDigits, got.MaximumFractionDigits)
	}
	if got.MinimumSignificantDigits != 0 || got.MaximumSignificantDigits != 0 {
		t.Fatalf("significant digits visible under fractionDigits roundingType: %d/%d",
			got.MinimumSignificantDigits, got.MaximumSignificantDigits)
	}
	if got.UseGrouping != UseGroupingAuto {
		t.Fatalf("UseGrouping = %q, want auto", got.UseGrouping)
	}
	if got.Notation != StandardNotation {
		t.Fatalf("Notation = %q, want standard", got.Notation)
	}
	if got.RoundingIncrement != 1 {
		t.Fatalf("RoundingIncrement = %d, want 1", got.RoundingIncrement)
	}
	if got.RoundingMode != HalfExpandRoundingMode {
		t.Fatalf("RoundingMode = %q, want halfExpand", got.RoundingMode)
	}
	if got.RoundingPriority != AutoRoundingPriority {
		t.Fatalf("RoundingPriority = %q, want auto", got.RoundingPriority)
	}
	if got.TrailingZeroDisplay != AutoTrailingZeroDisplay {
		t.Fatalf("TrailingZeroDisplay = %q, want auto", got.TrailingZeroDisplay)
	}
	if got.Currency != "" || got.CurrencyDisplay != "" || got.CurrencySign != "" {
		t.Fatalf("currency slots = %q/%q/%q, want omitted", got.Currency, got.CurrencyDisplay, got.CurrencySign)
	}
	if got.Unit != "" || got.UnitDisplay != "" {
		t.Fatalf("unit slots = %q/%q, want omitted", got.Unit, got.UnitDisplay)
	}
	if got.CompactDisplay != "" {
		t.Fatalf("CompactDisplay = %q, want omitted", got.CompactDisplay)
	}
}

func TestNumberFormatResolvedOptionsPreservesEveryRoundingMode(t *testing.T) {
	t.Parallel()

	modes := []RoundingMode{
		CeilRoundingMode,
		FloorRoundingMode,
		ExpandRoundingMode,
		TruncRoundingMode,
		HalfCeilRoundingMode,
		HalfFloorRoundingMode,
		HalfExpandRoundingMode,
		HalfTruncRoundingMode,
		HalfEvenRoundingMode,
	}
	for _, mode := range modes {
		t.Run(string(mode), func(t *testing.T) {
			t.Parallel()

			format, err := New("en", Options{RoundingMode: mode})
			if err != nil {
				t.Fatal(err)
			}
			if got := format.ResolvedOptions().RoundingMode; got != mode {
				t.Fatalf("ResolvedOptions().RoundingMode = %q, want %q", got, mode)
			}
		})
	}
}

func TestNumberFormatResolvedOptionsNumberingSystem(t *testing.T) {
	t.Parallel()

	format, err := New("en-u-nu-latn", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.ResolvedOptions().NumberingSystem; got != "latn" {
		t.Fatalf("NumberingSystem = %q, want latn", got)
	}

	format, err = New("en-u-nu-arab", Options{NumberingSystem: "latn"})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.ResolvedOptions().NumberingSystem; got != "latn" {
		t.Fatalf("NumberingSystem = %q, want explicit option latn", got)
	}
}

func TestNumberFormatUsesMatchedNumberDataLocale(t *testing.T) {
	t.Parallel()

	format, err := New("de-DE", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.ResolvedOptions().NumberingSystem; got != "latn" {
		t.Fatalf("NumberingSystem = %q, want latn", got)
	}
	if got := format.FormatFloat(1234); got != "1.234" {
		t.Fatalf("FormatFloat(1234) = %q, want German grouping %q", got, "1.234")
	}
}

func TestNumberFormatStyleRequiresCompanionOption(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		options      Options
		wantName     string
		wantExpected string
	}{
		{
			name:         "currency",
			options:      Options{Style: CurrencyStyle},
			wantName:     "currency",
			wantExpected: `a currency code when style is "currency"`,
		},
		{
			name:         "unit",
			options:      Options{Style: UnitStyle},
			wantName:     "unit",
			wantExpected: `a sanctioned unit identifier when style is "unit"`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := New("en-US", tc.options)
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("New() error = %v, want intl.ErrInvalidOption", err)
			}
			testcontract.AssertOptionError(t, err, "numberformat", intl.InvalidOption, tc.wantName, "", "en-US")
			testcontract.AssertOptionExpected(t, err, tc.wantExpected)
		})
	}
}

func TestNumberFormatRejectsInvalidCurrencyCode(t *testing.T) {
	t.Parallel()

	const currency = "us1"
	_, err := New("en-US", Options{Style: CurrencyStyle, Currency: currency})
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("New() error = %v, want intl.ErrInvalidOption", err)
	}
	testcontract.AssertOptionError(t, err, "numberformat", intl.InvalidOption, "currency", currency, "en-US")
	testcontract.AssertOptionExpected(t, err, "a three-letter ASCII currency code")

	_, err = New("en-US", Options{Currency: "us"})
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("New() error = %v, want intl.ErrInvalidOption", err)
	}
	testcontract.AssertOptionError(t, err, "numberformat", intl.InvalidOption, "currency", "us", "en-US")

	_, err = New("en-US", Options{Style: CurrencyStyle, Currency: "円円円"})
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("New(non-ASCII currency) error = %v, want intl.ErrInvalidOption", err)
	}
}

func TestNumberFormatNormalizesCurrencyInConstructor(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{Style: CurrencyStyle, Currency: "usd"})
	if err != nil {
		t.Fatalf("New(currency=usd) error = %v", err)
	}
	if got := format.ResolvedOptions().Currency; got != "USD" {
		t.Fatalf("ResolvedOptions().Currency = %q, want USD", got)
	}
}

func TestNumberFormatRejectsInvalidUnit(t *testing.T) {
	t.Parallel()

	_, err := New("en", Options{Style: UnitStyle, Unit: "bad-unit"})
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("New() error = %v, want intl.ErrInvalidOption", err)
	}
	testcontract.AssertOptionError(t, err, "numberformat", intl.InvalidOption, "unit", "bad-unit", "en")
	testcontract.AssertOptionExpected(t, err, "a sanctioned unit identifier or <unit>-per-<unit> compound")

	_, err = New("en", Options{Unit: "bad-unit"})
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("New(unit without style) error = %v, want intl.ErrInvalidOption", err)
	}

	_, err = New("en", Options{Style: UnitStyle, Unit: "METER"})
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("New(METER) error = %v, want intl.ErrInvalidOption", err)
	}
}

func TestNumberFormatAcceptsSanctionedUnits(t *testing.T) {
	t.Parallel()

	for _, unit := range []string{"meter", "kilometer", "meter-per-second", "microsecond", "nanosecond-per-second"} {
		format, err := New("en", Options{Style: UnitStyle, Unit: unit})
		if err != nil {
			t.Fatalf("New(Unit=%q) error = %v, want nil", unit, err)
		}
		if got := format.ResolvedOptions().Unit; got != unit {
			t.Fatalf("ResolvedOptions().Unit = %q, want %q", got, unit)
		}
	}
}

func TestNumberFormatResolvedOptionsExposeOnlyStyleSlots(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{Currency: "USD", Unit: "meter"})
	if err != nil {
		t.Fatal(err)
	}
	got := format.ResolvedOptions()
	if got.Currency != "" || got.CurrencyDisplay != "" || got.CurrencySign != "" {
		t.Fatalf("decimal currency slots = %q/%q/%q, want omitted", got.Currency, got.CurrencyDisplay, got.CurrencySign)
	}
	if got.Unit != "" || got.UnitDisplay != "" {
		t.Fatalf("decimal unit slots = %q/%q, want omitted", got.Unit, got.UnitDisplay)
	}

	format, err = New("en", Options{Style: CurrencyStyle, Currency: "USD", Unit: "meter"})
	if err != nil {
		t.Fatal(err)
	}
	got = format.ResolvedOptions()
	if got.Currency != "USD" || got.CurrencyDisplay != CurrencyDisplaySymbol || got.CurrencySign != StandardCurrencySign {
		t.Fatalf("currency slots = %q/%q/%q, want USD/symbol/standard", got.Currency, got.CurrencyDisplay, got.CurrencySign)
	}
	if got.Unit != "" || got.UnitDisplay != "" {
		t.Fatalf("currency unit slots = %q/%q, want omitted", got.Unit, got.UnitDisplay)
	}

	format, err = New("en", Options{Style: UnitStyle, Unit: "meter", Currency: "USD"})
	if err != nil {
		t.Fatal(err)
	}
	got = format.ResolvedOptions()
	if got.Currency != "" || got.CurrencyDisplay != "" || got.CurrencySign != "" {
		t.Fatalf("unit currency slots = %q/%q/%q, want omitted", got.Currency, got.CurrencyDisplay, got.CurrencySign)
	}
	if got.Unit != "meter" || got.UnitDisplay != ShortUnitDisplay {
		t.Fatalf("unit slots = %q/%q, want meter/short", got.Unit, got.UnitDisplay)
	}
}

func TestNumberFormatRejectsInvalidStringOptions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		opt  Options
	}{
		{name: "style", opt: Options{Style: Style("bad")}},
		{name: "notation", opt: Options{Notation: Notation("bad")}},
		{name: "compact display", opt: Options{CompactDisplay: CompactDisplay("bad")}},
		{name: "currency display", opt: Options{CurrencyDisplay: CurrencyDisplay("bad")}},
		{name: "currency sign", opt: Options{CurrencySign: CurrencySign("bad")}},
		{name: "unit display", opt: Options{UnitDisplay: UnitDisplay("bad")}},
		{name: "sign display", opt: Options{SignDisplay: SignDisplay("bad")}},
		{name: "rounding mode", opt: Options{RoundingMode: RoundingMode("bad")}},
		{name: "rounding priority", opt: Options{RoundingPriority: RoundingPriority("bad")}},
		{name: "trailing zero display", opt: Options{TrailingZeroDisplay: TrailingZeroDisplay("bad")}},
		{name: "locale matcher", opt: Options{LocaleMatcher: intl.LocaleMatcher("bad")}},
		{name: "use grouping", opt: Options{UseGrouping: UseGrouping("bad")}},
		{name: "numbering system", opt: Options{NumberingSystem: "ab"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := New("en", tc.opt)
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("New() error = %v, want intl.ErrInvalidOption", err)
			}
			if tc.name == "numbering system" {
				testcontract.AssertOptionError(t, err, "numberformat", intl.InvalidOption, "numberingSystem", "ab", "en")
				testcontract.AssertOptionExpected(t, err, "a Unicode locale extension type")
			}
		})
	}
}

func TestNumberFormatRejectsInvalidNumericOptions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		opt          Options
		wantExpected string
	}{
		{name: "minimum integer digits low", opt: Options{MinimumIntegerDigits: -1}},
		{name: "minimum fraction digits low", opt: Options{MinimumFractionDigits: new(-1)}},
		{name: "maximum fraction digits high", opt: Options{MaximumFractionDigits: new(101)}},
		{name: "minimum significant digits negative", opt: Options{MinimumSignificantDigits: -1}},
		{name: "maximum significant digits high", opt: Options{MaximumSignificantDigits: 22}},
		{
			name:         "rounding increment invalid",
			opt:          Options{RoundingIncrement: 3},
			wantExpected: "one of 1, 2, 5, 10, 20, 25, 50, 100, 200, 250, 500, 1000, 2000, 2500, 5000",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := New("en", tc.opt)
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("New() error = %v, want intl.ErrInvalidOption", err)
			}
			if tc.wantExpected != "" {
				testcontract.AssertOptionError(t, err, "numberformat", intl.InvalidOption, "roundingIncrement", "3", "en")
				testcontract.AssertOptionExpected(t, err, tc.wantExpected)
			}
		})
	}
}

func TestNumberFormatAcceptsDataBackedOptions(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		opts Options
	}{
		{name: "currency sign", opts: Options{Style: CurrencyStyle, Currency: "USD", CurrencySign: AccountingCurrencySign}},
		{name: "compact display", opts: Options{Notation: CompactNotation, CompactDisplay: LongCompactDisplay}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := New("en", tc.opts); err != nil {
				t.Fatalf("New() error = %v, want nil", err)
			}
		})
	}
}

func TestNumberFormatResolvedOptionsSignificantDigits(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{MinimumSignificantDigits: 3})
	if err != nil {
		t.Fatal(err)
	}
	got := format.ResolvedOptions()
	if got.MinimumSignificantDigits != 3 || got.MaximumSignificantDigits != 21 {
		t.Fatalf("significant digits = %d/%d, want 3/21", got.MinimumSignificantDigits, got.MaximumSignificantDigits)
	}
	if got.MinimumFractionDigits != nil || got.MaximumFractionDigits != nil {
		t.Fatalf("fraction digits visible under significantDigits roundingType: %v/%v",
			got.MinimumFractionDigits, got.MaximumFractionDigits)
	}

	format, err = New("en", Options{MaximumSignificantDigits: 3})
	if err != nil {
		t.Fatal(err)
	}
	got = format.ResolvedOptions()
	if got.MinimumSignificantDigits != 1 || got.MaximumSignificantDigits != 3 {
		t.Fatalf("significant digits = %d/%d, want 1/3", got.MinimumSignificantDigits, got.MaximumSignificantDigits)
	}
}

func TestNumberFormatResolvedOptionsRoundingPriority(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{MaximumFractionDigits: new(2), RoundingPriority: MorePrecisionRoundingPriority})
	if err != nil {
		t.Fatal(err)
	}
	got := format.ResolvedOptions()
	if got.RoundingPriority != MorePrecisionRoundingPriority {
		t.Fatalf("RoundingPriority = %q, want morePrecision", got.RoundingPriority)
	}
	if got.MinimumSignificantDigits != 1 || got.MaximumSignificantDigits != 21 {
		t.Fatalf("significant defaults = %d/%d, want 1/21", got.MinimumSignificantDigits, got.MaximumSignificantDigits)
	}
	if got.MaximumFractionDigits == nil || *got.MaximumFractionDigits != 2 {
		t.Fatalf("MaximumFractionDigits = %v, want 2", got.MaximumFractionDigits)
	}
}

func TestNumberFormatResolvedOptionsCompactDefaults(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{Notation: CompactNotation})
	if err != nil {
		t.Fatal(err)
	}
	got := format.ResolvedOptions()
	if got.UseGrouping != UseGroupingMin2 {
		t.Fatalf("UseGrouping = %q, want min2", got.UseGrouping)
	}
	if got.RoundingPriority != MorePrecisionRoundingPriority {
		t.Fatalf("RoundingPriority = %q, want morePrecision", got.RoundingPriority)
	}
	if got.MinimumFractionDigits == nil || got.MaximumFractionDigits == nil ||
		*got.MinimumFractionDigits != 0 || *got.MaximumFractionDigits != 0 {
		t.Fatalf("fraction digits = %v/%v, want 0/0", got.MinimumFractionDigits, got.MaximumFractionDigits)
	}
	if got.MinimumSignificantDigits != 1 || got.MaximumSignificantDigits != 2 {
		t.Fatalf("significant digits = %d/%d, want 1/2", got.MinimumSignificantDigits, got.MaximumSignificantDigits)
	}
	if got.CompactDisplay != ShortCompactDisplay {
		t.Fatalf("CompactDisplay = %q, want short", got.CompactDisplay)
	}

	if text := format.FormatInt(-1234); text != "-1.2K" {
		t.Errorf("compact default = %q", text)
	}
	for _, tc := range []struct {
		min, max *int
		upper    int
		want     string
	}{
		{new(0), nil, 3, "-1.234K"},
		{nil, new(0), 0, "-1K"},
	} {
		f, err := New("en", Options{Notation: CompactNotation, MinimumFractionDigits: tc.min, MaximumFractionDigits: tc.max})
		if err != nil {
			t.Fatal(err)
		}
		o := f.ResolvedOptions()
		if o.MinimumFractionDigits == nil || *o.MinimumFractionDigits != 0 || o.MaximumFractionDigits == nil || *o.MaximumFractionDigits != tc.upper ||
			o.MinimumSignificantDigits != 0 || o.MaximumSignificantDigits != 0 || o.RoundingPriority != AutoRoundingPriority || f.FormatInt(-1234) != tc.want {
			t.Errorf("explicit zero: got %q, %+v, want %q", f.FormatInt(-1234), o, tc.want)
		}
	}

	format, err = New("en", Options{Notation: CompactNotation, UseGrouping: UseGroupingAlways})
	if err != nil {
		t.Fatal(err)
	}
	if got := format.ResolvedOptions().UseGrouping; got != UseGroupingAlways {
		t.Fatalf("explicit UseGrouping = %q, want always", got)
	}
}

func TestNumberFormatResolvedOptionsCurrencyDefaultsOnlyForStandardNotation(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{Style: CurrencyStyle, Currency: "USD"})
	if err != nil {
		t.Fatal(err)
	}
	got := format.ResolvedOptions()
	if got.MinimumFractionDigits == nil || got.MaximumFractionDigits == nil ||
		*got.MinimumFractionDigits != 2 || *got.MaximumFractionDigits != 2 {
		t.Fatalf("standard currency fraction digits = %v/%v, want 2/2", got.MinimumFractionDigits, got.MaximumFractionDigits)
	}

	format, err = New("en", Options{Style: CurrencyStyle, Currency: "USD", Notation: ScientificNotation})
	if err != nil {
		t.Fatal(err)
	}
	got = format.ResolvedOptions()
	if got.MinimumFractionDigits == nil || got.MaximumFractionDigits == nil ||
		*got.MinimumFractionDigits != 0 || *got.MaximumFractionDigits != 3 {
		t.Fatalf("scientific currency fraction digits = %v/%v, want 0/3", got.MinimumFractionDigits, got.MaximumFractionDigits)
	}
}

func TestNumberFormatResolvedOptionsIsSnapshot(t *testing.T) {
	t.Parallel()

	format, err := New("en", Options{Notation: ScientificNotation})
	if err != nil {
		t.Fatal(err)
	}
	first := format.ResolvedOptions()
	first.Notation = CompactNotation
	if first.MinimumFractionDigits == nil {
		t.Fatal("MinimumFractionDigits = nil, want snapshot scalar")
	}
	*first.MinimumFractionDigits = 9

	got := format.ResolvedOptions()
	if got.Notation != ScientificNotation {
		t.Fatalf("Notation after mutating snapshot = %q, want scientific", got.Notation)
	}
	if got.MinimumFractionDigits == nil || *got.MinimumFractionDigits != 0 {
		t.Fatalf("MinimumFractionDigits after mutating snapshot = %v, want 0", got.MinimumFractionDigits)
	}
}

func TestSupportedLocalesOf(t *testing.T) {
	t.Parallel()

	requested := locale.List{intltest.Locale(t, "fr-FR"), intltest.Locale(t, "en-US-u-nu-latn"), intltest.Locale(t, "ban")}
	got, err := SupportedLocalesOf(requested, intl.Lookup)
	if err != nil {
		t.Fatalf("SupportedLocalesOf() error = %v", err)
	}
	testcontract.AssertLocaleListStrings(t, "SupportedLocalesOf()", got, []string{"fr-FR", "en-US-u-nu-latn"})
}

func checkLocaleRequest(t *testing.T, requested locale.List, opts Options, wantSupported ...string) *NumberFormat {
	t.Helper()
	supported, err := SupportedLocalesOf(requested, opts.LocaleMatcher)
	if err != nil {
		t.Fatal(err)
	}
	testcontract.AssertLocaleListStrings(t, "SupportedLocalesOf", supported, wantSupported)
	f, err := NewForLocales(requested, opts)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestLookupLongPrivateUse(t *testing.T) {
	t.Parallel()
	suffix := "-x-shop" + strings.Repeat("-aaa", 1024)
	tag := "fr-u-nu-thai" + suffix
	requested := intltest.LocaleList(t, "qaa-u-nu-arab"+suffix, "qaa-u-nu-arab"+suffix, tag)
	f := checkLocaleRequest(t, requested, Options{LocaleMatcher: intl.Lookup}, tag)
	if loc, text := f.ResolvedOptions().Locale.String(), f.FormatInt(123); loc != "fr-u-nu-thai" || text != "๑๒๓" {
		t.Fatalf("got %s %q, want fr-u-nu-thai ๑๒๓", loc, text)
	}
}

func TestBestFitKeepsWinningExtension(t *testing.T) {
	t.Parallel()
	requested := locale.MustParseList("und", "fr-u-nu-arab", "und-u-nu-thai-x"+strings.Repeat("-aaa", 1024), "de-u-nu-thai")
	f := checkLocaleRequest(t, requested, Options{}, "fr-u-nu-arab", "de-u-nu-thai")
	if got := f.ResolvedOptions().Locale.String(); got != "fr-u-nu-arab" {
		t.Errorf("locale = %s", got)
	}
}

func TestNumberingSystemAcrossPrivateUseRequests(t *testing.T) {
	t.Parallel()
	// After removing -u-, these tags straddle the 256-byte match cache limit.
	suffix := "-x-" + strings.Repeat("a-", 123) + "aa"
	for _, private := range []string{suffix, suffix + "a"} {
		for _, matcher := range []intl.LocaleMatcher{intl.BestFit, intl.Lookup} {
			base := "ar"
			if matcher == intl.Lookup {
				base = "ar-EG"
			}
			for _, tc := range []struct {
				system, option, extension, wantSystem, wantText string
			}{
				{"thai", "", "-u-nu-thai", "thai", "๑๒๓"},
				{"arab", "", "-u-nu-arab", "arab", "١٢٣"},
				{"thai", "THAI", "-u-nu-thai", "thai", "๑๒๓"},
				{"thai", "latn", "", "latn", "123"},
				{"thai", "unknown", "-u-nu-thai", "thai", "๑๒๓"},
			} {
				tag := "ar-EG-u-nu-" + tc.system + private
				opts := Options{LocaleMatcher: matcher, NumberingSystem: tc.option}
				f := checkLocaleRequest(t, locale.MustParseList(tag), opts, tag)
				got, text := f.ResolvedOptions(), f.FormatInt(123)
				if got.Locale.String() != base+tc.extension || got.NumberingSystem != tc.wantSystem || text != tc.wantText {
					t.Errorf("%s %d bytes %s option %q: got %s %s %q, want %s %s %q",
						matcher, len("ar-EG")+len(private), tc.system, tc.option,
						got.Locale, got.NumberingSystem, text, base+tc.extension, tc.wantSystem, tc.wantText)
				}
			}
		}
	}
}

func TestLocalePreferenceLimit(t *testing.T) {
	t.Parallel()
	misses := make(locale.List, 20)
	for i := range misses {
		misses[i] = locale.MustParse("und-x-" + strconv.Itoa(i))
	}
	const fr = "fr-u-nu-thai"
	for _, tc := range []struct {
		extra    string
		fallback bool
	}{
		{"", false},
		{"UND-x-0", false},
		{"und-x-20", true},
		{"und-u-nu-thai-x-0", true},
	} {
		requested := slices.Clone(misses)
		if tc.extra != "" {
			requested = append(requested, locale.MustParse(tc.extra))
		}
		requested = append(requested, locale.MustParse(fr))
		for _, matcher := range []intl.LocaleMatcher{intl.BestFit, intl.Lookup} {
			f := checkLocaleRequest(t, requested, Options{LocaleMatcher: matcher}, fr)
			want, wantText := fr, "๑๒๓"
			if matcher == intl.BestFit && tc.fallback {
				want, wantText = "en", "123"
			}
			if got, text := f.ResolvedOptions().Locale.String(), f.FormatInt(123); got != want || text != wantText {
				t.Errorf("%s extra %q: got %s %q, want %s %q", matcher, tc.extra, got, text, want, wantText)
			}
		}
	}
}

func TestSupportedLocalesOfConcurrentConstructionAndResultIsolation(t *testing.T) {
	t.Parallel()
	for _, algorithm := range []intl.LocaleMatcher{intl.Lookup, intl.BestFit} {
		for _, tag := range []string{"en-US-u-nu-latn", "zh-HK-u-nu-hanidec", "nn", "qaa"} {
			requested := intltest.LocaleList(t, tag, tag)
			opts := Options{LocaleMatcher: algorithm}
			baseline, err := SupportedLocalesOf(requested, algorithm)
			if err != nil {
				t.Fatal(err)
			}
			want := baseline.Strings()
			if tag == "qaa" && algorithm == intl.Lookup && len(want) != 0 {
				t.Fatalf("unknown locale received default: %v", want)
			}
			for range 4 {
				t.Run(string(algorithm)+"/"+tag, func(t *testing.T) {
					t.Parallel()
					for range 8 {
						if _, err := NewForLocales(requested, opts); err != nil {
							t.Fatal(err)
						}
						got, err := SupportedLocalesOf(requested, algorithm)
						if err != nil || !slices.Equal(got.Strings(), want) {
							t.Fatalf("query = %v, %v; want %v", got, err, want)
						}
						if len(got) > 0 {
							got[0] = intltest.Locale(t, "de")
						}
					}
				})
			}
		}
	}
	if _, err := SupportedLocalesOf(nil, intl.LocaleMatcher("invalid")); !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("empty request invalid option = %v", err)
	}
}

func TestSupportedLocalesOfRecognizesDerivedAvailableLocale(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ tag, unit string }{
		{"zh-HK-u-nu-latn", "1 小時"},
		{"zh-HK-u-nu-thai", "๑ 小時"},
		{"zh-Hant-HK-u-nu-thai", "๑ 小時"},
		{"zh-u-nu-thai", "๑小时"},
	} {
		requested := intltest.LocaleList(t, "und-u-nu-arab", tc.tag)
		got, err := SupportedLocalesOf(requested, intl.Lookup)
		if err != nil {
			t.Fatal(err)
		}
		testcontract.AssertLocaleListStrings(t, "SupportedLocalesOf()", got, []string{tc.tag})
		format, err := NewForLocales(requested, Options{LocaleMatcher: intl.Lookup, Style: UnitStyle, Unit: "hour", UnitDisplay: LongUnitDisplay})
		if err != nil {
			t.Fatal(err)
		}
		if tag, text := format.ResolvedOptions().Locale.String(), format.FormatInt(1); tag != tc.tag || text != tc.unit {
			t.Errorf("lookup %q = %q / %q, want %q", tc.tag, tag, text, tc.unit)
		}
	}
}

func TestBestFitSkipsUndeterminedLanguage(t *testing.T) {
	t.Parallel()

	for _, first := range []string{"und", "und-x-shop", "und-t-fr-u-nu-thai", "und-a-foo-u-nu-thai"} {
		requested := intltest.LocaleList(t, first, "fr-u-nu-deva")
		supported, err := SupportedLocalesOf(requested, intl.BestFit)
		if err != nil {
			t.Fatal(err)
		}
		testcontract.AssertLocaleListStrings(t, "SupportedLocalesOf()", supported, []string{"fr-u-nu-deva"})
		f, err := NewForLocales(requested, Options{LocaleMatcher: intl.BestFit})
		if err != nil {
			t.Fatal(err)
		}
		if tag, text := f.ResolvedOptions().Locale.String(), f.FormatInt(12345); tag != "fr-u-nu-deva" || text != "१२\u202f३४५" {
			t.Errorf("%s: got %s %q, want French with Devanagari digits", first, tag, text)
		}
	}
}

func TestBestFitUsesGeneratedRelatedLanguageProfile(t *testing.T) {
	t.Parallel()

	requested := intltest.LocaleList(t, "nn")
	got, err := SupportedLocalesOf(requested, intl.BestFit)
	if err != nil {
		t.Fatalf("SupportedLocalesOf(nn) error = %v", err)
	}
	testcontract.AssertLocaleListStrings(t, "SupportedLocalesOf(nn)", got, []string{"nn"})

	format, err := NewForLocales(requested, Options{LocaleMatcher: intl.BestFit})
	if err != nil {
		t.Fatalf("NewForLocales(nn) error = %v", err)
	}
	if got := format.ResolvedOptions().Locale.String(); got != "nb" {
		t.Fatalf("NewForLocales(nn).ResolvedOptions().Locale = %q, want CLDR related language nb", got)
	}
}

func TestSupportedLocalesOfErrors(t *testing.T) {
	t.Parallel()

	requested := locale.List{intltest.Locale(t, "en-US")}
	_, err := SupportedLocalesOf(requested, intl.LocaleMatcher("bad"))
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("SupportedLocalesOf(invalid matcher) error = %v, want intl.ErrInvalidOption", err)
	}
	testcontract.AssertOptionError(t, err, "numberformat", intl.InvalidOption, "localeMatcher", "bad", "en-US")
	testcontract.AssertOptionExpected(t, err, `one of "lookup", "best fit"`)
}

func TestNumberLocaleWithExplicitScript(t *testing.T) {
	t.Parallel()
	f, err := New("und-Arab-FR", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.ResolvedOptions().Locale.String(); got != "ar" {
		t.Fatalf("locale = %q, want ar", got)
	}
}
