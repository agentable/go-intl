package pluralrules

import (
	"errors"
	"slices"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/internal/testcontract"
	"github.com/agentable/go-intl/locale"
)

func TestPluralRulesMinimumFractionDigitsAffectsSelection(t *testing.T) {
	t.Parallel()

	rules, err := New("en", Options{MinimumFractionDigits: new(2)})
	if err != nil {
		t.Fatal(err)
	}
	if got := rules.SelectInt(1); got != Other {
		t.Fatalf("SelectInt(1) = %s, want other", got)
	}
}

func TestPluralRulesMinimumSignificantDigitsDefaultsMaximum(t *testing.T) {
	t.Parallel()

	rules, err := New("en", Options{MinimumSignificantDigits: 2})
	if err != nil {
		t.Fatal(err)
	}
	if got := rules.SelectInt(1); got != Other {
		t.Fatalf("SelectInt(1) = %s, want %s when minimumSignificantDigits formats 1 as 1.0", got, Other)
	}

	resolved := rules.ResolvedOptions()
	if resolved.MinimumSignificantDigits != 2 || resolved.MaximumSignificantDigits != 21 {
		t.Fatalf("ResolvedOptions() significant digits = %d/%d, want 2/21", resolved.MinimumSignificantDigits, resolved.MaximumSignificantDigits)
	}
}

func TestPluralRulesDigitOptionsAffectOperands(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		opts Options
		in   float64
		want Category
	}{
		{name: "maximum fraction rounds to one", opts: Options{MaximumFractionDigits: new(0)}, in: 1.4, want: One},
		{name: "maximum fraction rounds away from one", opts: Options{MaximumFractionDigits: new(0)}, in: 1.5, want: Other},
		{name: "minimum integer digits keeps numeric value", opts: Options{MinimumIntegerDigits: 2}, in: 1, want: One},
		{name: "significant digits share numberformat rounding", opts: Options{MinimumSignificantDigits: 1, MaximumSignificantDigits: 1}, in: 1.5, want: Other},
		{name: "rounding mode truncates toward one", opts: Options{MaximumFractionDigits: new(0), RoundingMode: TruncRoundingMode}, in: 1.9, want: One},
		{name: "rounding mode half trunc resolves tie toward one", opts: Options{MaximumFractionDigits: new(0), RoundingMode: HalfTruncRoundingMode}, in: 1.5, want: One},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			rules, err := New("en", tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			got := rules.SelectFloat(tc.in)
			if got != tc.want {
				t.Fatalf("SelectFloat(%v) = %s, want %s", tc.in, got, tc.want)
			}
		})
	}
}

func TestPluralRulesInvalidDigitOptions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		opts         Options
		wantName     string
		wantValue    string
		wantExpected string
	}{
		{name: "minimum integer digits negative", opts: Options{MinimumIntegerDigits: -1}, wantName: "minimumIntegerDigits", wantValue: "-1"},
		{name: "minimum integer digits high", opts: Options{MinimumIntegerDigits: 22}, wantName: "minimumIntegerDigits", wantValue: "22"},
		{name: "minimum fraction digits low", opts: Options{MinimumFractionDigits: new(-1)}, wantName: "minimumFractionDigits", wantValue: "-1"},
		{name: "maximum fraction digits high", opts: Options{MaximumFractionDigits: new(101)}, wantName: "maximumFractionDigits", wantValue: "101"},
		{
			name:         "maximum less than minimum",
			opts:         Options{MinimumFractionDigits: new(2), MaximumFractionDigits: new(1)},
			wantName:     "maximumFractionDigits",
			wantValue:    "1",
			wantExpected: "greater than or equal to minimumFractionDigits",
		},
		{name: "bad notation", opts: Options{Notation: Notation("bad")}, wantName: "notation", wantValue: "bad"},
		{name: "bad compact display", opts: Options{CompactDisplay: CompactDisplay("bad")}, wantName: "compactDisplay", wantValue: "bad"},
		{name: "bad type", opts: Options{Type: Type("bad")}, wantName: "type", wantValue: "bad"},
		{name: "bad rounding mode", opts: Options{RoundingMode: RoundingMode("bankers")}, wantName: "roundingMode", wantValue: "bankers"},
		{name: "bad rounding priority", opts: Options{RoundingPriority: RoundingPriority("bad")}, wantName: "roundingPriority", wantValue: "bad"},
		{name: "bad trailing zero display", opts: Options{TrailingZeroDisplay: TrailingZeroDisplay("bad")}, wantName: "trailingZeroDisplay", wantValue: "bad"},
		{name: "bad rounding increment", opts: Options{RoundingIncrement: 3}, wantName: "roundingIncrement", wantValue: "3"},
		{
			name:     "unequal increment bounds",
			opts:     Options{RoundingIncrement: 5, MaximumFractionDigits: new(2)},
			wantName: "roundingIncrement", wantValue: "5",
			wantExpected: "equal minimumFractionDigits and maximumFractionDigits when roundingIncrement is not 1",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := New("en", tc.opts)
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("New() error = %v, want intl.ErrInvalidOption", err)
			}
			testcontract.AssertOptionError(t, err, "pluralrules", intl.InvalidOption, tc.wantName, tc.wantValue, "en")
			if tc.wantExpected != "" {
				testcontract.AssertOptionExpected(t, err, tc.wantExpected)
			}
		})
	}
}

