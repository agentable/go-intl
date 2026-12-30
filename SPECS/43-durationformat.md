# Durations

Format a typed `Duration` with signed `int64` components from years through nanoseconds (or convert a `time.Duration` via `FromStd`). These components retain their calendar/clock meaning without collapsing years or months into elapsed nanoseconds. All nonzero fields share one sign. Years, months and weeks have magnitude below 2^32 individually. The absolute normalized day-through-nanosecond value must be below 2^53 seconds. Reject invalid records before producing output.

Resolve long, short, narrow or digital style and per-unit style/display from largest unit to smallest. Short is the default. Reject illegal numeric/non-numeric transitions and fractional display combinations. Fractional digits range from zero through nine, with omission distinct from explicit zero (`new(0)`). Digital clocks use the locale time separator and compatible hour/minute/second widths.

In Node fixtures, `fractionalDigits: null` converts to zero. For a digital
duration of −123456789 nanoseconds in English, both `null` and `0` produce
`-0:00:00`. Omitting the option produces `-0:00:00.123456789`.

`ResolveStyle(base, unit, style, display, previous)` checks a single unit
before the caller reads the next. Use plural option names from `years` to
`nanoseconds`. Start with an empty previous style and pass each result to
the next call. After a numeric or two-digit clock unit, minutes and seconds
resolve to `2-digit` whether omitted or set to `numeric` or `2-digit`.
For subseconds following a numeric clock or another numeric subsecond unit,
use `numeric` and omit the display option or set it to `auto`. Numeric
subseconds return `fractional` for the next call's `previous` argument.
The corresponding option and `ResolvedOptions` use `numeric`.

Check the base style, unit name, previous style and current options in
that order. Invalid combinations return the empty style and
an error matching `intl.ErrInvalidOption` with the offending option name.
For an unknown previous style the error names `previous`, records the
rejected value and leaves the locale empty.

Roll smaller fractional units into the selected larger unit in exact
decimal arithmetic. Decide whether to display seconds before truncating
to the selected final precision. Choose the [plural form](40-pluralrules.md)
of the unit from the truncated decimal. Keep zero minutes between displayed
hours and seconds even when `MinutesDisplay` is `auto`. The first displayed
component owns the sign, including when leading zero components are present.
When a unit word expresses the count without digits, keep the minus sign
before the word. Its sign and direction marks carry the same unit. For
example, a negative duration of one day and three hours in long Arabic
places the only sign on the day. In `ar`, long style renders one second as
`ثانية` and negative one second as `"\u200e-ثانية"` in JSON.

Treat the numeric clock as a single list item. Use the time separator only
between displayed numeric fields. For example, in `en`, 3 minutes and 4 seconds
give `3 min, 4` with `Seconds: NumericUnitStyle` and `3:04` with
`Minutes: NumericUnitStyle`. All fields use the resolved numbering system.
In `ar-EG`, a digital clock displays `١:٠٢:٠٣` by default and `1:02:03` with
`NumberingSystem: "latn"`. The [Node observations](../durationformat/testdata/divergences.md)
record differences in signs, digits, clock separators, precision and unit forms.

Share the pure decimal formatting kernel (`internal/ecma402/numberformat`) and unit/list data without pulling in currency data. A service locale requires unit, number, list and plural data.

Joining the values from `FormatToParts` gives the same text as `Format` and the suffix written by `AppendFormat`. Embedded number parts carry their unit, including embedded literals. Digital separators and list connectors are unitless. Callers can modify the returned slice without affecting later calls.

`Duration{}` is a valid zero duration controlled by display defaults. When all units are omitted from the output, `Format` returns an empty string and `FormatToParts` returns a non-nil empty slice. For example, zero seconds in `en` produces no parts with default options and displays `0:00:00` in digital style.
