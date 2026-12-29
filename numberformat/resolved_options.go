package numberformat

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/locale"
)

// Style selects the formatter's overall presentation. Mirrors Intl.NumberFormat option "style".
type Style string

// CurrencyDisplay selects how currency values are displayed. Mirrors Intl.NumberFormat option "currencyDisplay".
type CurrencyDisplay string

// CurrencySign selects standard or accounting currency signs. Mirrors Intl.NumberFormat option "currencySign".
type CurrencySign string

// UnitDisplay selects how unit names are displayed. Mirrors Intl.NumberFormat option "unitDisplay".
type UnitDisplay string

// UseGrouping selects integer grouping behavior. Mirrors Intl.NumberFormat option "useGrouping".
type UseGrouping string

func (g UseGrouping) enabledStrategy() bool {
	return g == UseGroupingAuto || g == UseGroupingAlways || g == UseGroupingMin2
}

func invalidGroupingValue(value string, err error) error {
	return intl.NewError(intl.InvalidValue, numberFormatOwner, "useGrouping", value, "", `false, "auto", "always", or "min2"`, err)
}

// MarshalJSON encodes false or an enabled grouping strategy. Use omitzero
// for optional settings where an empty strategy means the default.
func (g UseGrouping) MarshalJSON() ([]byte, error) {
	if g == UseGroupingFalse {
		return []byte("false"), nil
	}
	if !g.enabledStrategy() {
		return nil, invalidGroupingValue(string(g), nil)
	}
	return json.Marshal(string(g))
}

// UnmarshalJSON accepts false or an enabled grouping strategy.
func (g *UseGrouping) UnmarshalJSON(data []byte) error {
	data = bytes.Trim(data, " \t\r\n")
	if string(data) == "false" {
		*g = UseGroupingFalse
		return nil
	}
	var name string
	err := json.Unmarshal(data, &name)
	next := UseGrouping(name)
	if err != nil || !next.enabledStrategy() {
		switch jsontext.Value(data).Kind() {
		case 't', 'n', '0':
			name = string(data)
		case '{':
			name = "object"
		case '[':
			name = "array"
		default:
			// Keep the decoded string and any syntax error.
		}
		return invalidGroupingValue(name, err)
	}
	*g = next
	return nil
}

// Notation selects standard, scientific, engineering, or compact notation. Mirrors Intl.NumberFormat option "notation".
type Notation string

// CompactDisplay selects compact notation width. Mirrors Intl.NumberFormat option "compactDisplay".
type CompactDisplay string

// SignDisplay selects when signs are shown. Mirrors Intl.NumberFormat option "signDisplay".
type SignDisplay string

// RoundingMode selects the decimal rounding mode. Mirrors Intl.NumberFormat option "roundingMode".
type RoundingMode string

// RoundingPriority selects fraction-vs-significant digit conflict resolution. Mirrors Intl.NumberFormat option "roundingPriority".
type RoundingPriority string

// TrailingZeroDisplay selects whether integer zeros are stripped. Mirrors Intl.NumberFormat option "trailingZeroDisplay".
type TrailingZeroDisplay string

