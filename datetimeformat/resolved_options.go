package datetimeformat

import (
	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/locale"
)

// HourCycle selects the resolved hour cycle. Mirrors Intl.DateTimeFormat option "hourCycle".
type HourCycle string

// FormatMatcher selects date-time component matching. Mirrors Intl.DateTimeFormat option "formatMatcher".
type FormatMatcher string

// FieldStyle selects textual field width. Mirrors Intl.DateTimeFormat options "weekday", "era", and "dayPeriod".
type FieldStyle string

// NumericStyle selects numeric or two-digit field width. Mirrors Intl.DateTimeFormat numeric field options.
type NumericStyle string

// MonthStyle selects month field width. Mirrors Intl.DateTimeFormat option "month".
type MonthStyle string

// TimeZoneName selects time-zone name width. Mirrors Intl.DateTimeFormat option "timeZoneName".
type TimeZoneName string

// Style selects date or time style width. Mirrors Intl.DateTimeFormat options "dateStyle" and "timeStyle".
type Style string

// PartType identifies a format part record. Mirrors Intl.DateTimeFormat part field "type".
type PartType string

const (
	BasicFormatMatcher   FormatMatcher = "basic"
	BestFitFormatMatcher FormatMatcher = "best fit"

	H11HourCycle HourCycle = "h11"
	H12HourCycle HourCycle = "h12"
	H23HourCycle HourCycle = "h23"
	H24HourCycle HourCycle = "h24"

	NarrowFieldStyle FieldStyle = "narrow"
	ShortFieldStyle  FieldStyle = "short"
	LongFieldStyle   FieldStyle = "long"

	NumericFieldStyle  NumericStyle = "numeric"
	TwoDigitFieldStyle NumericStyle = "2-digit"

	NumericMonthStyle  MonthStyle = "numeric"
	TwoDigitMonthStyle MonthStyle = "2-digit"
	NarrowMonthStyle   MonthStyle = "narrow"
	ShortMonthStyle    MonthStyle = "short"
	LongMonthStyle     MonthStyle = "long"

	ShortTimeZoneName        TimeZoneName = "short"
	LongTimeZoneName         TimeZoneName = "long"
	ShortOffsetTimeZoneName  TimeZoneName = "shortOffset"
	LongOffsetTimeZoneName   TimeZoneName = "longOffset"
	ShortGenericTimeZoneName TimeZoneName = "shortGeneric"
	LongGenericTimeZoneName  TimeZoneName = "longGeneric"

	FullStyle   Style = "full"
	LongStyle   Style = "long"
	MediumStyle Style = "medium"
	ShortStyle  Style = "short"
)

const (
	PartYear             PartType = "year"
	PartMonth            PartType = "month"
	PartDay              PartType = "day"
	PartHour             PartType = "hour"
	PartMinute           PartType = "minute"
	PartSecond           PartType = "second"
	PartWeekday          PartType = "weekday"
	PartEra              PartType = "era"
	PartDayPeriod        PartType = "dayPeriod"
	PartTimeZoneName     PartType = "timeZoneName"
	PartLiteral          PartType = "literal"
	PartFractionalSecond PartType = "fractionalSecond"
	PartRelatedYear      PartType = "relatedYear"
	PartYearName         PartType = "yearName"
	PartUnknown          PartType = "unknown"
)

// Part is one segment of a formatted date or time.
type Part struct {
	Type  PartType `json:"type"`
	Value string   `json:"value"`
}

// RangePart is one segment of a formatted date or time range.
type RangePart struct {
	Type   PartType         `json:"type"`
	Value  string           `json:"value"`
	Source intl.RangeSource `json:"source"`
}

// ResolvedOptions reports the resolved configuration of a [DateTimeFormat].
type ResolvedOptions struct {
	Locale                 locale.Locale `json:"locale"`
	Calendar               string        `json:"calendar"`
	NumberingSystem        string        `json:"numberingSystem"`
	TimeZone               string        `json:"timeZone"`
	HourCycle              HourCycle     `json:"hourCycle,omitempty"`
	Hour12                 *bool         `json:"hour12,omitempty"`
	Weekday                FieldStyle    `json:"weekday,omitempty"`
	Era                    FieldStyle    `json:"era,omitempty"`
	Year                   NumericStyle  `json:"year,omitempty"`
	Month                  MonthStyle    `json:"month,omitempty"`
	Day                    NumericStyle  `json:"day,omitempty"`
	DayPeriod              FieldStyle    `json:"dayPeriod,omitempty"`
	Hour                   NumericStyle  `json:"hour,omitempty"`
	Minute                 NumericStyle  `json:"minute,omitempty"`
	Second                 NumericStyle  `json:"second,omitempty"`
	FractionalSecondDigits int           `json:"fractionalSecondDigits,omitzero"`
	TimeZoneName           TimeZoneName  `json:"timeZoneName,omitempty"`
	DateStyle              Style         `json:"dateStyle,omitempty"`
	TimeStyle              Style         `json:"timeStyle,omitempty"`
}

// ResolvedOptions returns the resolved configuration of f.
func (f *DateTimeFormat) ResolvedOptions() ResolvedOptions {
	resolved := f.resolved
	if f.hasHour12Resolved {
		hour12 := f.hour12Resolved
		resolved.Hour12 = &hour12
	}
	return resolved
}
