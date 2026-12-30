package locale

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"slices"
	"strconv"
	"sync"
	"time"

	intl "github.com/agentable/go-intl"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	"github.com/agentable/go-intl/internal/localeid"
	"github.com/agentable/go-intl/internal/localematcher"
	tzregistry "github.com/agentable/go-intl/internal/tz/registry"
)

// WeekInfo describes the first day of the week and the individual weekend
// days. Go uses [time.Sunday] (0) for Sunday. JSON uses 7.
type WeekInfo struct {
	FirstDay time.Weekday `json:"firstDay"`
	// Weekend lists each day in order, including both endpoints.
	Weekend []time.Weekday `json:"weekend"`
}

// TextDirection identifies a locale's writing direction.
type TextDirection string

const (
	// LTR indicates left-to-right text direction.
	LTR TextDirection = "ltr"
	// RTL indicates right-to-left text direction.
	RTL TextDirection = "rtl"
)

// TextInfo describes the writing direction of a locale.
type TextInfo struct {
	// Direction is the locale text direction, or empty when unknown.
	Direction TextDirection `json:"direction,omitempty"`
}

type weekInfoJSON struct {
	FirstDay isoWeekday   `json:"firstDay"`
	Weekend  []isoWeekday `json:"weekend"`
}

type isoWeekday int

// Use the encoder's current field or array position for weekday errors.
type weekInfoOutput WeekInfo

var encodeWeekdays = json.WithMarshalers(json.MarshalToFunc(func(enc *jsontext.Encoder, day time.Weekday) error {
	if day < time.Sunday || day > time.Saturday {
		field := "firstDay"
		if kind, _ := enc.StackIndex(enc.StackDepth()); kind == jsontext.KindBeginArray {
			field = "weekend"
		}
		return intl.NewError(intl.InvalidValue, "locale", field, strconv.Itoa(int(day)), "", "a time.Weekday from 0 through 6", nil)
	}
	if day == time.Sunday {
		day = 7
	}
	return json.MarshalEncode(enc, int(day))
}))

// MarshalJSON emits ECMA-402 weekday numbers, Monday=1 through Sunday=7.
// It rejects Go weekdays outside [time.Sunday] through [time.Saturday].
func (w WeekInfo) MarshalJSON() ([]byte, error) {
	return json.Marshal(weekInfoOutput(w), encodeWeekdays)
}

// MarshalJSONTo encodes the record with the caller's JSON options.
func (w WeekInfo) MarshalJSONTo(enc *jsontext.Encoder) error {
	if w.Weekend == nil {
		w.Weekend = []time.Weekday{}
	}
	return json.MarshalEncode(enc, weekInfoOutput(w), encodeWeekdays)
}

// Validate each day while the decoder still points to its field or array index.
func (d *isoWeekday) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	null := dec.PeekKind() == jsontext.KindNull
	var day time.Weekday
	if err := json.UnmarshalDecode(dec, &day); err != nil {
		return err
	}
	if day < 1 || day > 7 || null {
		field := "firstDay"
		if kind, _ := dec.StackIndex(dec.StackDepth()); kind == jsontext.KindBeginArray {
			field = "weekend"
		}
		value := strconv.Itoa(int(day))
		if null {
			value = "null"
		}
		return invalidLocaleValue(field, value, nil)
	}
	*d = isoWeekday(day)
	return nil
}

// UnmarshalJSON restores Go weekdays from the Monday=1 through Sunday=7
// numbers emitted by MarshalJSON. Invalid data leaves w unchanged.
func (w *WeekInfo) UnmarshalJSON(data []byte) error {
	var v weekInfoJSON
	if err := json.Unmarshal(data, &v); err != nil {
		if errors.Is(err, intl.ErrInvalidValue) {
			return err
		}
		return invalidLocaleValue("weekInfo", "", err)
	}
	return w.setWeekdays(v)
}

// UnmarshalJSONFrom decodes the record with the caller's JSON options.
func (w *WeekInfo) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v weekInfoJSON
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		if errors.Is(err, intl.ErrInvalidValue) || errors.Is(err, json.ErrUnknownName) {
			return err
		}
		// Keep the decoder's full field path and the existing Intl error kind.
		if e, ok := errors.AsType[*json.SemanticError](err); ok {
			detail := *e
			detail.Err = invalidLocaleValue("weekInfo", "", e.Err)
			return &detail
		}
		return err
	}
	return w.setWeekdays(v)
}

func (w *WeekInfo) setWeekdays(v weekInfoJSON) error {
	if v.FirstDay == 0 {
		return invalidLocaleValue("firstDay", "", nil)
	}
	if v.Weekend == nil {
		return invalidLocaleValue("weekend", "", nil)
	}
	weekend := make([]time.Weekday, len(v.Weekend))
	for i, day := range v.Weekend {
		weekend[i] = time.Weekday(day % 7)
	}
	*w = WeekInfo{FirstDay: time.Weekday(v.FirstDay % 7), Weekend: weekend}
	return nil
}

var supportedCalendars = [...]string{"gregory", "iso8601"}

