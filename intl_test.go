package intl_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/datetimeformat"
	"github.com/agentable/go-intl/decimal"
	"github.com/agentable/go-intl/displaynames"
	"github.com/agentable/go-intl/durationformat"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/internal/testcontract"
	"github.com/agentable/go-intl/listformat"
	"github.com/agentable/go-intl/locale"
	"github.com/agentable/go-intl/numberformat"
	"github.com/agentable/go-intl/pluralrules"
	"github.com/agentable/go-intl/relativetimeformat"
)

func TestLocaleCanonicalize(t *testing.T) {
	t.Parallel()

	enUS := intltest.Locale(t, "en-us")
	enUSAgain := intltest.Locale(t, "en-US")
	zh := intltest.Locale(t, "zh-hans-cn-u-nu-latn")

	got := locale.Canonicalize(locale.List{enUS, enUSAgain, zh})
	want := locale.List{enUS, zh}
	if len(got) != len(want) {
		t.Fatalf("locale.Canonicalize() length = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].String() != want[i].String() {
			t.Fatalf("locale.Canonicalize()[%d] = %q, want %q", i, got[i].String(), want[i].String())
		}
	}
}

func TestSupportedValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		values func() []string
		want   string
	}{
		{"calendar", datetimeformat.SupportedCalendars, "iso8601"},
		{"currency", numberformat.SupportedCurrencies, "USD"},
		{"numberingSystem", numberformat.SupportedNumberingSystems, "arab"},
		{"timeZone", datetimeformat.SupportedTimeZones, "America/New_York"},
		{"unit", numberformat.SupportedUnits, "meter"},
	}
	for _, tt := range tests {
		got := tt.values()
		testcontract.AssertStringSliceContainsAll(t, tt.name+" supported values", got, tt.want)
		testcontract.AssertStringSliceSortedUnique(t, tt.name, got)
	}
}

func TestSupportedNumberingSystemsECMA402SimpleDigits(t *testing.T) {
	t.Parallel()

	got := numberformat.SupportedNumberingSystems()
	testcontract.AssertStringSliceContainsAll(t, "SupportedNumberingSystems()", got,
		"adlm", "arab", "arabext", "beng", "deva", "fullwide", "hanidec", "latn", "thai",
	)
}

func TestSupportedCalendarsMatchActiveDateTimeFormat(t *testing.T) {
	t.Parallel()

	got := datetimeformat.SupportedCalendars()
	want := []string{"gregory", "iso8601"}
	if !slices.Equal(got, want) {
		t.Fatalf("SupportedCalendars() = %v, want %v", got, want)
	}

	for _, calendar := range got {
		format, err := datetimeformat.New("en-US", datetimeformat.Options{Calendar: calendar, TimeZone: "UTC"})
		if err != nil {
			t.Fatalf("datetimeformat.New(calendar=%q) error = %v, want advertised calendar accepted", calendar, err)
		}
		if resolved := format.ResolvedOptions().Calendar; resolved != calendar {
			t.Fatalf("datetimeformat.New(calendar=%q) resolved calendar = %q, want %q", calendar, resolved, calendar)
		}
	}

	for _, tc := range []struct {
		name    string
		tag     string
		options datetimeformat.Options
	}{
		{
			name:    "buddhist option",
			tag:     "en-US",
			options: datetimeformat.Options{Calendar: "buddhist"},
		},
		{
			name:    "buddhist locale",
			tag:     "en-US-u-ca-buddhist",
			options: datetimeformat.Options{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			tc.options.TimeZone = "UTC"
			format, err := datetimeformat.New(tc.tag, tc.options)
			if err != nil {
				t.Fatalf("datetimeformat.New() error = %v", err)
			}
			if got := format.ResolvedOptions().Calendar; got != "gregory" {
				t.Fatalf("datetimeformat.New() resolved calendar = %q, want gregory fallback", got)
			}
		})
	}

	supported, err := datetimeformat.SupportedLocalesOf(intltest.LocaleList(t, "en-US-u-ca-buddhist", "en-US-u-ca-iso8601", "en-US-u-ca-gregory", "en-US"), "")
	if err != nil {
		t.Fatalf("datetimeformat.SupportedLocalesOf() error = %v", err)
	}
	testcontract.AssertLocaleListStrings(t, "datetimeformat.SupportedLocalesOf()", supported, []string{"en-US-u-ca-buddhist", "en-US-u-ca-iso8601", "en-US-u-ca-gregory", "en-US"})
}

