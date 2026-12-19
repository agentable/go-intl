package datetimeformat

import (
	"github.com/agentable/go-intl/internal/ecma402"
)

const (
	dateTimeFormatOwner           = "datetimeformat"
	dateTimeStyleConflictExpected = "no explicit component options when dateStyle or timeStyle is set"
)

var (
	dateTimeLocaleMatcherValues = [...]string{
		string(LookupLocaleMatcher),
		string(BestFitLocaleMatcher),
	}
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

type Options struct {
	Calendar               *string
	NumberingSystem        *string
	LocaleMatcher          *string
	FormatMatcher          *string
	TimeZone               *string
	TimeZoneName           *string
	Weekday                *string
	Era                    *string
	Year                   *string
	Month                  *string
	Day                    *string
	DayPeriod              *string
	Hour                   *string
	Minute                 *string
	Second                 *string
	HourCycle              *string
	Hour12                 *bool
	DateStyle              *string
	TimeStyle              *string
	FractionalSecondDigits *int
}

type config struct {
	calendar                  string
	hasCalendar               bool
	numberingSystem           string
	hasNumberingSystem        bool
	localeMatcher             string
	hasLocaleMatcher          bool
	formatMatcher             string
	hasFormatMatcher          bool
	timeZone                  string
	hasTimeZone               bool
	timeZoneName              string
	hasTimeZoneName           bool
	weekday                   string
	hasWeekday                bool
	era                       string
	hasEra                    bool
	year                      string
	hasYear                   bool
	month                     string
	hasMonth                  bool
	day                       string
	hasDay                    bool
	dayPeriod                 string
	hasDayPeriod              bool
	hour                      string
	hasHour                   bool
	minute                    string
	hasMinute                 bool
	second                    string
	hasSecond                 bool
	hourCycle                 string
	hasHourCycle              bool
	hour12                    bool
	hasHour12                 bool
	dateStyle                 string
	hasDateStyle              bool
	timeStyle                 string
	hasTimeStyle              bool
	fractionalSecondDigits    int
	hasFractionalSecondDigits bool
}

func defaultConfig() config {
	return config{localeMatcher: string(BestFitLocaleMatcher), formatMatcher: string(BestFitFormatMatcher)}
}

func applyOptions(cfg *config, opts Options) {
	ecma402.ApplyOptionInput(&cfg.calendar, &cfg.hasCalendar, opts.Calendar)
	ecma402.ApplyOptionInput(&cfg.numberingSystem, &cfg.hasNumberingSystem, opts.NumberingSystem)
	ecma402.ApplyOptionInput(&cfg.localeMatcher, &cfg.hasLocaleMatcher, opts.LocaleMatcher)
	ecma402.ApplyOptionInput(&cfg.formatMatcher, &cfg.hasFormatMatcher, opts.FormatMatcher)
	ecma402.ApplyOptionInput(&cfg.timeZone, &cfg.hasTimeZone, opts.TimeZone)
	ecma402.ApplyOptionInput(&cfg.timeZoneName, &cfg.hasTimeZoneName, opts.TimeZoneName)
	ecma402.ApplyOptionInput(&cfg.weekday, &cfg.hasWeekday, opts.Weekday)
	ecma402.ApplyOptionInput(&cfg.era, &cfg.hasEra, opts.Era)
	ecma402.ApplyOptionInput(&cfg.year, &cfg.hasYear, opts.Year)
	ecma402.ApplyOptionInput(&cfg.month, &cfg.hasMonth, opts.Month)
	ecma402.ApplyOptionInput(&cfg.day, &cfg.hasDay, opts.Day)
	ecma402.ApplyOptionInput(&cfg.dayPeriod, &cfg.hasDayPeriod, opts.DayPeriod)
	ecma402.ApplyOptionInput(&cfg.hour, &cfg.hasHour, opts.Hour)
	ecma402.ApplyOptionInput(&cfg.minute, &cfg.hasMinute, opts.Minute)
	ecma402.ApplyOptionInput(&cfg.second, &cfg.hasSecond, opts.Second)
	ecma402.ApplyOptionInput(&cfg.hourCycle, &cfg.hasHourCycle, opts.HourCycle)
	ecma402.ApplyOptionInput(&cfg.hour12, &cfg.hasHour12, opts.Hour12)
	ecma402.ApplyOptionInput(&cfg.dateStyle, &cfg.hasDateStyle, opts.DateStyle)
	ecma402.ApplyOptionInput(&cfg.timeStyle, &cfg.hasTimeStyle, opts.TimeStyle)
	ecma402.ApplyOptionInput(&cfg.fractionalSecondDigits, &cfg.hasFractionalSecondDigits, opts.FractionalSecondDigits)
}

func (c config) validateLocaleOptions(locName string) error {
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "localeMatcher", c.localeMatcher, c.hasLocaleMatcher, dateTimeLocaleMatcherValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateUnicodeTypeOptionInput(dateTimeFormatOwner, "calendar", c.calendar, locName, c.hasCalendar); err != nil {
		return err
	}
	if err := ecma402.ValidateUnicodeTypeOptionInput(dateTimeFormatOwner, "numberingSystem", c.numberingSystem, locName, c.hasNumberingSystem); err != nil {
		return err
	}
	return ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "hourCycle", c.hourCycle, c.hasHourCycle, dateTimeHourCycleValues[:])
}

func (c config) validateFormatOptions(locName string) error {
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "weekday", c.weekday, c.hasWeekday, dateTimeFieldStyleValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "era", c.era, c.hasEra, dateTimeFieldStyleValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "year", c.year, c.hasYear, dateTimeNumericStyleValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "month", c.month, c.hasMonth, dateTimeMonthStyleValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "day", c.day, c.hasDay, dateTimeNumericStyleValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "dayPeriod", c.dayPeriod, c.hasDayPeriod, dateTimeFieldStyleValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "hour", c.hour, c.hasHour, dateTimeNumericStyleValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "minute", c.minute, c.hasMinute, dateTimeNumericStyleValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "second", c.second, c.hasSecond, dateTimeNumericStyleValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateIntegerOption(dateTimeFormatOwner, locName, "fractionalSecondDigits", c.fractionalSecondDigits, 1, 3, c.hasFractionalSecondDigits); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "timeZoneName", c.timeZoneName, c.hasTimeZoneName, dateTimeZoneNameValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "formatMatcher", c.formatMatcher, c.hasFormatMatcher, dateTimeFormatMatcherValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "dateStyle", c.dateStyle, c.hasDateStyle, dateTimeStyleValues[:]); err != nil {
		return err
	}
	if err := ecma402.ValidateStringOption(dateTimeFormatOwner, locName, "timeStyle", c.timeStyle, c.hasTimeStyle, dateTimeStyleValues[:]); err != nil {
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
	case c.hasFractionalSecondDigits:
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
