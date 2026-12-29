package datetimeformat

import (
	"errors"
	"sync"
	"time"

	cldrdate "github.com/agentable/go-intl/internal/cldr/date"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
	"github.com/agentable/go-intl/internal/ecma402"
	"github.com/agentable/go-intl/internal/localematcher"
	"github.com/agentable/go-intl/internal/numbering"
	"github.com/agentable/go-intl/internal/tz"
	"github.com/agentable/go-intl/locale"
)

// DateTimeFormat formats instants and intervals in the time zone resolved at
// construction. Equal instants format identically regardless of their original
// locations. A formatter is safe for concurrent use.
type DateTimeFormat struct {
	resolved          ResolvedOptions
	hasHour12Resolved bool
	hour12Resolved    bool
	cldrLoc           cldrdate.Locale
	dayPeriodLoc      cldrdate.Locale
	gregorian         *cldrdate.Gregorian
	patterns          *patternData
	formatMatcher     FormatMatcher
	fractionalDecimal string
	location          *time.Location
	digits            numbering.DigitMapper
	uses24Hour        bool
	pattern           selectedPattern
	rangeOnce         sync.Once
	rangeRecord       rangePatternRecord
}

const timeZoneExpected = "a supported IANA time-zone name or UTC offset identifier"

var dateLocaleMatcher = sync.OnceValue(func() *localematcher.Matcher {
	return localematcher.NewMatcher(cldrdate.SupportedLocales(), cldrlocale.Maximize)
})

// New constructs a DateTimeFormat for a single BCP 47 locale tag (or empty
// string for the default locale).
func New(tag string, opts Options) (*DateTimeFormat, error) {
	locales, err := ecma402.ParseSingleLocale(tag)
	if err != nil {
		return nil, err
	}
	return NewForLocales(locales, opts)
}

// NewForLocales constructs a DateTimeFormat from a prioritized list of locales.
func NewForLocales(locales locale.List, opts Options) (*DateTimeFormat, error) {
	validationLocale := ecma402.ValidationLocale(locales)
	validationLocaleName := validationLocale.String()
	cfg := configFromOptions(opts)
	if err := cfg.validateLocaleOptions(validationLocaleName); err != nil {
		return nil, err
	}

	resolution := resolveLocale(locales, validationLocale, cfg)
	calendar := resolution.calendar
	timeZone, location, err := resolveTimeZone(validationLocaleName, cfg)
	if err != nil {
		return nil, err
	}
	if err := cfg.validateFormatOptions(validationLocaleName); err != nil {
		return nil, err
	}
	// DateTimeStyleFormat ignores the component matcher, including when
	// adapting the hour cycle or selecting interval patterns.
	if cfg.dateStyle != "" || cfg.timeStyle != "" {
		cfg.formatMatcher = BestFitFormatMatcher
	}
	cfg = withDefaultDateFields(cfg)
	hourCycle, hour12 := resolveHourCycle(cfg, resolution.hourCycle, resolution.locale.String())
	cldrLoc := resolution.cldrLoc
	gregorian := cldrdate.GregorianView(cldrLoc)
	formats := &gregorian.Patterns
	if calendar == "iso8601" {
		formats = cldrdate.ISO8601Patterns(cldrLoc)
	}
	patterns := patternDataFor(formats)
	numberingSystem := resolution.numberingSystem

	resolved := ResolvedOptions{
		Locale:                 resolution.locale,
		Calendar:               calendar,
		NumberingSystem:        numberingSystem,
		TimeZone:               timeZone,
		HourCycle:              hourCycle,
		Hour12:                 hour12,
		Weekday:                cfg.weekday,
		Era:                    cfg.era,
		Year:                   cfg.year,
		Month:                  cfg.month,
		Day:                    cfg.day,
		DayPeriod:              cfg.dayPeriod,
		Hour:                   cfg.hour,
		Minute:                 cfg.minute,
		Second:                 cfg.second,
		FractionalSecondDigits: cfg.fractionalSecondDigits,
		TimeZoneName:           cfg.timeZoneName,
		DateStyle:              cfg.dateStyle,
		TimeStyle:              cfg.timeStyle,
	}

	uses24Hour := resolvedUses24HourTime(resolved)
	pat := selectPattern(patterns, cfg.formatMatcher, resolved, uses24Hour)
	pat.applyResolvedComponents(&resolved)
	uses24Hour = resolvedUses24HourTime(resolved)
	pat.compilePrograms()
	dayPeriodLoc := cldrLoc
	if pat.timeFormat.DayPeriod != "" {
		dayPeriodLoc = cldrdate.DayPeriodLocale(cldrLoc, resolved.Locale.Language())
	}
	fractionalDecimal := ""
	if resolved.FractionalSecondDigits != 0 {
		dec := cldrnumber.Locale(cldrLoc).NumberSymbols(numberingSystem).Decimal
		if dec == "" {
			return nil, ecma402.UnsupportedOptionErrorExpected(dateTimeFormatOwner, "numberingSystem", numberingSystem, resolution.locale.String(), "generated decimal symbols", nil)
		}
		fractionalDecimal = dec
		pat.timeProgram.localizeFractionalSeparators(dec)
	}
	hasHour12Resolved := resolved.Hour12 != nil
	hour12Resolved := false
	if hasHour12Resolved {
		hour12Resolved = *resolved.Hour12
		resolved.Hour12 = nil
	}
	return &DateTimeFormat{
		resolved:          resolved,
		hasHour12Resolved: hasHour12Resolved,
		hour12Resolved:    hour12Resolved,
		cldrLoc:           cldrLoc,
		dayPeriodLoc:      dayPeriodLoc,
		gregorian:         gregorian,
		patterns:          patterns,
		formatMatcher:     cfg.formatMatcher,
		fractionalDecimal: fractionalDecimal,
		location:          location,
		digits:            numbering.NewDigitMapper(numberingSystem),
		uses24Hour:        uses24Hour,
		pattern:           pat,
	}, nil
}