// Calendars returns the explicit calendar as a single entry when present,
// even if a formatter lacks support for it. Otherwise it returns supported
// regional preferences, falling back to "gregory".
func (l Locale) Calendars() []string {
	if value, present := l.ext.keyword("ca"); present {
		return []string{l.compactValue(value)}
	}
	preference := l.regionPreference()
	region, _ := preference.lookupRegion(cldrlocale.HasCalendarPreference)
	calendars := cldrlocale.CalendarPreference(region)
	out := make([]string, 0, len(calendars))
	for _, calendar := range calendars {
		if slices.Contains(supportedCalendars[:], calendar) && !slices.Contains(out, calendar) {
			out = append(out, calendar)
		}
	}
	if len(out) == 0 {
		return []string{"gregory"}
	}
	return out
}

func (l Locale) Collations() []string {
	if value, present := l.ext.keyword("co"); present {
		return []string{l.compactValue(value)}
	}
	return []string{"emoji", "eor"}
}

func (l Locale) HourCycles() []string {
	if value, present := l.ext.keyword("hc"); present {
		return []string{l.compactValue(value)}
	}
	preference := l.regionPreference()
	return cldrlocale.HourCyclePreference(l.Language(), preference.regionOverride, preference.region)
}

var numberingSystemMatcher = sync.OnceValue(func() *localematcher.Matcher {
	locales := slices.DeleteFunc(cldrlocale.AvailableLocales(), func(tag string) bool {
		return tag == "und"
	})
	return localematcher.NewMatcher(locales, cldrlocale.Maximize)
})

// NumberingSystems returns the explicit numbering system or the locale
// default as a single entry. Missing default data falls back to "latn".
func (l Locale) NumberingSystems() []string {
	if value, present := l.ext.keyword("nu"); present {
		return []string{l.compactValue(value)}
	}
	match := numberingSystemMatcher().Match([]string{l.tag.String()}, "", localematcher.AlgorithmLookup)
	if resolved, ok := cldrlocale.ResolveLocale(match.DataLocale); ok {
		if numberingSystem := resolved.DefaultNumberingSystem(); numberingSystem != "" {
			return []string{numberingSystem}
		}
	}
	return []string{"latn"}
}

// TimeZones returns a caller-owned list of zones for the explicit region.
// It returns nil for a missing region and a non-nil empty slice for a region
// with no known zones.
func (l Locale) TimeZones() []string {
	region := l.Region()
	if region == "" {
		return nil
	}
	zones := tzregistry.TimeZonesForRegion(region)
	if zones == nil {
		return []string{}
	}
	return zones
}

// WeekInfo returns regional week data. ISO 8601 weeks start on Monday unless
// a recognized rg or fw keyword overrides the first day.
func (l Locale) WeekInfo() WeekInfo {
	preference := l.regionPreference()
	region, overridden := preference.lookupRegion(cldrlocale.HasWeekPreference)
	start, end := cldrlocale.Weekend(region)
	weekend := weekdaysBetween(start, end)
	first := cldrlocale.FirstDayOfWeek(region)
	if day := slices.Index(weekdayTypes[:], l.ext.keywordValue("fw")); day >= 0 {
		first = time.Weekday(day)
	} else if !overridden && l.Calendar() == "iso8601" {
		first = time.Monday
	}
	return WeekInfo{FirstDay: first, Weekend: weekend}
}

// TextInfo uses the likely script only when the tag omits a script.
// An unknown script leaves Direction empty.
func (l Locale) TextInfo() TextInfo {
	lang, script, region := localeid.Parts(l.tag)
	if script == "" {
		_, script, _, _ = cldrlocale.MaximizeSubtags(lang, script, region)
	}
	if direction, ok := cldrlocale.TextDirection(script); ok {
		return TextInfo{Direction: TextDirection(direction)}
	}
	return TextInfo{}
}

func (l Locale) maximizedRegion() string {
	// RegionPreference canonicalizes the inferred base, including variant aliases.
	base := Locale{tag: localeid.Tag(localeid.BaseName(l.tag))}
	return base.Maximize().Region()
}

type regionPreference struct {
	region         string
	regionOverride string
}

func (l Locale) regionPreference() regionPreference {
	region := l.Region()
	if region == "" {
		region = l.canonicalUnicodeSubdivision("sd")
	}
	if region == "" {
		region = l.maximizedRegion()
	}
	if region == "" {
		region = "001"
	}
	return regionPreference{region: region, regionOverride: l.canonicalUnicodeSubdivision("rg")}
}

func (p regionPreference) lookupRegion(hasData func(string) bool) (region string, overridden bool) {
	if p.regionOverride != "" && hasData(p.regionOverride) {
		return p.regionOverride, true
	}
	return p.region, false
}

func (l Locale) canonicalUnicodeSubdivision(key string) string {
	region, ok := localeid.UnicodeSubdivisionRegion(l.ext.keywordValue(key))
	if !ok {
		return ""
	}
	return localeid.CanonicalRegion("und", "", region, cldrlocale.MaximizeSubtags)
}

func weekdaysBetween(start, end time.Weekday) []time.Weekday {
	weekend := []time.Weekday{start}
	for day := start; day != end; {
		day = (day + 1) % 7
		weekend = append(weekend, day)
	}
	return weekend
}
