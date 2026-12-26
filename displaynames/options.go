package displaynames

import intl "github.com/agentable/go-intl"

// Type selects the category of codes translated by DisplayNames.
type Type string

// Style selects the verbosity of display names.
type Style string

// Fallback selects the behavior when no localized name exists for a valid code.
type Fallback string

// LanguageDisplay controls how region/script subtags are formatted for Type == Language.
type LanguageDisplay string

const displayNamesOwner = "displaynames"

const (
	Language      Type = "language"
	Region        Type = "region"
	Script        Type = "script"
	Currency      Type = "currency"
	Calendar      Type = "calendar"
	DateTimeField Type = "dateTimeField"

	LongStyle   Style = "long"
	ShortStyle  Style = "short"
	NarrowStyle Style = "narrow"

	CodeFallback Fallback = "code"
	NoneFallback Fallback = "none"

	DialectLanguageDisplay  LanguageDisplay = "dialect"
	StandardLanguageDisplay LanguageDisplay = "standard"
)

var (
	displayNameTypeValues = [...]string{
		string(Language),
		string(Region),
		string(Script),
		string(Currency),
		string(Calendar),
		string(DateTimeField),
	}
	displayNameStyleValues = [...]string{
		string(LongStyle),
		string(ShortStyle),
		string(NarrowStyle),
	}
	displayNameFallbackValues = [...]string{
		string(CodeFallback),
		string(NoneFallback),
	}
	displayNameLanguageDisplayValues = [...]string{
		string(DialectLanguageDisplay),
		string(StandardLanguageDisplay),
	}
)

// Options configures a [DisplayNames] formatter. Zero values select ECMA-402
// defaults: BestFit locale matching, LongStyle, CodeFallback, and
// DialectLanguageDisplay.
type Options struct {
	LocaleMatcher   intl.LocaleMatcher
	Style           Style
	Fallback        Fallback
	LanguageDisplay LanguageDisplay
}