type localeResolution struct {
	locale          locale.Locale
	cldrLoc         cldrdate.Locale
	calendar        string
	numberingSystem string
	hourCycle       string
}

var (
	dateExtensionKeysAll = [...]ecma402.UnicodeExtensionKey{
		ecma402.UnicodeExtensionKeyCalendar,
		ecma402.UnicodeExtensionKeyHourCycle,
		ecma402.UnicodeExtensionKeyNumberingSystem,
	}
	dateExtensionKeysNoHC = [...]ecma402.UnicodeExtensionKey{
		ecma402.UnicodeExtensionKeyCalendar,
		ecma402.UnicodeExtensionKeyNumberingSystem,
	}
)

func resolveLocale(locales locale.List, fallback locale.Locale, cfg config) localeResolution {
	var options [3]ecma402.UnicodeExtensionOption
	var optionSlice []ecma402.UnicodeExtensionOption
	var keys []ecma402.UnicodeExtensionKey
	if cfg.hasHour12 {
		// hour12 makes hc irrelevant, including an equal Unicode hc value.
		options[0] = ecma402.UnicodeExtensionOption{Key: ecma402.UnicodeExtensionKeyCalendar, Value: cfg.calendar}
		options[1] = ecma402.UnicodeExtensionOption{Key: ecma402.UnicodeExtensionKeyNumberingSystem, Value: cfg.numberingSystem}
		optionSlice = options[:2]
		keys = dateExtensionKeysNoHC[:]
	} else {
		options[0] = ecma402.UnicodeExtensionOption{Key: ecma402.UnicodeExtensionKeyCalendar, Value: cfg.calendar}
		options[1] = ecma402.UnicodeExtensionOption{Key: ecma402.UnicodeExtensionKeyHourCycle, Value: string(cfg.hourCycle)}
		options[2] = ecma402.UnicodeExtensionOption{Key: ecma402.UnicodeExtensionKeyNumberingSystem, Value: cfg.numberingSystem}
		optionSlice = options[:]
		keys = dateExtensionKeysAll[:]
	}
	resolution := ecma402.ResolveConstructorLocale(ecma402.ConstructorLocaleOptions{
		Locales:               locales,
		Fallback:              fallback,
		LocaleMatcher:         cfg.localeMatcher,
		Matcher:               dateLocaleMatcher(),
		RelevantExtensionKeys: keys,
		OptionValues:          optionSlice,
		LocaleData:            cldrdate.DateLocaleData{},
	})
	cldrLoc := ecma402.ResolveDataLocale(resolution, cldrdate.ResolveLocale)
	calendar := resolution.Extension(ecma402.UnicodeExtensionKeyCalendar)
	if calendar == "" {
		calendar = "gregory"
	}
	numberingSystem := resolution.Extension(ecma402.UnicodeExtensionKeyNumberingSystem)
	if numberingSystem == "" {
		numberingSystem = cldrLoc.DefaultNumberingSystem()
	}
	return localeResolution{
		locale:          resolution.Locale,
		cldrLoc:         cldrLoc,
		calendar:        calendar,
		numberingSystem: numberingSystem,
		hourCycle:       resolution.Extension(ecma402.UnicodeExtensionKeyHourCycle),
	}
}