func TestPluralRulesResolvedOptions(t *testing.T) {
	t.Parallel()

	rules, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	got := rules.ResolvedOptions()
	if got.MinimumFractionDigits == nil || got.MaximumFractionDigits == nil ||
		got.Locale.String() != "en" || got.Type != Cardinal ||
		*got.MinimumFractionDigits != 0 || *got.MaximumFractionDigits != 3 || got.MinimumIntegerDigits != 1 {
		t.Fatalf("ResolvedOptions() = %#v", got)
	}
	if got.Notation != StandardNotation || got.RoundingIncrement != 1 || got.RoundingMode != HalfExpandRoundingMode || got.RoundingPriority != AutoRoundingPriority || got.TrailingZeroDisplay != AutoTrailingZeroDisplay {
		t.Fatalf("ResolvedOptions() rounding surface = %#v", got)
	}
	if got.CompactDisplay != "" {
		t.Fatalf("ResolvedOptions().CompactDisplay = %q, want empty for standard notation", got.CompactDisplay)
	}
	if !slices.Equal(got.PluralCategories, []Category{One, Other}) {
		t.Fatalf("PluralCategories = %#v", got.PluralCategories)
	}
}

func TestPluralRulesRoundingIncrementDefaults(t *testing.T) {
	t.Parallel()
	rules, err := New("en", Options{RoundingIncrement: 5})
	if err != nil {
		t.Fatal(err)
	}
	resolved := rules.ResolvedOptions()
	if resolved.MinimumFractionDigits == nil || resolved.MaximumFractionDigits == nil ||
		*resolved.MinimumFractionDigits != 0 || *resolved.MaximumFractionDigits != 0 {
		t.Fatalf("fraction digits = %v/%v, want 0/0", resolved.MinimumFractionDigits, resolved.MaximumFractionDigits)
	}
}

func TestPluralRuleTypeString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		typ  Type
		want string
	}{
		{name: "zero defaults to cardinal", want: "cardinal"},
		{name: "cardinal", typ: Cardinal, want: "cardinal"},
		{name: "ordinal", typ: Ordinal, want: "ordinal"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.typ.String(); got != tc.want {
				t.Fatalf("%q.String() = %q, want %q", tc.typ, got, tc.want)
			}
		})
	}
}

func TestPluralRulesResolvedOptionsPluralCategoriesAreCallerOwned(t *testing.T) {
	t.Parallel()

	rules, err := New("en", Options{})
	if err != nil {
		t.Fatal(err)
	}
	first := rules.ResolvedOptions()
	if !slices.Equal(first.PluralCategories, []Category{One, Other}) {
		t.Fatalf("PluralCategories = %#v, want [one other]", first.PluralCategories)
	}

	first.PluralCategories[0] = Zero

	if got := rules.ResolvedOptions().PluralCategories; !slices.Equal(got, []Category{One, Other}) {
		t.Fatalf("PluralCategories after caller mutation = %#v, want [one other]", got)
	}
}

func TestPluralRulesResolvedOptionsOmitsCompactDisplayForStandardNotation(t *testing.T) {
	t.Parallel()

	rules, err := New("en", Options{CompactDisplay: LongCompactDisplay})
	if err != nil {
		t.Fatal(err)
	}
	if got := rules.ResolvedOptions().CompactDisplay; got != "" {
		t.Fatalf("ResolvedOptions().CompactDisplay = %q, want empty when notation is standard", got)
	}
}

