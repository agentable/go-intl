# Date pattern selection

A skeleton expresses requested fields and widths. A locale pattern also supplies field order, punctuation, grammatical context and literals. Compile a selected pattern into a reusable executable sequence. Keep CLDR candidate data independent of the matching algorithm.

Read field runs using LDML quoting rules. Doubled apostrophes produce one literal apostrophe and quoted field letters stay literal. Distinguish format and stand-alone month/weekday forms, clock families, fractional seconds, flexible day periods and zone-name widths. An automatic AM/PM marker does not make dayPeriod a resolved caller option.

Basic matching applies ECMA-402 presence and directional width penalties, including the specific time-zone-name fallbacks. Preserve the first candidate on tied scores and its chosen widths. Best fit can adjust field widths and select the appropriate clock family while retaining the locale's literals and grammar. Merely substituting the hour letter can put day-period words on the wrong side. Preserve explicit flexible day-period tokens across such changes.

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