const (
	DecimalStyle  Style = "decimal"
	PercentStyle  Style = "percent"
	CurrencyStyle Style = "currency"
	UnitStyle     Style = "unit"

	CurrencyDisplayCode         CurrencyDisplay = "code"
	CurrencyDisplaySymbol       CurrencyDisplay = "symbol"
	CurrencyDisplayNarrowSymbol CurrencyDisplay = "narrowSymbol"
	CurrencyDisplayName         CurrencyDisplay = "name"

	StandardCurrencySign   CurrencySign = "standard"
	AccountingCurrencySign CurrencySign = "accounting"

	ShortUnitDisplay  UnitDisplay = "short"
	NarrowUnitDisplay UnitDisplay = "narrow"
	LongUnitDisplay   UnitDisplay = "long"

	UseGroupingMin2   UseGrouping = "min2"
	UseGroupingAuto   UseGrouping = "auto"
	UseGroupingAlways UseGrouping = "always"
	UseGroupingFalse  UseGrouping = "false"

	StandardNotation    Notation = "standard"
	ScientificNotation  Notation = "scientific"
	EngineeringNotation Notation = "engineering"
	CompactNotation     Notation = "compact"

	ShortCompactDisplay CompactDisplay = "short"
	LongCompactDisplay  CompactDisplay = "long"

	AutoSignDisplay       SignDisplay = "auto"
	AlwaysSignDisplay     SignDisplay = "always"
	ExceptZeroSignDisplay SignDisplay = "exceptZero"
	NegativeSignDisplay   SignDisplay = "negative"
	NeverSignDisplay      SignDisplay = "never"

	CeilRoundingMode       RoundingMode = "ceil"
	FloorRoundingMode      RoundingMode = "floor"
	ExpandRoundingMode     RoundingMode = "expand"
	TruncRoundingMode      RoundingMode = "trunc"
	HalfCeilRoundingMode   RoundingMode = "halfCeil"
	HalfFloorRoundingMode  RoundingMode = "halfFloor"
	HalfExpandRoundingMode RoundingMode = "halfExpand"
	HalfTruncRoundingMode  RoundingMode = "halfTrunc"
	HalfEvenRoundingMode   RoundingMode = "halfEven"

	AutoRoundingPriority          RoundingPriority = "auto"
	MorePrecisionRoundingPriority RoundingPriority = "morePrecision"
	LessPrecisionRoundingPriority RoundingPriority = "lessPrecision"

	AutoTrailingZeroDisplay           TrailingZeroDisplay = "auto"
	StripIfIntegerTrailingZeroDisplay TrailingZeroDisplay = "stripIfInteger"
)

// ResolvedOptions reports the resolved configuration of a [NumberFormat].
// Field declaration order matches the ECMA-402 resolvedOptions JSON key order.
type ResolvedOptions struct {
	Locale                   locale.Locale       `json:"locale"`
	NumberingSystem          string              `json:"numberingSystem"`
	Style                    Style               `json:"style"`
	Currency                 string              `json:"currency,omitempty"`
	CurrencyDisplay          CurrencyDisplay     `json:"currencyDisplay,omitempty"`
	CurrencySign             CurrencySign        `json:"currencySign,omitempty"`
	Unit                     string              `json:"unit,omitempty"`
	UnitDisplay              UnitDisplay         `json:"unitDisplay,omitempty"`
	MinimumIntegerDigits     int                 `json:"minimumIntegerDigits"`
	MinimumFractionDigits    *int                `json:"minimumFractionDigits,omitempty"`
	MaximumFractionDigits    *int                `json:"maximumFractionDigits,omitempty"`
	MinimumSignificantDigits int                 `json:"minimumSignificantDigits,omitzero"`
	MaximumSignificantDigits int                 `json:"maximumSignificantDigits,omitzero"`
	UseGrouping              UseGrouping         `json:"useGrouping"`
	Notation                 Notation            `json:"notation"`
	CompactDisplay           CompactDisplay      `json:"compactDisplay,omitempty"`
	SignDisplay              SignDisplay         `json:"signDisplay"`
	RoundingIncrement        int                 `json:"roundingIncrement"`
	RoundingMode             RoundingMode        `json:"roundingMode"`
	RoundingPriority         RoundingPriority    `json:"roundingPriority"`
	TrailingZeroDisplay      TrailingZeroDisplay `json:"trailingZeroDisplay"`
}

// ResolvedOptions returns the resolved configuration of f.
func (f *NumberFormat) ResolvedOptions() ResolvedOptions {
	resolved := f.formatState.resolved
	if f.formatState.hasFracResolved {
		minFrac := f.formatState.digitOptions.MinimumFractionDigits
		maxFrac := f.formatState.digitOptions.MaximumFractionDigits
		resolved.MinimumFractionDigits = &minFrac
		resolved.MaximumFractionDigits = &maxFrac
	}
	return resolved
}
