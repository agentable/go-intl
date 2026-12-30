package relativetimeformat

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/decimal"
	ecma402nf "github.com/agentable/go-intl/internal/ecma402/numberformat"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/internal/testcontract"
	"github.com/agentable/go-intl/locale"
	"github.com/agentable/go-intl/pluralrules"
)

func TestRelativeTimeFormatResolvedOptionsDefaults(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{})
	if err != nil {
		t.Fatalf("New(en-US) error = %v", err)
	}

	got := format.ResolvedOptions()
	if got.Locale.String() != "en-US" {
		t.Fatalf("ResolvedOptions().Locale = %q, want en-US", got.Locale.String())
	}
	if got.Style != LongStyle {
		t.Fatalf("ResolvedOptions().Style = %q, want %q", got.Style, LongStyle)
	}
	if got.Numeric != NumericAlways {
		t.Fatalf("ResolvedOptions().Numeric = %q, want %q", got.Numeric, NumericAlways)
	}
	if got.NumberingSystem == "" {
		t.Fatal("ResolvedOptions().NumberingSystem is empty")
	}
}

func TestRelativeTimeFormatUnsupportedLocaleFallsBackToDefaultData(t *testing.T) {
	t.Parallel()

	format, err := New("ban", Options{})
	if err != nil {
		t.Fatalf("New(ban) error = %v", err)
	}
	if got := format.ResolvedOptions().Locale.String(); got == "ban" {
		t.Fatalf("ResolvedOptions().Locale = %q, want supported fallback", got)
	}
	if got, err := format.Format(1, Day); err != nil {
		t.Fatalf("Format(1, Day) error = %v", err)
	} else if got == "" {
		t.Fatal("Format(1, Day) returned empty fallback output")
	}
}

func TestRelativeTimeFormatFormatValuePastSecond(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{})
	if err != nil {
		t.Fatalf("New(en-US) error = %v", err)
	}

	got, err := format.Format(-1, Second)
	if err != nil {
		t.Fatalf("Format(-1, Second) error = %v", err)
	}
	if got != "1 second ago" {
		t.Fatalf("Format(-1, Second) = %q, want %q", got, "1 second ago")
	}
}

func TestQuarterStyles(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		style  Style
		suffix string
	}{{LongStyle, " quarters"}, {ShortStyle, " qtrs."}, {NarrowStyle, "q"}} {
		t.Run(string(tc.style), func(t *testing.T) {
			t.Parallel()
			f, err := New("en-US", Options{Style: tc.style})
			if err != nil {
				t.Fatal(err)
			}
			want := []Part{{PartLiteral, "in ", ""}, {PartInteger, "3", Quarter}, {PartLiteral, tc.suffix, ""}}
			for _, unit := range []Unit{Quarter, "quarters"} {
				if got, err := f.Format(3, unit); err != nil || got != "in 3"+tc.suffix {
					t.Errorf("Format(3,%s) = %q, %v, want in 3%s", unit, got, err, tc.suffix)
				}
				if got, err := f.FormatToParts(3, unit); err != nil || !slices.Equal(got, want) {
					t.Errorf("FormatToParts(3,%s) = %v, %v, want %v", unit, got, err, want)
				}
			}
		})
	}
}

