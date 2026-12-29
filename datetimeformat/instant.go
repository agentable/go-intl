package datetimeformat

import "time"

// normalizeInstant strips any monotonic clock reading and truncates
// sub-millisecond nanoseconds toward zero (matching ECMA-402 millisecond precision)
// while accepting the full Go time.Time range without error.
func normalizeInstant(t time.Time) time.Time {
	return normalizeInstantInLocation(t, time.UTC)
}

func normalizeInstantInLocation(t time.Time, loc *time.Location) time.Time {
	// Unix seconds can wrap before MinInt64. Adjust the original instant instead.
	if rem := time.Duration(t.Nanosecond()) % time.Millisecond; rem != 0 {
		if t.Before(time.Unix(0, 0)) {
			rem -= time.Millisecond
		}
		t = t.Add(-rem)
	}
	if loc != nil {
		return t.In(loc)
	}
	return t.UTC()
}
