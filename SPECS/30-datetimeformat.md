# Dates and intervals

A formatter resolves date patterns, calendar, numbering system and time zone at construction. Format any Go `time.Time` as an absolute instant: its Location and monotonic reading do not change the result for equal instants, and `Format`, `AppendFormat`, `FormatToParts`, `FormatRange`, `AppendFormatRange`, and `FormatRangeToParts` accept the full Go `time.Time` range without returning errors.

Truncate instants to milliseconds toward the Unix epoch, preserving BCE
dates and Go's zero time. One nanosecond before `time.Unix(math.MinInt64, 0)`
formats like that instant. One millisecond earlier still shows the preceding
millisecond. For instants before the Unix seconds range, use the earliest
available zone offset and transition state while preserving the full date
and clock time.

Preserve the year and era on both 32-bit and 64-bit systems. Compute the
year within the era before taking the last two digits. For example, year
2147483648 with a short era in `en-US` displays as `2147483648 AD` or
`48 AD`. Compare full years when formatting intervals.

A reversed range preserves caller order. Supported calendars and IANA
time zones are exposed on `datetimeformat`.

## Constructing the formatting context

Validate `formatMatcher` for every request. It selects granular components
only. With `dateStyle` or `timeStyle`, switching matchers leaves the output
unchanged for single instants and intervals.

Granular components and date/time styles have mutually exclusive option combinations. Resolve Unicode calendar, numbering-system and hour-cycle preferences with explicit options. `hour12` takes precedence over `hourCycle` and the locale extension. Select the corresponding localized clock-family pattern so day-period placement survives a cycle change. Resolved options report only the style shortcut or granular fields actually applicable. A malformed calendar identifier is invalid. A well-formed unsupported calendar participates in ordinary locale fallback. Advertise a calendar only with its arithmetic and patterns, including the Gregorian/ISO relationship.

Selecting `iso8601` by calendar option or Unicode extension uses the
[ISO style, component and interval patterns](50-cldr-data.md).
For January 2, 2020, the default fields in `en-US-u-ca-iso8601` produce
`2020-01-02`. Locale-specific names, digits and clock preferences still
apply. The ISO interval patterns can also vary by locale. For example,
the medium date style in `zh-Hans-u-ca-iso8601` gives `2020年1月2–3日`.

The short ISO date and time styles use CLDR's `{1} {0}` connector.
In English with a 24-hour clock this gives `2020-01-02 03:04`.
Node v26.15.0 uses a comma before the space for this combination.

## Display and ranges

Project one normalized instant into the resolved zone, then derive local calendar fields, era and day period from that projection. Fractional seconds render the selected precision under the part type `fractionalSecond`. When this is the only field requested, both matchers preserve the requested one, two or three digits in the output and resolved options. For example, 56 milliseconds at three digits gives `056` with Latin digits. Flexible day periods use displayed precision and localized point/range rules. Compile patterns once and reuse for both strings and parts. [Patterns](31-datetimeformat-skeleton.md) · [Zones](32-datetimeformat-tz.md)

The selected pattern controls weekday context. Keep stand-alone `c` distinct from formatting `E` and `e` when adjusting widths. A weekday-only interval compares the local dates and displays only weekdays. Two Fridays a week apart still produce two endpoints. Adding a time zone name preserves both weekday labels without adding a day number, month or year. Two instants on the same local day can share a single label.

For an interval compare *semantic displayed fields*, including the relevant local date and day period. Do not infer equality solely from concatenated text. Indistinguishable endpoints collapse to shared fields. Choose a locale interval pattern for the greatest differing field when available. Fall back to a pattern distinguishing endpoints, including date context when times on different days would otherwise appear identical. Return each token as `startRange`, `endRange`, or `shared` and preserve the pattern's presentation order.

For dates, compare through the finest selected field even if the locale
has no interval pattern. Two days in March collapse to one month when
the formatter shows only the year and month. Adding a zone name alone
preserves this precision and adds no clock fields. For example, a numeric
year with a short UTC label in `fa` using Latin digits reads `2026, UTC`
throughout the year. A weekday or a clock time requires day precision.

When the month is the only date field alongside an hour, include the day
at both endpoints across a month boundary. For example, with narrow months
in `en-US`, March 8 to May 11 at 3 AM reads `M 8, 3 AM – M 11, 3 AM`.

A single trailing unit in `28–29日`, `1–2月` or `2024–2025年` applies to
both values. Mark it as `shared`. When each endpoint has its own unit, as in
`28日～29日`, the last `日` belongs to `endRange`.

Mark a clock unit that applies to both times as `shared`. In the German
interval `03:05–03:06 Uhr`, each colon belongs to its own endpoint and
the final ` Uhr` applies to both. The same rule covers `시` in Korean
`10 ~ 11시` and `時` in `上午10–11時` for `zh-Hant-HK`. Mark the final
suffix as `endRange` if it repeats the first unit or expresses an
inflection specific to the second time.

When the fallback pattern inserts two complete endpoints, each keeps
its own punctuation. In Persian long times such as `۱۰:۱۵:۰۰ (UTC)`,
the closing parenthesis belongs to the endpoint. Node v26.15.0 marks
it as `shared`.

Share a date field only when its local calendar value matches at both
endpoints. If the interval pattern would share different values, use the
locale's fallback pattern with both formatted endpoints. For example, a
Swahili range from May 8 to May 12 can share `Mei`, while a range from
May 8 to June 12 must show both `Mei` and `Jun`.

For distinct local times, share a zone label only if both endpoints
display the same label. A generic zone such as ET can stay shared, while
a fallback to UTC−5 and UTC−4 requires both labels. At the April 2024
Lord Howe rollback, an `en-US` clock with `h23` and `shortOffset` shows
`01:59 GMT+11 – 01:30 GMT+10:30`. Reversing the range swaps the labels.

Compare fractional seconds at the selected precision. At two digits,
120 ms to 129 ms within a second shares `12`. A range from 129 ms to
130 ms has separate `12` and `13` parts.

A change in UTC offset alone does not distinguish endpoints. When the clock repeats an hour and the selected local fields match, the range shows the first endpoint, including its offset if requested. All parts are `shared`. For a [trip across the repeated hour](../datetimeformat/example_test.go), format each instant separately with `ShortOffsetTimeZoneName` and compute elapsed time with `end.Sub(start)`.

When only the day is requested, add the month across a month boundary, the month and year across a year boundary, and the full date with era across an era boundary. For example, an `en-US` range from May 8 to June 8 in the same year reads `5/8 – 6/8`. Each month belongs to its endpoint.