func TestSingularUnitAliases(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input Unit
		want  Unit
		ok    bool
	}{
		{input: Second, want: Second, ok: true},
		{input: Unit("seconds"), want: Second, ok: true},
		{input: Minute, want: Minute, ok: true},
		{input: Unit("minutes"), want: Minute, ok: true},
		{input: Hour, want: Hour, ok: true},
		{input: Unit("hours"), want: Hour, ok: true},
		{input: Day, want: Day, ok: true},
		{input: Unit("days"), want: Day, ok: true},
		{input: Week, want: Week, ok: true},
		{input: Unit("weeks"), want: Week, ok: true},
		{input: Month, want: Month, ok: true},
		{input: Unit("months"), want: Month, ok: true},
		{input: Quarter, want: Quarter, ok: true},
		{input: Unit("quarters"), want: Quarter, ok: true},
		{input: Year, want: Year, ok: true},
		{input: Unit("years"), want: Year, ok: true},
		{input: Unit("monthes")},
		{input: Unit("bad")},
	}
	for _, tc := range tests {
		t.Run(string(tc.input), func(t *testing.T) {
			t.Parallel()

			got, _, ok := singularUnit(tc.input)
			if ok != tc.ok {
				t.Fatalf("singularUnit(%q) ok = %v, want %v", tc.input, ok, tc.ok)
			}
			if got != tc.want {
				t.Fatalf("singularUnit(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestRelativeTimeFormatFormatFloatValueFutureDay(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{})
	if err != nil {
		t.Fatalf("New(en-US) error = %v", err)
	}

	got, err := format.Format(1.5, Day)
	if err != nil {
		t.Fatalf("Format(1.5, Day) error = %v", err)
	}
	if got != "in 1.5 days" {
		t.Fatalf("Format(1.5, Day) = %q, want %q", got, "in 1.5 days")
	}
}

func TestRelativeTimeFormatFloatInputUsesNumberValue(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name  string
		input float64
		want  string
	}{
		{name: "integer", input: 1, want: "in 1 day"},
		{name: "fraction", input: 1.5, want: "in 1.5 days"},
		{name: "half expand", input: 1.0005, want: "in 1.001 days"},
		{name: "negative zero", input: math.Copysign(0, -1), want: "0 days ago"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := format.Format(tc.input, Day)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("Format(%v, Day) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestRelativeTimeFormatNumberingSystemOptionLocalizesDigits(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{NumberingSystem: "arab"})
	if err != nil {
		t.Fatalf("New(en-US, numberingSystem=arab) error = %v", err)
	}
	if got := format.ResolvedOptions().NumberingSystem; got != "arab" {
		t.Fatalf("ResolvedOptions().NumberingSystem = %q, want arab", got)
	}

	got, err := format.Format(2, Week)
	if err != nil {
		t.Fatalf("Format(2, Week) error = %v", err)
	}
	if got != "in ٢ weeks" {
		t.Fatalf("Format(2, Week) = %q, want Arabic-Indic digit", got)
	}
}

func TestCompilePatternSetFallsBackToOther(t *testing.T) {
	t.Parallel()

	patterns, err := compilePatternSet(map[string]string{
		"other": "in {0} days",
	})
	if err != nil {
		t.Fatalf("compile relative time pattern set: %v", err)
	}
	if len(patterns[pluralrules.One]) == 0 {
		t.Fatal("compilePatternSet left missing one category empty; want constructor-time other fallback")
	}
	parts := patternParts(patterns[pluralrules.One], Day, []ecma402nf.Part{
		{Type: "integer", Value: "1"},
	})
	if got := partsText(parts); got != "in 1 days" {
		t.Fatalf("fallback pattern text = %q, want in 1 days", got)
	}
}

func TestRelativeTimeFormatNumericAutoLiteral(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{Numeric: NumericAuto})
	if err != nil {
		t.Fatalf("New(en-US) error = %v", err)
	}

	got, err := format.Format(-1, Day)
	if err != nil {
		t.Fatalf("Format(-1, Day) error = %v", err)
	}
	if got != "yesterday" {
		t.Fatalf("Format(-1, Day) = %q, want %q", got, "yesterday")
	}

	parts, err := format.FormatToParts(-1, Day)
	if err != nil {
		t.Fatalf("FormatToParts(-1, Day) error = %v", err)
	}
	if len(parts) != 1 || parts[0].Type != PartLiteral || parts[0].Value != "yesterday" || parts[0].Unit != "" {
		t.Fatalf("FormatToParts(-1, Day) = %#v, want literal yesterday without unit", parts)
	}
}

func TestRelativeTimeFormatNumericAutoNegativeZeroLiteral(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{Numeric: NumericAuto})
	if err != nil {
		t.Fatalf("New(en-US) error = %v", err)
	}

	value := math.Copysign(0, -1)
	got, err := format.Format(value, Day)
	if err != nil {
		t.Fatalf("Format(-0, Day) error = %v", err)
	}
	if got != "today" {
		t.Fatalf("Format(-0, Day) = %q, want %q", got, "today")
	}

	parts, err := format.FormatToParts(value, Day)
	if err != nil {
		t.Fatalf("FormatToParts(-0, Day) error = %v", err)
	}
	if len(parts) != 1 || parts[0].Type != PartLiteral || parts[0].Value != "today" || parts[0].Unit != "" {
		t.Fatalf("FormatToParts(-0, Day) = %#v, want literal today without unit", parts)
	}
}

func TestRelativeTimeFormatFormatValueToParts(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{})
	if err != nil {
		t.Fatalf("New(en-US) error = %v", err)
	}

	got, err := format.FormatToParts(-1, Second)
	if err != nil {
		t.Fatalf("FormatToParts(-1, Second) error = %v", err)
	}
	want := []Part{
		{Type: PartInteger, Value: "1", Unit: Second},
		{Type: PartLiteral, Value: " second ago"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("FormatToParts(-1, Second) = %#v, want %#v", got, want)
	}

	got, err = format.FormatToParts(1.5, Day)
	if err != nil {
		t.Fatalf("FormatToParts(1.5, Day) error = %v", err)
	}
	want = []Part{
		{Type: PartLiteral, Value: "in "},
		{Type: PartInteger, Value: "1", Unit: Day},
		{Type: PartDecimal, Value: ".", Unit: Day},
		{Type: PartFraction, Value: "5", Unit: Day},
		{Type: PartLiteral, Value: " days"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("FormatToParts(1.5, Day) = %#v, want %#v", got, want)
	}
}

func TestRelativeTimeFormatFormatEqualsAppendAndParts(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{Numeric: NumericAuto})
	if err != nil {
		t.Fatalf("New(en-US) error = %v", err)
	}
	for _, tc := range []struct {
		value float64
		unit  Unit
	}{
		{-1, Second},
		{-1, Day},
		{2, Week},
		{float64(uint64(math.MaxUint64)), Year},
		{1.5, Day},
		{math.Copysign(0, -1), Day},
	} {
		got, err := format.Format(tc.value, tc.unit)
		if err != nil {
			t.Fatalf("Format(%v, %s) error = %v", tc.value, tc.unit, err)
		}
		app, err := format.AppendFormat(nil, tc.value, tc.unit)
		if err != nil || string(app) != got {
			t.Fatalf("AppendFormat(%v, %s) = %q, %v; want %q", tc.value, tc.unit, app, err, got)
		}
		parts, err := format.FormatToParts(tc.value, tc.unit)
		if err != nil {
			t.Fatalf("FormatToParts(%v, %s) error = %v", tc.value, tc.unit, err)
		}
		if text := partsText(parts); text != got {
			t.Fatalf("joined parts = %q, want %q", text, got)
		}
	}
}

func partsText(parts []Part) string {
	var b strings.Builder
	for _, part := range parts {
		b.WriteString(part.Value)
	}
	return b.String()
}

func TestSupportedLocalesOf(t *testing.T) {
	t.Parallel()

	requested := locale.List{intltest.Locale(t, "fr-FR"), intltest.Locale(t, "en-US"), intltest.Locale(t, "zh-Hans-CN")}
	got, err := SupportedLocalesOf(requested, intl.Lookup)
	if err != nil {
		t.Fatalf("SupportedLocalesOf() error = %v", err)
	}
	testcontract.AssertLocaleListStrings(t, "SupportedLocalesOf()", got, []string{"fr-FR", "en-US", "zh-Hans-CN"})
}

func TestRelativeTimeFormatErrors(t *testing.T) {
	t.Parallel()

	constructorErrors := []struct {
		name         string
		options      Options
		wantName     string
		wantValue    string
		wantExpected string
	}{
		{
			name:         "style",
			options:      Options{Style: Style("bad")},
			wantName:     "style",
			wantValue:    "bad",
			wantExpected: `one of "long", "short", "narrow"`,
		},
		{
			name:         "locale matcher",
			options:      Options{LocaleMatcher: intl.LocaleMatcher("bad")},
			wantName:     "localeMatcher",
			wantValue:    "bad",
			wantExpected: `one of "lookup", "best fit"`,
		},
		{
			name:         "numeric",
			options:      Options{Numeric: Numeric("bad")},
			wantName:     "numeric",
			wantValue:    "bad",
			wantExpected: `one of "always", "auto"`,
		},
		{
			name:         "numbering system",
			options:      Options{NumberingSystem: "bad!"},
			wantName:     "numberingSystem",
			wantValue:    "bad!",
			wantExpected: "a Unicode locale extension type",
		},
	}
	for _, tc := range constructorErrors {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := New("en-US", tc.options)
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("New(%s) error = %v, want intl.ErrInvalidOption", tc.name, err)
			}
			testcontract.AssertOptionError(t, err, "relativetimeformat", intl.InvalidOption, tc.wantName, tc.wantValue, "en-US")
			testcontract.AssertOptionExpected(t, err, tc.wantExpected)
		})
	}

	format, err := New("en-US", Options{})
	if err != nil {
		t.Fatalf("New(en-US) error = %v", err)
	}
	if _, err := format.Format(1, Unit("bad")); !errors.Is(err, intl.ErrInvalidValue) {
		t.Fatalf("Format(invalid unit) error = %v, want intl.ErrInvalidValue", err)
	} else {
		testcontract.AssertIntlError(t, err, intl.InvalidValue, "relativetimeformat", "unit", "bad", format.ResolvedOptions().Locale.String())
		testcontract.AssertErrorExpected(t, err, `one of "second", "minute", "hour", "day", "week", "month", "quarter", "year", or their plural forms`)
	}
	if _, err := format.FormatToParts(math.Inf(1), "bad"); !errors.Is(err, intl.ErrInvalidValue) || !errors.Is(err, decimal.ErrInvalidDecimal) {
		t.Fatalf("FormatToParts(+Inf) error = %v, want intl.ErrInvalidValue and ErrInvalidDecimal", err)
	} else {
		testcontract.AssertIntlError(t, err, intl.InvalidValue, "relativetimeformat", "value", "+Inf", format.ResolvedOptions().Locale.String())
		testcontract.AssertErrorExpected(t, err, "a finite number")
	}
	if _, err := format.Format(math.NaN(), "bad"); !errors.Is(err, intl.ErrInvalidValue) || !errors.Is(err, decimal.ErrInvalidDecimal) {
		t.Fatalf("Format(NaN) error = %v, want intl.ErrInvalidValue and ErrInvalidDecimal", err)
	} else {
		testcontract.AssertIntlError(t, err, intl.InvalidValue, "relativetimeformat", "value", "NaN", format.ResolvedOptions().Locale.String())
		testcontract.AssertErrorExpected(t, err, "a finite number")
	}
	for _, tc := range []struct {
		value       float64
		name, input string
	}{{1, "unit", "bad"}, {math.Inf(1), "value", "+Inf"}} {
		buf, err := format.AppendFormat([]byte(">"), tc.value, "bad")
		if !errors.Is(err, intl.ErrInvalidValue) || string(buf) != ">" {
			t.Fatalf("AppendFormat(%v, bad) = %q, %v", tc.value, buf, err)
		}
		testcontract.AssertIntlError(t, err, intl.InvalidValue, "relativetimeformat", tc.name, tc.input, "en-US")
		if got, err := format.AppendFormat(buf, 1, Day); err != nil || string(got) != ">in 1 day" {
			t.Errorf("AppendFormat after %s failure = %q, %v", tc.name, got, err)
		}
	}
	_, err = SupportedLocalesOf(nil, intl.LocaleMatcher("bad"))
	if !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("SupportedLocalesOf(invalid matcher) error = %v, want intl.ErrInvalidOption", err)
	}
	testcontract.AssertOptionError(t, err, "relativetimeformat", intl.InvalidOption, "localeMatcher", "bad", "en")
	testcontract.AssertOptionExpected(t, err, `one of "lookup", "best fit"`)
}

func TestRelativeTimeFormatConstructorOptionOrder(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name          string
		opts          Options
		option, value string
	}{
		{"matcher before numbering", Options{LocaleMatcher: intl.LocaleMatcher("bad"), NumberingSystem: "bad!", Style: Style("bad")}, "localeMatcher", "bad"},
		{"numbering before style", Options{NumberingSystem: "bad!", Style: Style("bad")}, "numberingSystem", "bad!"},
		{"numbering before numeric", Options{NumberingSystem: "bad!", Numeric: Numeric("bad")}, "numberingSystem", "bad!"},
		{"style before numeric", Options{Style: Style("bad"), Numeric: Numeric("bad")}, "style", "bad"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := New("en", tc.opts)
			if !errors.Is(err, intl.ErrInvalidOption) {
				t.Fatalf("error = %v, want ErrInvalidOption", err)
			}
			testcontract.AssertOptionError(t, err, "relativetimeformat", intl.InvalidOption, tc.option, tc.value, "en")
		})
	}
}
