package listformat

import "github.com/agentable/go-intl/locale"

// Type selects the semantic list conjunction style.
type Type string

// Style selects the verbosity of list separators.
type Style string

// PartType identifies a formatted list partition.
type PartType string

const (
	Conjunction Type = "conjunction"
	Disjunction Type = "disjunction"
	Unit        Type = "unit"

	LongStyle   Style = "long"
	ShortStyle  Style = "short"
	NarrowStyle Style = "narrow"

	PartElement PartType = "element"
	PartLiteral PartType = "literal"
)

// ResolvedOptions reports the resolved configuration of a [ListFormat].
type ResolvedOptions struct {
	Locale locale.Locale `json:"locale"`
	Type   Type          `json:"type"`
	Style  Style         `json:"style"`
}

// ResolvedOptions returns the resolved configuration of f.
func (f *ListFormat) ResolvedOptions() ResolvedOptions {
	return f.resolved
}