func resolveTimeZone(locName string, cfg config) (string, *time.Location, error) {
	if cfg.timeZone == "" {
		timeZone, location, err := tz.Default()
		if err != nil {
			return "", nil, unsupportedTimeZone(timeZone, locName, err)
		}
		return timeZone, location, nil
	}
	location, err := resolveExplicitTimeZone(cfg.timeZone, locName)
	if err != nil {
		return "", nil, err
	}
	name := location.String()
	return name, location, nil
}

// CanonicalizeTimeZone returns the primary name or normalized offset for an
// explicit time zone. An empty value is invalid and never selects the host zone.
func CanonicalizeTimeZone(value string) (string, error) {
	location, err := resolveExplicitTimeZone(value, "")
	if err != nil {
		return "", err
	}
	return location.String(), nil
}

func resolveExplicitTimeZone(value, locName string) (*time.Location, error) {
	if value == "" {
		return nil, invalidTimeZone(value, locName, nil)
	}
	location, err := tz.Resolve(value)
	if err != nil {
		if errors.Is(err, tz.ErrInvalidTimeZone) {
			return nil, invalidTimeZone(value, locName, err)
		}
		return nil, unsupportedTimeZone(value, locName, err)
	}
	return location, nil
}

func invalidTimeZone(value, locName string, err error) error {
	return ecma402.InvalidOptionErrorExpected(dateTimeFormatOwner, "timeZone", value, locName, timeZoneExpected, err)
}

func unsupportedTimeZone(value, locName string, err error) error {
	return ecma402.UnsupportedOptionErrorExpected(dateTimeFormatOwner, "timeZone", value, locName, timeZoneExpected, err)
}

func resolveHourCycle(cfg config, resolvedHourCycle, dataLocale string) (HourCycle, *bool) {
	if cfg.hasHour12 {
		resolvedHourCycle = cldrdate.HourCycleFor(dataLocale, cfg.hour12)
	}
	if resolvedHourCycle == "" {
		resolvedHourCycle = string(H23HourCycle)
	}
	hourCycle := HourCycle(resolvedHourCycle)
	return hourCycle, hourCycleImpliesHour12(hourCycle)
}

func hourCycleImpliesHour12(hourCycle HourCycle) *bool {
	switch hourCycle {
	case H11HourCycle, H12HourCycle:
		return new(true)
	case H23HourCycle, H24HourCycle:
		return new(false)
	}
	return nil
}

// AppendFormat appends the formatted date/time for t to dst.
func (f *DateTimeFormat) AppendFormat(dst []byte, t time.Time) []byte {
	t = normalizeInstantInLocation(t, f.location)
	local := gregoryLocalTimeMasked(t, f.pattern.fields)
	return f.pattern.appendTo(f, dst, local)
}

// Format renders t in the formatter’s time zone, truncating sub-millisecond
// precision toward the Unix epoch. It accepts the zero time and dates before
// the common era.
func (f *DateTimeFormat) Format(t time.Time) string {
	var scratch [64]byte
	return string(f.AppendFormat(scratch[:0], t))
}

func withDefaultDateFields(c config) config {
	if c.dateStyle != "" || c.timeStyle != "" || c.weekday != "" || c.year != "" || c.month != "" || c.day != "" || c.dayPeriod != "" || c.hour != "" || c.minute != "" || c.second != "" || c.fractionalSecondDigits != 0 {
		return c
	}
	c.year = NumericFieldStyle
	c.month = NumericMonthStyle
	c.day = NumericFieldStyle
	return c
}
