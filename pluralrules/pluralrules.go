package pluralrules

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"strconv"
	"sync"

	pubdecimal "github.com/agentable/go-intl/decimal"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
	"github.com/agentable/go-intl/internal/cldr/plural"
	"github.com/agentable/go-intl/internal/decimal"
	"github.com/agentable/go-intl/internal/ecma402"
	ecma402nf "github.com/agentable/go-intl/internal/ecma402/numberformat"
	"github.com/agentable/go-intl/internal/localematcher"
	cldrpattern "github.com/agentable/go-intl/internal/pattern"
	pluralop "github.com/agentable/go-intl/internal/plural"
	"github.com/agentable/go-intl/locale"
)

// Category is one ECMA-402 plural category returned by Select and SelectRange.
type Category uint8

const (
	Zero Category = iota
	One
	Two
	Few
	Many
	Other
)

func (c Category) String() string {
	return pluralop.Category(c).String()
}

// MarshalText encodes a category name and rejects out-of-range values.
func (c Category) MarshalText() ([]byte, error) {
	if c > Other {
		return nil, invalidCategory(strconv.Itoa(int(c)))
	}
	return pluralop.Category(c).MarshalText()
}

// UnmarshalText parses a lowercase CLDR category name. Invalid input leaves c unchanged.
func (c *Category) UnmarshalText(text []byte) error {
	category, ok := pluralop.ParseCategory(string(text))
	if !ok {
		return invalidCategory(string(text))
	}
	*c = Category(category)
	return nil
}

func invalidCategory(value string) error {
	return ecma402.InvalidValueErrorExpected(pluralRulesOwner, "category", value, "", "zero, one, two, few, many or other", nil)
}

// UnmarshalJSONFrom rejects null, which would otherwise become the valid
// category Zero. All other values follow the regular text decoding rules.
func (c *Category) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if dec.PeekKind() != 'n' {
		return errors.ErrUnsupported
	}
	if _, err := dec.ReadToken(); err != nil {
		return err
	}
	return c.UnmarshalText([]byte("null"))
}

// PluralRules selects locale-aware plural categories for numbers and ranges.
// It is safe for concurrent use.
type PluralRules struct {
	dataLocale      string
	digitOptions    ecma402nf.ResolvedDigitOptions
	compact         compactExponentSet
	integerOperands bool
	rule            pluralRuleFunc
	resolved        ResolvedOptions
}

type pluralRuleFunc func(pluralop.OperandsRecord) pluralop.Category

var pluralRulesLocaleMatcher = sync.OnceValue(func() *localematcher.Matcher {
	return localematcher.NewMatcher(plural.SupportedLocales(), cldrlocale.Maximize)
})

// New constructs a PluralRules for a single BCP 47 locale tag (or empty string
// for the default locale).
func New(tag string, opts Options) (*PluralRules, error) {
	locales, err := ecma402.ParseSingleLocale(tag)
	if err != nil {
		return nil, err
	}
	return NewForLocales(locales, opts)
}

// NewForLocales constructs a PluralRules from a prioritized list of locales.
func NewForLocales(locales locale.List, opts Options) (*PluralRules, error) {
	cfg := configFromOptions(opts)
	validationLocale := ecma402.ValidationLocale(locales)
	validationLocaleName := validationLocale.String()
	if err := cfg.validate(validationLocaleName); err != nil {
		return nil, err
	}
	resolvedDigits, invalid, ok := ecma402nf.SetNumberFormatDigitOptions(cfg.digits, 0, 3, cfg.notation)
	if ok {
		return nil, ecma402nf.InvalidDigitOptionError(pluralRulesOwner, invalid, validationLocaleName)
	}
	resolution := ecma402.ResolveConstructorLocale(ecma402.ConstructorLocaleOptions{
		Locales:       locales,
		Fallback:      validationLocale,
		LocaleMatcher: cfg.localeMatcher,
		Matcher:       pluralRulesLocaleMatcher(),
	})
	dataLocale := ecma402.ResolveDataLocaleTag(resolution)
	rule, err := plural.Rule(dataLocale, cfg.typ)
	if err != nil {
		return nil, err
	}
	compact, err := compactExponentsForPluralRules(ecma402.ResolveDataLocale(resolution, cldrnumber.ResolveLocale), cfg)
	if err != nil {
		return nil, err
	}
	return &PluralRules{
		dataLocale:      dataLocale,
		digitOptions:    resolvedDigits,
		compact:         compact,
		integerOperands: resolvedDigits.CanUseIntegerOperands(cfg.notation),
		rule:            rule,
		resolved:        resolvedOptionsForPluralRules(resolution.Locale, cfg, resolvedDigits, dataLocale),
	}, nil
}