func TestRootErrorSentinelsClassifyFormatterErrors(t *testing.T) {
	t.Parallel()

	if _, err := numberformat.New("en-US", numberformat.Options{Style: numberformat.Style("bad")}); !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("numberformat.New(invalid style) error = %v, want root intl.ErrInvalidOption", err)
	}

	if _, err := datetimeformat.New("en-US", datetimeformat.Options{TimeZone: "Mars/Olympus"}); !errors.Is(err, intl.ErrInvalidOption) {
		t.Fatalf("datetimeformat.New(invalid timeZone) error = %v, want root intl.ErrInvalidOption", err)
	}

	dn, err := displaynames.New("en-US", displaynames.Language, displaynames.Options{})
	if err != nil {
		t.Fatalf("displaynames.New() error = %v", err)
	}
	if _, _, err := dn.Of("bad_code"); !errors.Is(err, intl.ErrInvalidValue) {
		t.Fatalf("displaynames.Of(invalid code) error = %v, want root intl.ErrInvalidValue", err)
	}

	if _, err := decimal.Parse("not a number"); !errors.Is(err, intl.ErrInvalidValue) {
		t.Fatalf("decimal.Parse(invalid) error = %v, want root intl.ErrInvalidValue", err)
	} else {
		testcontract.AssertIntlError(t, err, intl.InvalidValue, "decimal", "value", "not a number", "")
		testcontract.AssertErrorExpected(t, err, "an Intl numeric string (decimal, binary, octal, hexadecimal, or Infinity), or NaN")
	}
}

func TestRoundingIncrementValidation(t *testing.T) {
	t.Parallel()

	requested := locale.MustParseList("qaa", "en-US")
	for _, tc := range []struct {
		name         string
		opts         numberformat.Options
		field, value string
		conflict     bool
	}{
		{name: "significant digits", opts: numberformat.Options{RoundingIncrement: 5, MaximumSignificantDigits: 2}, field: "roundingIncrement", value: "5", conflict: true},
		{name: "more precision", opts: numberformat.Options{RoundingIncrement: 5, RoundingPriority: numberformat.MorePrecisionRoundingPriority}, field: "roundingIncrement", value: "5", conflict: true},
		{name: "less precision", opts: numberformat.Options{RoundingIncrement: 5, RoundingPriority: numberformat.LessPrecisionRoundingPriority}, field: "roundingIncrement", value: "5", conflict: true},
		{name: "compact defaults", opts: numberformat.Options{RoundingIncrement: 5, Notation: numberformat.CompactNotation}, field: "roundingIncrement", value: "5", conflict: true},
		{name: "unequal bounds", opts: numberformat.Options{RoundingIncrement: 5, MaximumFractionDigits: new(2)}, field: "roundingIncrement", value: "5"},
		{name: "invalid increment first", opts: numberformat.Options{RoundingIncrement: 3, MaximumSignificantDigits: 2}, field: "roundingIncrement", value: "3"},
		{name: "invalid digits first", opts: numberformat.Options{RoundingIncrement: 5, MaximumFractionDigits: new(101), RoundingPriority: numberformat.MorePrecisionRoundingPriority}, field: "maximumFractionDigits", value: "101"},
		{name: "standard defaults", opts: numberformat.Options{RoundingIncrement: 5}},
		{name: "compact zero", opts: numberformat.Options{RoundingIncrement: 5, Notation: numberformat.CompactNotation, MaximumFractionDigits: new(0)}},
		{name: "fixed bounds", opts: numberformat.Options{RoundingIncrement: 5, MinimumFractionDigits: new(2), MaximumFractionDigits: new(2)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			check := func(owner, loc string, nilInstance bool, err error) {
				t.Helper()
				if tc.field == "" {
					if nilInstance || err != nil {
						t.Fatalf("%s(%s) failed: %v", owner, loc, err)
					}
					return
				}
				if !nilInstance || err == nil {
					t.Fatalf("%s(%s) must return nil and an error, got %v", owner, loc, err)
				}
				wrapped := fmt.Errorf("receipt: %w", err)
				if !errors.Is(wrapped, intl.ErrInvalidOption) || errors.Is(wrapped, intl.ErrRoundingTypeConflict) != tc.conflict {
					t.Fatalf("%s(%s) = %v, want invalid option with rounding conflict %t", owner, loc, err, tc.conflict)
				}
				testcontract.AssertIntlError(t, wrapped, intl.InvalidOption, owner, tc.field, tc.value, loc)
			}

			format, err := numberformat.New("", tc.opts)
			check("numberformat", "en", format == nil, err)
			format, err = numberformat.NewForLocales(requested, tc.opts)
			check("numberformat", "qaa", format == nil, err)

			opts := pluralrules.Options{
				RoundingIncrement:        tc.opts.RoundingIncrement,
				RoundingPriority:         pluralrules.RoundingPriority(tc.opts.RoundingPriority),
				Notation:                 pluralrules.Notation(tc.opts.Notation),
				MinimumFractionDigits:    tc.opts.MinimumFractionDigits,
				MaximumFractionDigits:    tc.opts.MaximumFractionDigits,
				MaximumSignificantDigits: tc.opts.MaximumSignificantDigits,
			}
			rules, err := pluralrules.New("", opts)
			check("pluralrules", "en", rules == nil, err)
			rules, err = pluralrules.NewForLocales(requested, opts)
			check("pluralrules", "qaa", rules == nil, err)
		})
	}
}

