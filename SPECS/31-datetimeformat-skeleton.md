# Date pattern selection

A skeleton expresses requested fields and widths. A locale pattern also supplies field order, punctuation, grammatical context and literals. Compile a selected pattern into a reusable executable sequence. Keep CLDR candidate data independent of the matching algorithm.

Read field runs using LDML quoting rules. Doubled apostrophes produce one literal apostrophe and quoted field letters stay literal. Distinguish format and stand-alone month/weekday forms, clock families, fractional seconds, flexible day periods and zone-name widths. An automatic AM/PM marker does not make dayPeriod a resolved caller option.

Use a generic fallback only when the locale lacks that skeleton. Basic matching applies ECMA-402 presence and directional width penalties to the fields in the actual pattern, including the specific time-zone-name fallbacks. For example, the Czech `yMMMd` skeleton renders a numeric month in `d. M. y`. Preserve the first candidate on tied scores and its chosen widths. Best fit can adjust field widths while retaining the locale's literals and grammar.

When best fit would replace a requested long month with a number, use
the full date pattern if it matches every requested field and width.
This preserves the month form and punctuation in `piatok 8. mája 2026`.

When a numeric skeleton uses a local month name, best fit preserves that
name across numeric width requests. For example, Mongolian uses `V` for
May alone and `05` in a full numeric date. For ISO dates with an era,
year and numeric month, use the locale's era template if the interval
skeleton (`GyM` or `GyMEd`) lacks a matching single date. This keeps
`AD 2026-01-02, Fri` and `AD 2026-01-02, Fri – 2026-02-02, Mon` consistent.

For both time-only and combined patterns, match hours within the requested clock family so the locale controls the presence and position of AM/PM. When the caller requests both an hour and a flexible day period, keep both fields across clock families. Keep the requested day period and minutes even when the selected pattern adds an hour. A day period requested alone does not add an hour.

Adjust a combined best-fit candidate once before scoring it. Keep its
localized hour width when it wins. In `en-US` with `h23`, a numeric hour
and two-digit minutes, adding a short weekday gives `Fri 03:07`.

In an interval pattern such as `MMMd`, the abbreviated month can supply
the only separator between month and day. Keep that name when a numeric
or narrow month would join the digits. In `zh`, `2024年1月12日 – 13日` and
`2024年11月2日 – 13日` must remain distinct. Use the selected digits for
the numeric month, as in `二〇二四年一月一二日 – 一三日` with `hanidec`.

With the Gregorian calendar and best fit matching, a numeric year and
short or narrow month in `zh` select a single-date pattern ending in
`M月`. When the interval pattern relies on the abbreviated month name
to supply `月`, keep the unit in both month parts, as in `2024年1月 – 2月`
and `2024年1月 – 2025年11月`. The same rule applies to the `zh-Hant`
pattern with an era, as in `西元2024年1月–2月`. A numeric month request
in `zh` keeps the slash format `2024/1 – 2024/2`.

If a zone label displaces a requested clock field or reduces fractional
precision, also score the complete clock with the locale's zone label
appended. Both matchers preserve a standalone day period with a zone
and distinguish adjacent fractions in Persian 24-hour times and ranges,
even when the caller omits the seconds option.

When a locale has no day-period rules of its own, use the language's rules with the locale's names. For example, `en-GB` uses the English rules to distinguish noon from the evening.

Use the executed time style to determine interval precision. Reuse a matched interval skeleton only when it covers the same fields. For example, a long style that displays seconds distinguishes 11:59:58 from 11:59:59 even if the closest available skeleton omits seconds.

Compare through the displayed precision before choosing an interval pattern.
If the pattern for the greatest difference omits a selected era or flexible
day period, render both complete endpoints. A matching era can still be
shared. In `en-u-ca-iso8601`, short era and numeric year distinguish
`BC 2 – BC 1` from `AD 2 – AD 1`. In Afrikaans, Node v26.15.0 renders
both the morning and afternoon 12-hour ranges as `03:05–03:06`. Keep
`die nag` or `die middag` so the two appointments remain distinguishable.

When the month is the greatest difference and the pattern combines a narrow
month with a clock or fractional seconds, keep the day on each endpoint.
In `en-US` March 8 and May 11 at 3 AM read `M 8, 2026, 3 AM – M 11, 2026, 3 AM`
with the year selected. Node v26.15.0 repeats `M 2026, 3 AM`. A zone label
alone preserves the selected date precision.

Generate executable supported patterns, interval patterns and date/time glue from the same locale data. Validate field grammar, escapes and placeholder cardinality when admitting data. Compile fractional-second insertion and locale decimal separators with the pattern. Keep fallback decisions deterministic when the available skeleton set lacks an exact field combination.

## Pattern vocabulary

| Field | Examples | Meaning |
| --- | --- | --- |
| Era and year | G, y, yy | Era name width, numeric or two-digit year |
| Month | M, MM, MMM, MMMM, MMMMM | Numeric, padded, short, long and narrow. L forms use stand-alone context. |
| Day and weekday | d, dd, E, e, c | Numeric day and localized weekday forms. |
| Clock | K, h, H, k | Zero-based or one-based 12-hour and 24-hour cycles. |
| Day period | a, b, B | AM/PM, contextual noon/midnight, flexible period. |
| Precision | m, s, S through SSS | Minutes, seconds and one through three fractional digits. |
| Zone name | z, v, V, O, Z, X, x | Specific or generic names, location and offsets with width and zero conventions. |

For BasicFormatMatcher, clamp directional width differences to two steps using the component ordering two-digit, numeric, narrow, short, long. Fractional precision uses one through three digits. A selected flexible day period remains in the interval skeleton when the caller changes clock family.
