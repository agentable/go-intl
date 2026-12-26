package datetimeformat

import "time"

// normalizeInstant strips any monotonic clock reading and truncates
// sub-millisecond nanoseconds toward zero (matching ECMA-402 millisecond precision)
// while accepting the full Go time.Time range without error.
func normalizeInstant(t time.Time) time.Time {
	return normalizeInstantInLocation(t, time.UTC)
}

func normalizeInstantInLocation(t time.Time, loc *time.Location) time.Time {
	t = t.Round(0)
	nanos := t.Nanosecond()
	rem := nanos % 1_000_000
	if rem != 0 {
		seconds := t.Unix()
		if seconds < 0 {
			// Truncate toward zero for pre-epoch timestamps.
			t = time.Unix(seconds, int64(nanos-rem)+1_000_000)
		} else {
			t = time.Unix(seconds, int64(nanos-rem))
		}
	}
	if loc != nil {
		return t.In(loc)
	}
	return t.UTC()
}
