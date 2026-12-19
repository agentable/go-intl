package datetimeformat

import (
	"strconv"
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

type DateTimeFormat struct {
	resolved          ResolvedOptions
	cldrLoc           cldrdate.Locale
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

func New(locales locale.List, opts Options) (*DateTimeFormat, error) {
	validationLocale := ecma402.ValidationLocale(locales)
	validationLocaleName := validationLocale.String()
	cfg := defaultConfig()
	applyOptions(&cfg, opts)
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
	cfg = withDefaultDateFields(cfg)
	hourCycle, hour12 := resolveHourCycle(cfg, resolution.hourCycle, resolution.locale.String())
	cldrLoc := resolution.cldrLoc
	patterns := patternDataFor(cldrLoc)
	numberingSystem := resolution.numberingSystem

	resolved := ResolvedOptions{
		Locale:          resolution.locale,
		Calendar:        calendar,
		NumberingSystem: numberingSystem,
		TimeZone:        timeZone,
		HourCycle:       resolvedStringOption[HourCycle](string(hourCycle)),
		Hour12:          hour12,
		Weekday:         resolvedStringOption[FieldStyle](cfg.weekday),
		Era:             resolvedStringOption[FieldStyle](cfg.era),
		Year:            resolvedStringOption[NumericStyle](cfg.year),
		Month:           resolvedStringOption[MonthStyle](cfg.month),
		Day:             resolvedStringOption[NumericStyle](cfg.day),
		DayPeriod:       resolvedStringOption[FieldStyle](cfg.dayPeriod),
		Hour:            resolvedStringOption[NumericStyle](cfg.hour),
		Minute:          resolvedStringOption[NumericStyle](cfg.minute),
		Second:          resolvedStringOption[NumericStyle](cfg.second),
		TimeZoneName:    resolvedStringOption[TimeZoneName](cfg.timeZoneName),
		DateStyle:       resolvedStringOption[Style](cfg.dateStyle),
		TimeStyle:       resolvedStringOption[Style](cfg.timeStyle),
	}
	if cfg.hasFractionalSecondDigits {
		resolved.FractionalSecondDigits = new(cfg.fractionalSecondDigits)
	}

	uses24Hour := resolvedUses24HourTime(resolved)
	pattern := selectPattern(patterns, FormatMatcher(cfg.formatMatcher), resolved, uses24Hour)
	pattern.applyResolvedComponents(&resolved)
	uses24Hour = resolvedUses24HourTime(resolved)
	pattern.compilePrograms()
	fractionalDecimal := ""
	if resolved.FractionalSecondDigits != nil {
		decimal := cldrnumber.Locale(cldrLoc).NumberSymbols(numberingSystem).Decimal
		if decimal == "" {
			return nil, ecma402.UnsupportedOptionErrorExpected(dateTimeFormatOwner, "numberingSystem", numberingSystem, resolution.locale.String(), "generated decimal symbols", nil)
		}
		fractionalDecimal = decimal
		pattern.timeProgram.localizeFractionalSeparators(decimal)
	}
	return &DateTimeFormat{
		resolved:          resolved,
		cldrLoc:           cldrLoc,
		gregorian:         patterns.gregorian,
		patterns:          patterns,
		formatMatcher:     FormatMatcher(cfg.formatMatcher),
		fractionalDecimal: fractionalDecimal,
		location:          location,
		digits:            numbering.NewDigitMapper(numberingSystem),
		uses24Hour:        uses24Hour,
		pattern:           pattern,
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
		options[1] = ecma402.UnicodeExtensionOption{Key: ecma402.UnicodeExtensionKeyHourCycle, Value: cfg.hourCycle}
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
		LocaleData:            dateLocaleData{},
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
	if !cfg.hasTimeZone {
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
	timeZone := location.String()
	return timeZone, location, nil
}

// CanonicalTimeZone resolves an explicit DateTimeFormat time-zone option to
// its primary IANA identifier or canonical UTC offset. It allows embedders
// to validate the option before reading date and time components.
func CanonicalTimeZone(value string) (string, error) {
	location, err := resolveExplicitTimeZone(value, "")
	if err != nil {
		return "", err
	}
	return location.String(), nil
}

func resolveExplicitTimeZone(value, locName string) (*time.Location, error) {
	if value == "" {
		return nil, unsupportedTimeZone(value, locName, nil)
	}
	location, err := tz.Resolve(value)
	if err != nil {
		return nil, unsupportedTimeZone(value, locName, err)
	}
	return location, nil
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

// hourCycleImpliesHour12 maps an hour cycle to its implied hour12 value:
// h11/h12 → true, h23/h24 → false, an unknown cycle → nil (no implication). It
// is the single in-package hourCycle→hour12 derivation.
func hourCycleImpliesHour12(hourCycle HourCycle) *bool {
	switch hourCycle {
	case H11HourCycle, H12HourCycle:
		return new(true)
	case H23HourCycle, H24HourCycle:
		return new(false)
	}
	return nil
}

func (f *DateTimeFormat) Format(t time.Time) (string, error) {
	t, err := normalizeInstant(t, "value")
	if err != nil {
		return "", err
	}
	_, local := gregoryTimeInLocation(t, f.location)
	var scratch [64]byte
	return string(f.pattern.appendTo(f, scratch[:0], local)), nil
}

func withDefaultDateFields(c config) config {
	if c.dateStyle != "" || c.timeStyle != "" || c.weekday != "" || c.year != "" || c.month != "" || c.day != "" || c.dayPeriod != "" || c.hour != "" || c.minute != "" || c.second != "" || c.hasFractionalSecondDigits {
		return c
	}
	c.year = string(NumericFieldStyle)
	c.month = string(NumericMonthStyle)
	c.day = string(NumericFieldStyle)
	return c
}

func twoDigit(value int) string {
	if value < 10 {
		return "0" + strconv.Itoa(value)
	}
	return strconv.Itoa(value)
}
