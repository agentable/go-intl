package datetimeformat

import (
	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/ecma402"
)

const (
	dateTimeFormatOwner           = "datetimeformat"
	dateTimeStyleConflictExpected = "no explicit component options when dateStyle or timeStyle is set"
)

var (
	dateTimeFormatMatcherValues = [...]string{
		string(BasicFormatMatcher),
		string(BestFitFormatMatcher),
	}
	dateTimeHourCycleValues = [...]string{
		string(H11HourCycle),
		string(H12HourCycle),
		string(H23HourCycle),
		string(H24HourCycle),
	}
	dateTimeFieldStyleValues = [...]string{
		string(NarrowFieldStyle),
		string(ShortFieldStyle),
		string(LongFieldStyle),
	}
	dateTimeNumericStyleValues = [...]string{
		string(NumericFieldStyle),
		string(TwoDigitFieldStyle),
	}
	dateTimeMonthStyleValues = [...]string{
		string(NumericMonthStyle),
		string(TwoDigitMonthStyle),
		string(NarrowMonthStyle),
		string(ShortMonthStyle),
		string(LongMonthStyle),
	}
	dateTimeZoneNameValues = [...]string{
		string(ShortTimeZoneName),
		string(LongTimeZoneName),
		string(ShortOffsetTimeZoneName),
		string(LongOffsetTimeZoneName),
		string(ShortGenericTimeZoneName),
		string(LongGenericTimeZoneName),
	}
	dateTimeStyleValues = [...]string{
		string(FullStyle),
		string(LongStyle),
		string(MediumStyle),
		string(ShortStyle),
	}
)

// Options configures a [DateTimeFormat]. Zero values select ECMA-402 defaults.
// Only Hour12 is a pointer so explicit false is distinct from omitted.
type Options struct {
	Calendar               string
	NumberingSystem        string
	LocaleMatcher          intl.LocaleMatcher
	FormatMatcher          FormatMatcher
	TimeZone               string
	TimeZoneName           TimeZoneName
	Weekday                FieldStyle
	Era                    FieldStyle
	Year                   NumericStyle
	Month                  MonthStyle
	Day                    NumericStyle
	DayPeriod              FieldStyle
	Hour                   NumericStyle
	Minute                 NumericStyle
	Second                 NumericStyle
	HourCycle              HourCycle
	Hour12                 *bool
	DateStyle              Style
	TimeStyle              Style
	FractionalSecondDigits int
}

type config struct {
	calendar               string
	numberingSystem        string
	localeMatcher          intl.LocaleMatcher
	formatMatcher          FormatMatcher
	timeZone               string
	timeZoneName           TimeZoneName
	weekday                FieldStyle
	era                    FieldStyle
	year                   NumericStyle
	month                  MonthStyle
	day                    NumericStyle
	dayPeriod              FieldStyle
	hour                   NumericStyle
	minute                 NumericStyle
	second                 NumericStyle
	hourCycle              HourCycle
	hour12                 bool
	hasHour12              bool
	dateStyle              Style
	timeStyle              Style
	fractionalSecondDigits int
}

func configFromOptions(opts Options) config {
	cfg := config{
		calendar:               opts.Calendar,
		numberingSystem:        opts.NumberingSystem,
		localeMatcher:          opts.LocaleMatcher,
		formatMatcher:          opts.FormatMatcher,
		timeZone:               opts.TimeZone,
		timeZoneName:           opts.TimeZoneName,
		weekday:                opts.Weekday,
		era:                    opts.Era,
		year:                   opts.Year,
		month:                  opts.Month,
		day:                    opts.Day,
		dayPeriod:              opts.DayPeriod,
		hour:                   opts.Hour,
		minute:                 opts.Minute,
		second:                 opts.Second,
		hourCycle:              opts.HourCycle,
		dateStyle:              opts.DateStyle,
		timeStyle:              opts.TimeStyle,
		fractionalSecondDigits: opts.FractionalSecondDigits,
	}
	if cfg.formatMatcher == "" {
		cfg.formatMatcher = BestFitFormatMatcher
	}
	if opts.Hour12 != nil {
		cfg.hour12 = *opts.Hour12
		cfg.hasHour12 = true
	}
	return cfg
}

func (c config) validateLocaleOptions(locName string) error {
	if err := ecma402.ValidateLocaleMatcher(dateTimeFormatOwner, locName, c.localeMatcher); err != nil {
		return err
	}
	if err := ecma402.ValidateUnicodeTypeOption(dateTimeFormatOwner, "calendar", c.calendar, locName); err != nil {
		return err
	}
	if err := ecma402.ValidateUnicodeTypeOption(dateTimeFormatOwner, "numberingSystem", c.numberingSystem, locName); err != nil {
		return err
	}
	return ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "hourCycle", string(c.hourCycle), false, dateTimeHourCycleValues[:])
}

func (c config) validateFormatOptions(locName string) error {
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "weekday", string(c.weekday), false, dateTimeFieldStyleValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "era", string(c.era), false, dateTimeFieldStyleValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "year", string(c.year), false, dateTimeNumericStyleValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "month", string(c.month), false, dateTimeMonthStyleValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "day", string(c.day), false, dateTimeNumericStyleValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "dayPeriod", string(c.dayPeriod), false, dateTimeFieldStyleValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "hour", string(c.hour), false, dateTimeNumericStyleValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "minute", string(c.minute), false, dateTimeNumericStyleValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "second", string(c.second), false, dateTimeNumericStyleValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateIntegerOption(dateTimeFormatOwner, locName, "fractionalSecondDigits", c.fractionalSecondDigits, 1, 3, c.fractionalSecondDigits != 0); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "timeZoneName", string(c.timeZoneName), false, dateTimeZoneNameValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "formatMatcher", string(c.formatMatcher), true, dateTimeFormatMatcherValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "dateStyle", string(c.dateStyle), false, dateTimeStyleValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "timeStyle", string(c.timeStyle), false, dateTimeStyleValues[:]); err != nil {
		return err
	}
	return c.validateDateTimeStyleConflicts(locName)
}

func (c config) validateDateTimeStyleConflicts(loc string) error {
	if c.dateStyle == "" && c.timeStyle == "" {
		return nil
	}
	if field, ok := c.firstDateTimeStyleConflict(); ok {
		return invalidDateTimeStyleConflict(field, loc)
	}
	return nil
}

func (c config) firstDateTimeStyleConflict() (string, bool) {
	switch {
	case c.weekday != "":
		return "weekday", true
	case c.era != "":
		return "era", true
	case c.year != "":
		return "year", true
	case c.month != "":
		return "month", true
	case c.day != "":
		return "day", true
	case c.dayPeriod != "":
		return "dayPeriod", true
	case c.hour != "":
		return "hour", true
	case c.minute != "":
		return "minute", true
	case c.second != "":
		return "second", true
	case c.fractionalSecondDigits != 0:
		return "fractionalSecondDigits", true
	case c.timeZoneName != "":
		return "timeZoneName", true
	default:
		return "", false
	}
}

func invalidDateTimeStyleConflict(value, loc string) error {
	return ecma402.InvalidOptionErrorExpected(
		dateTimeFormatOwner,
		"dateStyle/timeStyle",
		value,
		loc,
		dateTimeStyleConflictExpected,
		nil,
	)
}
