package locale

import (
	"encoding/json/jsontext"
	"errors"
	"strings"

	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	"github.com/agentable/go-intl/internal/localeid"
)

// Locale is a canonical Unicode locale identifier. Its zero value represents
// "und". Use [Locale.Equal] for comparisons and [Locale.String] for map keys.
type Locale struct {
	_         [0]func()
	tag       localeid.Tag
	ext       extensions
	canonical string
}

type extensions struct {
	attributes []string
	keywords   []localeid.UnicodeKeyword
}

// Parse validates and canonicalizes a Unicode locale identifier. Success
// alone does not imply that a formatter has data for this locale.
func Parse(s string) (Locale, error) {
	canonical, withoutUnicode, attrs, keywords, err := localeid.ParseTagWithUnicode(s, cldrlocale.MaximizeSubtags)
	if err != nil {
		return Locale{}, invalidLocaleValue("languageTag", s, err)
	}
	canonicalStr := canonical.String()
	if needsCompaction(s, canonicalStr) {
		return Parse(canonicalStr)
	}
	if len(attrs) == 0 && len(keywords) == 0 {
		return Locale{tag: canonical, canonical: canonicalStr}, nil
	}
	for i := range keywords {
		if keywords[i].Value == "true" {
			keywords[i].Value = ""
		}
	}
	return Locale{
		tag: withoutUnicode,
		ext: extensions{
			attributes: attrs,
			keywords:   keywords,
		},
		canonical: canonicalStr,
	}, nil
}

// A short result can keep a much larger input alive after parsing or projection.
func needsCompaction(input, result string) bool {
	return len(input) > 64 && len(result) < len(input)/2
}

func (l Locale) compactValue(value string) string {
	if needsCompaction(l.canonical, value) {
		return strings.Clone(value)
	}
	return value
}

// MustParse parses a BCP 47 language tag and panics on invalid input.
// Use it only for known-good static constants or initialization.
func MustParse(s string) Locale {
	loc, err := Parse(s)
	if err != nil {
		panic(err)
	}
	return loc
}

// New parses tag and applies the explicit overrides in opts, preserving
// unrelated extensions and private-use subtags.
func New(tag string, opts Options) (Locale, error) {
	loc, err := Parse(tag)
	if err != nil || opts == (Options{}) {
		return loc, err
	}
	if err := applyLanguageOptions(&loc, opts); err != nil {
		return Locale{}, err
	}
	if err := applyOptions(&loc, opts); err != nil {
		return Locale{}, err
	}
	original := loc.canonical
	loc.freeze()
	if needsCompaction(original, loc.canonical) {
		return Parse(loc.canonical)
	}
	return loc, nil
}

func (l Locale) String() string {
	if l.canonical != "" {
		return l.canonical
	}
	return l.formatString()
}

func (l Locale) formatString() string {
	base := l.tag.String()
	if l.ext.empty() {
		return base
	}
	return localeid.InsertUnicodeExtension(base, l.ext.attributes, l.unicodeExtensionKeywords())
}

func (l *Locale) freeze() {
	l.canonical = l.formatString()
}

// BaseName returns the language identifier, including variants but excluding
// extensions and private-use subtags.
func (l Locale) BaseName() string {
	base := localeid.BaseName(l.tag)
	// BaseName already copies when it removes a suffix. A sole Unicode
	// extension was stripped during parsing and can leave a borrowed prefix.
	if len(base) == len(l.tag) {
		return l.compactValue(base)
	}
	return base
}

func (l Locale) Calendar() string {
	return l.compactValue(l.ext.keywordValue("ca"))
}

func (l Locale) Collation() string {
	return l.compactValue(l.ext.keywordValue("co"))
}

func (l Locale) HourCycle() string {
	return l.compactValue(l.ext.keywordValue("hc"))
}

func (l Locale) CaseFirst() string {
	return l.compactValue(l.ext.keywordValue("kf"))
}

// Numeric reports whether the Unicode kn keyword enables numeric collation.
// Both an absent keyword and an explicit false return false.
func (l Locale) Numeric() bool {
	value, present := l.ext.keyword("kn")
	return present && value == ""
}

func (l Locale) NumberingSystem() string {
	return l.compactValue(l.ext.keywordValue("nu"))
}

func (l Locale) FirstDayOfWeek() string {
	return l.compactValue(l.ext.keywordValue("fw"))
}

func (l Locale) Language() string {
	lang, _, _ := localeid.Parts(l.tag)
	return l.compactValue(lang)
}

func (l Locale) Script() string {
	_, script, _ := localeid.Parts(l.tag)
	return l.compactValue(script)
}

func (l Locale) Region() string {
	_, _, region := localeid.Parts(l.tag)
	return l.compactValue(region)
}

func (l Locale) Variants() []string {
	return localeid.VariantSubtags(l.tag)
}

// Equal compares canonical tags, including extensions and private use.
func (l Locale) Equal(other Locale) bool {
	return l.String() == other.String()
}

func (l Locale) MarshalText() ([]byte, error) {
	return []byte(l.String()), nil
}

// UnmarshalText replaces l with the parsed locale. An error leaves l unchanged.
func (l *Locale) UnmarshalText(text []byte) error {
	loc, err := Parse(string(text))
	if err != nil {
		return err
	}
	*l = loc
	return nil
}

// UnmarshalJSONFrom rejects null, which would otherwise silently select "und".
// Strings follow the regular [Locale.UnmarshalText] rules.
func (l *Locale) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if dec.PeekKind() != jsontext.KindNull {
		return errors.ErrUnsupported
	}
	if _, err := dec.ReadToken(); err != nil {
		return err
	}
	return invalidLocaleValue("languageTag", "null", nil)
}