func TestRootErrorTextTeachesWithoutAbstractOperationNames(t *testing.T) {
	t.Parallel()

	displayNames, err := displaynames.New("en-US", displaynames.Language, displaynames.Options{})
	if err != nil {
		t.Fatal(err)
	}
	_, _, displayNameErr := displayNames.Of("bad_code")

	relative, err := relativetimeformat.New("en-US", relativetimeformat.Options{})
	if err != nil {
		t.Fatal(err)
	}
	_, relativeErr := relative.Format(1, relativetimeformat.Unit("bad"))

	duration, err := durationformat.New("en-US", durationformat.Options{})
	if err != nil {
		t.Fatal(err)
	}
	_, durationErr := duration.Format(durationformat.Duration{Hours: 1, Minutes: -1})

	tests := []struct {
		name string
		err  error
	}{
		{name: "numberformat", err: errorFrom(func() (*numberformat.NumberFormat, error) {
			return numberformat.New("en-US", numberformat.Options{Style: numberformat.Style("bad")})
		})},
		{name: "locale parse", err: errorFrom(func() (locale.Locale, error) {
			return locale.Parse("bad_locale")
		})},
		{name: "locale options", err: errorFrom(func() (locale.Locale, error) {
			return locale.New("en", locale.Options{HourCycle: "bad"})
		})},
		{name: "datetimeformat", err: errorFrom(func() (*datetimeformat.DateTimeFormat, error) {
			return datetimeformat.New("en-US", datetimeformat.Options{Calendar: "bad!"})
		})},
		{name: "pluralrules", err: errorFrom(func() (*pluralrules.PluralRules, error) {
			return pluralrules.New("en-US", pluralrules.Options{Type: pluralrules.Type("bad")})
		})},
		{name: "listformat", err: errorFrom(func() (*listformat.ListFormat, error) {
			return listformat.New("en-US", listformat.Options{Type: listformat.Type("bad")})
		})},
		{name: "displaynames", err: displayNameErr},
		{name: "relativetimeformat", err: relativeErr},
		{name: "durationformat", err: durationErr},
	}
	banned := []string{"GetOption", "PartitionPattern", "ResolveLocale", "FormatNumericToString", "ToIntlMathematicalValue", "ecma402", "decimal:"}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if tt.err == nil {
				t.Fatal("error is nil")
			}
			text := tt.err.Error()
			if !strings.Contains(text, "expected ") || !strings.Contains(text, "; got ") {
				t.Fatalf("error text = %q, want expected/got guidance", text)
			}
			for _, token := range banned {
				if strings.Contains(text, token) {
					t.Fatalf("error text = %q, must not expose abstract operation %q", text, token)
				}
			}
		})
	}
}

func errorFrom[T any](fn func() (T, error)) error {
	_, err := fn()
	return err
}

func TestSupportedValuesReturnIndependentSlices(t *testing.T) {
	t.Parallel()

	testcontract.AssertStringSliceReturnsCopy(t, "SupportedUnits", numberformat.SupportedUnits)
	testcontract.AssertStringSliceSortedUnique(t, "SupportedUnits", numberformat.SupportedUnits())
}

func TestSupportedUnitsMatchECMA402(t *testing.T) {
	t.Parallel()

	got := numberformat.SupportedUnits()
	want := []string{
		"acre", "bit", "byte", "celsius", "centimeter", "day", "degree",
		"fahrenheit", "fluid-ounce", "foot", "gallon", "gigabit", "gigabyte",
		"gram", "hectare", "hour", "inch", "kilobit", "kilobyte", "kilogram",
		"kilometer", "liter", "megabit", "megabyte", "meter", "microsecond",
		"mile", "mile-scandinavian", "milliliter", "millimeter", "millisecond",
		"minute", "month", "nanosecond", "ounce", "percent", "petabyte",
		"pound", "second", "stone", "terabit", "terabyte", "week", "yard",
		"year",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("SupportedUnits() = %v, want %v", got, want)
	}
}

