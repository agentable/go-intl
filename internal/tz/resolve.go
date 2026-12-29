package tz

import (
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/agentable/go-intl/internal/tz/registry"
)

type ZoneInfo struct {
	Name     string
	OffsetMs int64
	IsDST    bool
	Abbrv    string
}

// locationCache memoizes successful canonical-name → *time.Location lookups.
// Both IANA names and canonical offset strings share the cache; the two key
// spaces are disjoint because offset keys begin with '+' or '-'.
var locationCache sync.Map

const (
	minCachedOffsetMinutes = -14 * 60
	maxCachedOffsetMinutes = 14 * 60
)

var fixedOffsetLocations [maxCachedOffsetMinutes - minCachedOffsetMinutes + 1]atomic.Pointer[time.Location]

func Resolve(name string) (*time.Location, error) {
	if isOffsetName(name) {
		minutes, err := parseOffsetMinutes(name)
		if err != nil {
			return nil, err
		}
		if minutes >= minCachedOffsetMinutes && minutes <= maxCachedOffsetMinutes {
			slot := &fixedOffsetLocations[minutes-minCachedOffsetMinutes]
			if loc := slot.Load(); loc != nil {
				return loc, nil
			}
			loc := time.FixedZone(canonicalOffsetString(minutes), minutes*60)
			if slot.CompareAndSwap(nil, loc) {
				return loc, nil
			}
			return slot.Load(), nil
		}
		canonical := canonicalOffsetString(minutes)
		return cachedLocation(canonical, func() (*time.Location, error) {
			return time.FixedZone(canonical, minutes*60), nil
		})
	}
	record, ok := registry.LookupIdentifier(name)
	if !ok {
		return nil, invalidTimeZone(name)
	}
	canonical := record.Primary
	return cachedLocation(canonical, func() (*time.Location, error) {
		loc, err := time.LoadLocation(canonical)
		if err != nil {
			return nil, unavailableTimeZone(canonical, err)
		}
		return loc, nil
	})
}

func cachedLocation(name string, load func() (*time.Location, error)) (*time.Location, error) {
	if v, ok := locationCache.Load(name); ok {
		return v.(*time.Location), nil
	}
	loc, err := load()
	if err != nil {
		return nil, err
	}
	actual, _ := locationCache.LoadOrStore(name, loc)
	return actual.(*time.Location), nil
}

func CanonicalLink(name string) string {
	record, ok := registry.LookupIdentifier(name)
	if !ok {
		return name
	}
	return record.Primary
}

func LookupAt(loc *time.Location, t time.Time) ZoneInfo {
	local := t
	if local.Location() != loc {
		local = t.In(loc)
	}
	name, offset := local.Zone()
	return ZoneInfo{Name: loc.String(), OffsetMs: int64(offset) * 1000, IsDST: local.IsDST(), Abbrv: name}
}

// HasDSTBetween reports whether a DST period intersects [start, end).
// It walks actual zone periods, including short seasons between the endpoints.
func HasDSTBetween(loc *time.Location, start, end time.Time) bool {
	// ZoneBounds uses Unix seconds, which wrap before the earliest lookup.
	if first := time.Unix(math.MinInt64, 0); start.Before(first) {
		start = first
	}
	for cursor := start.In(loc); cursor.Before(end); {
		if cursor.IsDST() {
			return true
		}
		_, next := cursor.ZoneBounds()
		if next.IsZero() {
			return false
		}
		if !next.After(cursor) {
			// Go's POSIX tail uses a 365-day synthetic year end, even in
			// leap years. Resume at the next UTC year to reach its rules.
			next = time.Date(cursor.UTC().Year()+1, 1, 1, 0, 0, 0, 0, time.UTC)
		}
		cursor = next.In(loc)
	}
	return false
}
