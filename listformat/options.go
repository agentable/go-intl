package listformat

import intl "github.com/agentable/go-intl"

const listFormatOwner = "listformat"

var (
	listTypeValues = [...]string{
		string(Conjunction),
		string(Disjunction),
		string(Unit),
	}
	listStyleValues = [...]string{
		string(LongStyle),
		string(ShortStyle),
		string(NarrowStyle),
	}
)

// Options configures a [ListFormat]. Zero values select ECMA-402 defaults:
// BestFit locale matching, Conjunction type, and LongStyle.
type Options struct {
	LocaleMatcher intl.LocaleMatcher
	Type          Type
	Style         Style
}