// SelectInt returns the plural category for a signed 64-bit integer.
func (f *PluralRules) SelectInt(n int64) Category {
	if f.integerOperands {
		return selectInteger(n, f.rule)
	}
	var scratch [64]byte
	_, _, category := f.resolveDecimalAppend(scratch[:0], decimal.FromInt64(n))
	return category
}

// SelectFloat returns the plural category after rounding. NaN and either
// infinity select [Other].
func (f *PluralRules) SelectFloat(v float64) Category {
	if f.selectsOnlyOther() {
		return Other
	}
	var scratch [64]byte
	_, _, category := f.resolveDecimalAppend(scratch[:0], decimal.FromFloat64(v))
	return category
}

// Select applies the configured rounding before determining the plural
// category. Visible trailing zeros can affect the result. Non-finite values
// select [Other].
func (f *PluralRules) Select(v pubdecimal.Value) Category {
	if f.selectsOnlyOther() {
		return Other
	}
	input := decimal.Input(v)
	if f.integerOperands {
		if n, ok := integerMagnitude(input); ok {
			return selectUnsignedInteger(n, f.rule)
		}
	}
	var scratch [64]byte
	_, _, category := f.resolveDecimalAppend(scratch[:0], input.Decimal())
	return category
}

// Every generated category list includes other.
func (f *PluralRules) selectsOnlyOther() bool {
	return len(f.resolved.PluralCategories) == 1
}

func integerMagnitude(v decimal.Input) (uint64, bool) {
	if n, ok := v.Int64(); ok {
		return decimal.Int64Magnitude(n), true
	}
	return v.Uint64()
}

func selectInteger(n int64, rule pluralRuleFunc) Category {
	return Category(rule(pluralop.GetIntegerOperands(n)))
}

func selectUnsignedInteger(n uint64, rule pluralRuleFunc) Category {
	return Category(rule(pluralop.GetUnsignedIntegerOperands(n)))
}

func (f *PluralRules) resolveDecimalAppend(dst []byte, d decimal.Decimal) ([]byte, int, Category) {
	if !d.IsFinite() {
		return append(dst, d.String()...), 0, Other
	}
	notation := f.resolved.Notation
	if notation == CompactNotation {
		formatted, magnitude := ecma402nf.FormatCompactAppend(dst, d, f.digitOptions, f.compact.lookup)
		unsigned := formatted
		if len(unsigned) > 0 && unsigned[0] == '-' {
			unsigned = unsigned[1:]
		}
		exponent, _ := f.compact.lookup(magnitude)
		ops := pluralop.GetShiftedBytesOperands(unsigned, exponent)
		return unsigned, exponent, Category(f.rule(ops))
	}
	formatted, rounded := ecma402nf.FormatNumericAppend(dst, d, f.digitOptions)
	unsigned := formatted
	if len(unsigned) > 0 && unsigned[0] == '-' {
		unsigned = unsigned[1:]
	}
	exponent := 0
	if notation == ScientificNotation || notation == EngineeringNotation {
		exponent, _ = ecma402nf.ScientificExponent(rounded, f.digitOptions, notation == EngineeringNotation)
	}
	ops := pluralop.GetBytesOperands(unsigned, exponent)
	return unsigned, exponent, Category(f.rule(ops))
}

type compactExponentSet []compactExponentEntry

type compactExponentEntry struct {
	magnitude int
	exponent  int
}

func compactExponentsForPluralRules(loc cldrnumber.Locale, cfg config) (compactExponentSet, error) {
	if cfg.notation != string(CompactNotation) {
		return nil, nil
	}
	entries := make(compactExponentSet, 0, cldrpattern.MaxCompactMagnitude-cldrpattern.MinCompactMagnitude+1)
	for exponent := cldrpattern.MaxCompactMagnitude; exponent >= cldrpattern.MinCompactMagnitude; exponent-- {
		other := loc.CompactPattern("", cfg.compactDisplay, exponent, "other")
		if other == "" {
			continue
		}
		parsed, err := cldrpattern.ParseCompact(exponent, other)
		if err != nil {
			return nil, fmt.Errorf("pluralrules: compact pattern display %s magnitude %d: %w", cfg.compactDisplay, exponent, err)
		}
		entries = append(entries, compactExponentEntry{
			magnitude: exponent,
			exponent:  parsed.Exponent,
		})
	}
	return entries, nil
}

func (p compactExponentSet) lookup(magnitude int) (int, bool) {
	for _, entry := range p {
		if magnitude >= entry.magnitude {
			return entry.exponent, true
		}
	}
	return 0, false
}