func TestPluralRulesResolvedOptionsSignificantDigits(t *testing.T) {
	t.Parallel()

	rules, err := New("en", Options{
		Notation:                 CompactNotation,
		CompactDisplay:           LongCompactDisplay,
		MinimumSignificantDigits: 2,
		MaximumSignificantDigits: 4,
		RoundingMode:             HalfEvenRoundingMode,
		RoundingPriority:         MorePrecisionRoundingPriority,
		TrailingZeroDisplay:      StripIfIntegerTrailingZeroDisplay,
	})
	if err != nil {
		t.Fatal(err)
	}
	got := rules.ResolvedOptions()
	if got.Notation != CompactNotation || got.CompactDisplay != LongCompactDisplay ||
		got.MinimumSignificantDigits != 2 || got.MaximumSignificantDigits != 4 {
		t.Fatalf("ResolvedOptions() = %#v", got)
	}
	if got.MinimumFractionDigits == nil || got.MaximumFractionDigits == nil ||
		*got.MinimumFractionDigits != 0 || *got.MaximumFractionDigits != 3 {
		t.Fatalf("ResolvedOptions() fraction digits = %v/%v, want 0/3", got.MinimumFractionDigits, got.MaximumFractionDigits)
	}
	if got.RoundingMode != HalfEvenRoundingMode || got.RoundingPriority != MorePrecisionRoundingPriority || got.TrailingZeroDisplay != StripIfIntegerTrailingZeroDisplay {
		t.Fatalf("ResolvedOptions() rounding options = %#v", got)
	}
}

func TestPluralRulesResolvedOptionsRoundingPriorityProjectsAllResolvedDigitSlots(t *testing.T) {
	t.Parallel()

	rules, err := New("en", Options{
		MaximumFractionDigits: new(2),
		RoundingPriority:      MorePrecisionRoundingPriority,
	})
	if err != nil {
		t.Fatal(err)
	}
	got := rules.ResolvedOptions()
	if got.MinimumFractionDigits == nil || got.MaximumFractionDigits == nil ||
		*got.MinimumFractionDigits != 0 || *got.MaximumFractionDigits != 2 {
		t.Fatalf("ResolvedOptions() fraction digits = %v/%v, want 0/2", got.MinimumFractionDigits, got.MaximumFractionDigits)
	}
	if got.MinimumSignificantDigits != 1 || got.MaximumSignificantDigits != 21 {
		t.Fatalf("ResolvedOptions() significant digits = %d/%d, want 1/21", got.MinimumSignificantDigits, got.MaximumSignificantDigits)
	}
	if got.RoundingPriority != MorePrecisionRoundingPriority {
		t.Fatalf("ResolvedOptions().RoundingPriority = %q, want %q", got.RoundingPriority, MorePrecisionRoundingPriority)
	}
}

func TestPluralRulesResolvedOptionsPrecisionPriorityDigitSlotMatrix(t *testing.T) {
	t.Parallel()

	for _, priority := range []RoundingPriority{MorePrecisionRoundingPriority, LessPrecisionRoundingPriority} {
		for _, tc := range []struct {
			name                           string
			opts                           Options
			minFrac, maxFrac               int
			minSignificant, maxSignificant int
		}{
			{name: "defaults", minFrac: 0, maxFrac: 3, minSignificant: 1, maxSignificant: 21},
			{name: "fraction only", opts: Options{MinimumFractionDigits: new(2), MaximumFractionDigits: new(4)}, minFrac: 2, maxFrac: 4, minSignificant: 1, maxSignificant: 21},
			{name: "significant only", opts: Options{MinimumSignificantDigits: 3, MaximumSignificantDigits: 5}, minFrac: 0, maxFrac: 3, minSignificant: 3, maxSignificant: 5},
			{name: "both", opts: Options{MinimumFractionDigits: new(2), MaximumFractionDigits: new(4), MinimumSignificantDigits: 3, MaximumSignificantDigits: 5}, minFrac: 2, maxFrac: 4, minSignificant: 3, maxSignificant: 5},
		} {
			t.Run(string(priority)+"/"+tc.name, func(t *testing.T) {
				t.Parallel()

				tc.opts.RoundingPriority = priority
				rules, err := New("en", tc.opts)
				if err != nil {
					t.Fatal(err)
				}
				got := rules.ResolvedOptions()
				if got.MinimumFractionDigits == nil || got.MaximumFractionDigits == nil {
					t.Fatalf("ResolvedOptions() fraction slots = %#v, want non-nil", got)
				}
				if *got.MinimumFractionDigits != tc.minFrac || *got.MaximumFractionDigits != tc.maxFrac ||
					got.MinimumSignificantDigits != tc.minSignificant || got.MaximumSignificantDigits != tc.maxSignificant {
					t.Fatalf("ResolvedOptions() digit slots = %d/%d/%d/%d, want %d/%d/%d/%d",
						*got.MinimumFractionDigits, *got.MaximumFractionDigits, got.MinimumSignificantDigits, got.MaximumSignificantDigits,
						tc.minFrac, tc.maxFrac, tc.minSignificant, tc.maxSignificant)
				}
			})
		}
	}
}

