package datetimeformat

import (
	"math"
	"time"

	cldrtimezone "github.com/agentable/go-intl/internal/cldr/timezone"
	"github.com/agentable/go-intl/internal/tz"
)

func (f *DateTimeFormat) timeZonePatternName(width int, t time.Time) string {
	form := cldrtimezone.TimeZoneNameShort
	if width >= 4 {
		form = cldrtimezone.TimeZoneNameLong
	}
	return f.localizedTimeZonePatternName(form, t)
}

func (f *DateTimeFormat) genericTimeZonePatternName(width int, t time.Time) string {
	form := cldrtimezone.TimeZoneNameShortGeneric
	if width >= 4 {
		form = cldrtimezone.TimeZoneNameLongGeneric
	}
	return f.localizedTimeZonePatternName(form, t)
}

func (f *DateTimeFormat) offsetTimeZonePatternName(t time.Time) string {
	_, info := resolvedTimeZoneInfo(f.resolved.TimeZone, f.location, t)
	form := cldrtimezone.TimeZoneNameShortOffset
	if f.resolved.TimeZoneName == LongOffsetTimeZoneName {
		form = cldrtimezone.TimeZoneNameLongOffset
	}
	return cldrtimezone.GMTOffsetName(cldrtimezone.Locale(f.cldrLoc), info.OffsetMs, form, f.resolved.NumberingSystem)
}

func (f *DateTimeFormat) localizedTimeZonePatternName(form cldrtimezone.TimeZoneName, t time.Time) string {
	loc := cldrtimezone.Locale(f.cldrLoc)
	zone, info := resolvedTimeZoneInfo(f.resolved.TimeZone, f.location, t)
	// A canonical offset has no zone or metazone display name.
	if zone != "" && zone != "Local" && zone[0] != '+' && zone[0] != '-' {
		useStandard := false
		if !info.IsDST && (form == cldrtimezone.TimeZoneNameShortGeneric || form == cldrtimezone.TimeZoneNameLongGeneric) {
			const neighborhood = 184 * 24 * time.Hour
			useStandard = !tz.HasDSTBetween(f.location, t.Add(-neighborhood), t.Add(neighborhood))
		}
		if name := cldrtimezone.TimeZoneDisplayName(loc, zone, form, info.IsDST, useStandard, metazoneMillis(t), info.OffsetMs, f.resolved.NumberingSystem); name != "" {
			return name
		}
	}
	return cldrtimezone.GMTOffsetName(loc, info.OffsetMs, form, f.resolved.NumberingSystem)
}

// CLDR metazone periods start at MinInt64 and exclude the MaxInt64 sentinel.
// Bound only the lookup key before UnixMilli can overflow.
func metazoneMillis(t time.Time) int64 {
	if t.Before(time.UnixMilli(math.MinInt64)) {
		return math.MinInt64
	}
	if !t.Before(time.UnixMilli(math.MaxInt64)) {
		return math.MaxInt64 - 1
	}
	return t.UnixMilli()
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
