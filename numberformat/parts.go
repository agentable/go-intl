package numberformat

import (
	"strings"

	intl "github.com/agentable/go-intl"
)

// Part is one segment of a formatted number.
type Part struct {
	Type  PartType `json:"type"`
	Value string   `json:"value"`
}

// RangePart is one segment of a formatted number range.
type RangePart struct {
	Type   PartType         `json:"type"`
	Value  string           `json:"value"`
	Source intl.RangeSource `json:"source"`
}

// PartType identifies the semantic role of a formatted number segment.
type PartType string

const (
	PartInteger           PartType = "integer"
	PartGroup             PartType = "group"
	PartDecimal           PartType = "decimal"
	PartFraction          PartType = "fraction"
	PartCurrency          PartType = "currency"
	PartPercentSign       PartType = "percentSign"
	PartMinusSign         PartType = "minusSign"
	PartPlusSign          PartType = "plusSign"
	PartNaN               PartType = "nan"
	PartInfinity          PartType = "infinity"
	PartUnit              PartType = "unit"
	PartLiteral           PartType = "literal"
	PartExponentSeparator PartType = "exponentSeparator"
	PartExponentMinusSign PartType = "exponentMinusSign"
	PartExponentInteger   PartType = "exponentInteger"
	PartCompact           PartType = "compact"
	PartApproximatelySign PartType = "approximatelySign"
)

func partsText(parts []Part) string {
	size := 0
	for _, part := range parts {
		size += len(part.Value)
	}
	var b strings.Builder
	b.Grow(size)
	for _, part := range parts {
		b.WriteString(part.Value)
	}
	return b.String()
}
