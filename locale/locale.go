package locale

import (
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	"github.com/agentable/go-intl/internal/localeid"
)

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

func Parse(s string) (Locale, error) {
	canonical, withoutUnicode, attrs, keywords, err := localeid.ParseTagWithUnicode(s, cldrlocale.MaximizeSubtags)
	if err != nil {
		return Locale{}, invalidLocaleValue("languageTag", s, err)
	}
	canonicalStr := canonical.String()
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

// MustParse parses a BCP 47 language tag and panics on invalid input.
// Use it only for known-good static constants or initialization.
func MustParse(s string) Locale {
	loc, err := Parse(s)
	if err != nil {
		panic(err)
	}
	return loc
}

func New(tag string, opts Options) (Locale, error) {
	loc, err := Parse(tag)
	if err != nil {
		return Locale{}, err
	}
	if err := applyLanguageOptions(&loc, opts); err != nil {
		return Locale{}, err
	}
	if err := applyOptions(&loc, opts); err != nil {
		return Locale{}, err
	}
	loc.freeze()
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

func (l Locale) BaseName() string {
	return localeid.BaseName(l.tag)
}

func (l Locale) Calendar() string {
	return l.ext.keywordValue("ca")
}

func (l Locale) Collation() string {
	return l.ext.keywordValue("co")
}

func (l Locale) HourCycle() string {
	return l.ext.keywordValue("hc")
}

func (l Locale) CaseFirst() string {
	return l.ext.keywordValue("kf")
}

func (l Locale) Numeric() bool {
	value, present := l.ext.keyword("kn")
	return present && value == ""
}

func (l Locale) NumberingSystem() string {
	return l.ext.keywordValue("nu")
}

func (l Locale) FirstDayOfWeek() string {
	return l.ext.keywordValue("fw")
}

func (l Locale) Language() string {
	lang, _, _ := localeid.Parts(l.tag)
	return lang
}

func (l Locale) Script() string {
	_, script, _ := localeid.Parts(l.tag)
	return script
}

func (l Locale) Region() string {
	_, _, region := localeid.Parts(l.tag)
	return region
}

func (l Locale) Variants() []string {
	return localeid.VariantSubtags(l.tag)
}

func (l Locale) Equal(other Locale) bool {
	return l.String() == other.String()
}

func (l Locale) MarshalText() ([]byte, error) {
	return []byte(l.String()), nil
}

func (l *Locale) UnmarshalText(text []byte) error {
	loc, err := Parse(string(text))
	if err != nil {
		return err
	}
	*l = loc
	return nil
}