func TestPluralRulesResolvedOptionsArabicCategories(t *testing.T) {
	t.Parallel()

	rules, err := New("ar", Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := []Category{Zero, One, Two, Few, Many, Other}
	if got := rules.ResolvedOptions().PluralCategories; !slices.Equal(got, want) {
		t.Fatalf("PluralCategories = %#v, want %#v", got, want)
	}
}

func TestPluralRulesKeepsDataLocaleSeparateFromResolvedLocale(t *testing.T) {
	t.Parallel()

	rules, err := New("zh-HK", Options{LocaleMatcher: intl.Lookup})
	if err != nil {
		t.Fatal(err)
	}
	if got := rules.ResolvedOptions().Locale.String(); got != "zh-HK" {
		t.Fatalf("ResolvedOptions().Locale = %q, want zh-HK", got)
	}
	if rules.dataLocale != "zh-Hant-HK" {
		t.Fatalf("PluralRules dataLocale = %q, want zh-Hant-HK", rules.dataLocale)
	}
}

func TestPluralRulesBestFitKeepsExactSecondRequest(t *testing.T) {
	t.Parallel()

	requested := locale.MustParseList("qaa", "en-US-u-nu-thai")
	rules, err := NewForLocales(requested, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := rules.ResolvedOptions().Locale.String(); got != "en-US" {
		t.Fatalf("ResolvedOptions().Locale = %q, want en-US", got)
	}

	// The best-fit profile also supports qaa through a distant fallback.
	// Filtering preserves each accepted request, including its extension.
	got, err := SupportedLocalesOf(requested, intl.BestFit)
	if err != nil {
		t.Fatal(err)
	}
	testcontract.AssertLocaleListStrings(t, "SupportedLocalesOf()", got, []string{"qaa", "en-US-u-nu-thai"})
}

func TestSupportedLocalesOf(t *testing.T) {
	t.Parallel()

	requested := locale.List{intltest.Locale(t, "de-DE"), intltest.Locale(t, "fr-FR"), intltest.Locale(t, "en-US")}
	got, err := SupportedLocalesOf(requested, intl.Lookup)
	if err != nil {
		t.Fatalf("SupportedLocalesOf() error = %v", err)
	}
	testcontract.AssertLocaleListStrings(t, "SupportedLocalesOf()", got, []string{"de-DE", "fr-FR", "en-US"})
}

func TestSupportedLocalesOfErrors(t *testing.T) {
	t.Parallel()

	requested := locale.List{intltest.Locale(t, "en-US")}
	_, err := SupportedLocalesOf(requested, intl.LocaleMatcher("bad"))
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("SupportedLocalesOf(invalid matcher) error = %v, want intl.ErrInvalidOption", err)
	}
	testcontract.AssertOptionError(t, err, "pluralrules", intl.InvalidOption, "localeMatcher", "bad", "en-US")
	testcontract.AssertOptionExpected(t, err, `one of "lookup", "best fit"`)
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
				if got, want := f.SelectInt(value), control.SelectInt(value); got != want {
					t.Fatalf("%v: got %v, want %v", digits, got, want)
				}
			}
		}
	}
}

func TestPluralRulesCompactDisplayPrecedesDigits(t *testing.T) {
	t.Parallel()
	_, err := New("en", Options{CompactDisplay: CompactDisplay("bad"), MinimumIntegerDigits: -1})
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("error = %v, want ErrInvalidOption", err)
	}
	testcontract.AssertOptionError(t, err, "pluralrules", intl.InvalidOption, "compactDisplay", "bad", "en")
}