func TestUnknownLocaleIdentityAndFormatterData(t *testing.T) {
	t.Parallel()
	requested, err := locale.ParseList("abcdefgh", "xx-INVALID", "und-Gara")
	if err != nil {
		t.Fatal(err)
	}
	got := locale.Canonicalize(requested)
	for i, want := range []string{"abcdefgh", "xx-invalid", "und-Gara"} {
		if got[i].String() != want {
			t.Fatalf("canonical identity: %s", got[i])
		}
	}
	// Lookup membership asks whether there is data, not whether syntax was accepted.
	supported, err := numberformat.SupportedLocalesOf(requested, intl.Lookup)
	if err != nil || len(supported) != 0 {
		t.Fatalf("unknown identity advertised as supported: %v, %v", supported, err)
	}
	nf, err := numberformat.NewForLocales(requested, numberformat.Options{LocaleMatcher: intl.Lookup})
	if err != nil {
		t.Fatal(err)
	}
	if got := nf.FormatInt(123); got != "123" {
		t.Fatalf("default data fallback: %q", got)
	}
}

func TestConstructorNumberingSystemCanonicalization(t *testing.T) {
	t.Parallel()
	for _, owner := range []string{"number", "date", "relative", "duration"} {
		for _, requested := range []string{"en", "en-u-nu-latn", "en-u-nu-arab"} {
			for _, option := range []string{"arab", "ARAB", "Arab", "unknown", "bad!"} {
				t.Run(owner+"/"+requested+"/"+option, func(t *testing.T) {
					t.Parallel()
					var loc, nu, text, joined string
					var err error
					switch owner {
					case "number":
						f, e := numberformat.New(requested, numberformat.Options{NumberingSystem: option})
						err = e
						if e == nil {
							r := f.ResolvedOptions()
							loc, nu = r.Locale.String(), r.NumberingSystem
							text = f.FormatInt(1)
							for _, p := range f.FormatToParts(decimal.Int(1)) {
								joined += p.Value
							}
						}
					case "date":
						f, e := datetimeformat.New(requested, datetimeformat.Options{NumberingSystem: option, Year: datetimeformat.NumericFieldStyle, TimeZone: "UTC"})
						err = e
						if e == nil {
							r := f.ResolvedOptions()
							loc, nu = r.Locale.String(), r.NumberingSystem
							instant := time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)
							text = f.Format(instant)
							for _, p := range f.FormatToParts(instant) {
								joined += p.Value
							}
						}
					case "relative":
						f, e := relativetimeformat.New(requested, relativetimeformat.Options{NumberingSystem: option})
						err = e
						if e == nil {
							r := f.ResolvedOptions()
							loc, nu = r.Locale.String(), r.NumberingSystem
							text, err = f.Format(1, relativetimeformat.Day)
							parts, pe := f.FormatToParts(1, relativetimeformat.Day)
							if pe != nil {
								t.Fatal(pe)
							}
							for _, p := range parts {
								joined += p.Value
							}
						}
					case "duration":
						f, e := durationformat.New(requested, durationformat.Options{NumberingSystem: option})
						err = e
						if e == nil {
							r := f.ResolvedOptions()
							loc, nu = r.Locale.String(), r.NumberingSystem
							text, err = f.Format(durationformat.Duration{Seconds: 1})
							parts, pe := f.FormatToParts(durationformat.Duration{Seconds: 1})
							if pe != nil {
								t.Fatal(pe)
							}
							for _, p := range parts {
								joined += p.Value
							}
						}
					}
					if option == "bad!" {
						if !errors.Is(err, intl.ErrInvalidOption) {
							t.Fatalf("New error = %v, want intl.ErrInvalidOption", err)
						}
						return
					}
					if err != nil {
						t.Fatal(err)
					}
					wantLocale, wantNU, digit := "en", "arab", "١"
					if requested == "en-u-nu-arab" {
						wantLocale = requested
					}
					if option == "unknown" {
						wantLocale = requested
						if requested != "en-u-nu-arab" {
							wantNU, digit = "latn", "1"
						}
					}
					if loc != wantLocale || nu != wantNU || !strings.Contains(text, digit) || text != joined {
						t.Fatalf("locale=%q, nu=%q, text=%q, parts=%q; want locale=%q, nu=%q, digit=%q", loc, nu, text, joined, wantLocale, wantNU, digit)
					}
				})
			}
		}
	}
}
