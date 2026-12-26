package relativetimeformat

import "github.com/agentable/go-intl/locale"

// Style selects the verbosity of relative time units.
type Style string

// Numeric controls whether literal words like "yesterday" are used.
type Numeric string

// Unit identifies a relative time unit.
type Unit string

// PartType identifies a formatted relative-time partition.
type PartType string

const (
	LongStyle   Style = "long"
	ShortStyle  Style = "short"
	NarrowStyle Style = "narrow"

	NumericAlways Numeric = "always"
	NumericAuto   Numeric = "auto"

	Second  Unit = "second"
	Minute  Unit = "minute"
	Hour    Unit = "hour"
	Day     Unit = "day"
	Week    Unit = "week"
	Month   Unit = "month"
	Quarter Unit = "quarter"
	Year    Unit = "year"

	PartLiteral   PartType = "literal"
	PartInteger   PartType = "integer"
	PartGroup     PartType = "group"
	PartDecimal   PartType = "decimal"
	PartFraction  PartType = "fraction"
	PartPlusSign  PartType = "plusSign"
	PartMinusSign PartType = "minusSign"
	PartInfinity  PartType = "infinity"
	PartNaN       PartType = "nan"
)

// ResolvedOptions reports the resolved configuration of a [RelativeTimeFormat].
type ResolvedOptions struct {
	Locale          locale.Locale `json:"locale"`
	Style           Style         `json:"style"`
	Numeric         Numeric       `json:"numeric"`
	NumberingSystem string        `json:"numberingSystem"`
}

// ResolvedOptions returns the resolved configuration of f.
func (f *RelativeTimeFormat) ResolvedOptions() ResolvedOptions {
	return f.resolved
}
