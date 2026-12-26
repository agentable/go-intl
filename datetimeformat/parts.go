package datetimeformat

import "time"

// FormatToParts formats t as a sequence of typed date/time parts.
func (f *DateTimeFormat) FormatToParts(t time.Time) []Part {
	t = normalizeInstantInLocation(t, f.location)
	local := gregoryLocalTimeMasked(t, f.pattern.fields)
	return f.pattern.parts(f, local)
}
