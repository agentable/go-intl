package datetimeformat

import (
	"time"

	cldrtimezone "github.com/agentable/go-intl/internal/cldr/timezone"
	"github.com/agentable/go-intl/internal/tz"
)

func (f *DateTimeFormat) timeZonePatternName(width int, t time.Time) string {
	form := cldrtimezone.TimeZoneNameShort
	if width >= 4 {
		form = cldrtimezone.TimeZoneNameLong
	}
	return f.localizedTimeZonePatternName(form, width, t)
}

func (f *DateTimeFormat) genericTimeZonePatternName(width int, t time.Time) string {
	form := cldrtimezone.TimeZoneNameShortGeneric
	if width >= 4 {
		form = cldrtimezone.TimeZoneNameLongGeneric
	}
	return f.localizedTimeZonePatternName(form, width, t)
}

func (f *DateTimeFormat) offsetTimeZonePatternName(t time.Time) string {
	_, info := resolvedTimeZoneInfo(f.resolved.TimeZone, f.location, t)
	form := cldrtimezone.TimeZoneNameShortOffset
	if f.resolved.TimeZoneName == LongOffsetTimeZoneName {
		form = cldrtimezone.TimeZoneNameLongOffset
	}
	return cldrtimezone.GMTOffsetName(cldrtimezone.Locale(f.cldrLoc), info.OffsetMs, form, f.resolved.NumberingSystem)
}

func (f *DateTimeFormat) localizedTimeZonePatternName(form cldrtimezone.TimeZoneName, width int, t time.Time) string {
	loc := cldrtimezone.Locale(f.cldrLoc)
	zone, info := resolvedTimeZoneInfo(f.resolved.TimeZone, f.location, t)
	useStandard := false
	if !info.IsDST && (form == cldrtimezone.TimeZoneNameShortGeneric || form == cldrtimezone.TimeZoneNameLongGeneric) {
		const neighborhood = 184 * 24 * time.Hour
		useStandard = !tz.HasDSTBetween(f.location, t.Add(-neighborhood), t.Add(neighborhood))
	}
	if zone != "" && zone != "Local" {
		if name := cldrtimezone.TimeZoneDisplayName(loc, zone, form, info.IsDST, useStandard, t.UnixMilli(), info.OffsetMs, f.resolved.NumberingSystem); name != "" {
			return name
		}
	}
	return cldrtimezone.GMTOffsetName(loc, info.OffsetMs, form, f.resolved.NumberingSystem)
}

func resolvedTimeZoneInfo(zone string, location *time.Location, t time.Time) (string, tz.ZoneInfo) {
	if location != nil {
		return zone, tz.LookupAt(location, t)
	}
	if zone == "" {
		zone = "UTC"
	}
	return zone, tz.LookupAt(time.UTC, t)
}
