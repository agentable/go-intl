package datetimeformat

import (
	"testing"
	"time"
)

func mustDateFormat(_ *testing.T, f *DateTimeFormat, instant time.Time) string {
	return f.Format(instant)
}

func mustDateFormatToParts(_ *testing.T, f *DateTimeFormat, instant time.Time) []Part {
	return f.FormatToParts(instant)
}

func mustDateFormatRange(_ *testing.T, f *DateTimeFormat, start, end time.Time) string {
	return f.FormatRange(start, end)
}

func mustDateFormatRangeToParts(_ *testing.T, f *DateTimeFormat, start, end time.Time) []RangePart {
	return f.FormatRangeToParts(start, end)
}
