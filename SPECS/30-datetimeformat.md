# Dates and intervals

A formatter resolves date patterns, calendar, numbering system and time zone at construction. Format a Go `time.Time` as an absolute instant. Its Location and monotonic reading do not change the result for equal instants. Both string and parts methods, including both range methods, return an error for invalid instants.

Check the untruncated instant against the inclusive interval ±8,640,000,000,000,000 milliseconds from the Unix epoch. Then truncate toward zero to milliseconds. A negative submillisecond instant becomes the epoch, and an instant just outside either bound is invalid. Avoid nanosecond conversions that overflow within the accepted centuries. BCE dates and the Go zero time participate normally. On an invalid range endpoint, identify `start` or `end`. A reversed valid range preserves caller order.

## Constructing the formatting context

Granular components and date/time styles have mutually exclusive option combinations. Resolve Unicode calendar, numbering-system and hour-cycle preferences with explicit options. `hour12` takes precedence over `hourCycle` and the locale extension. Select the corresponding localized clock-family pattern so day-period placement survives a cycle change. Resolved options report only the style shortcut or granular fields actually applicable. A malformed calendar identifier is invalid. A well-formed unsupported calendar participates in ordinary locale fallback. Advertise a calendar only with its arithmetic and patterns, including the Gregorian/ISO relationship.

## Display and ranges

Project one normalized instant into the resolved zone, then derive local calendar fields, era and day period from that projection. Fractional seconds render the selected precision under the part type `fractionalSecond`. When this is the only field requested, both matchers preserve the requested one, two or three digits in the output and resolved options. For example, 56 milliseconds at three digits gives `056` with Latin digits. Flexible day periods use displayed precision and localized point/range rules. Compile patterns once and reuse for both strings and parts. [Patterns](31-datetimeformat-skeleton.md) · [Zones](32-datetimeformat-tz.md)

For an interval compare *semantic displayed fields*, including the relevant local date and day period. Do not infer equality solely from concatenated text. Indistinguishable endpoints collapse to shared fields. Choose a locale interval pattern for the greatest differing field when available. Fall back to a pattern distinguishing endpoints, including date context when times on different days would otherwise appear identical. Return each token as `startRange`, `endRange`, or `shared` and preserve the pattern's presentation order.

When only the day is requested, add the month across a month boundary, the month and year across a year boundary, and the full date with era across an era boundary. For example, an `en-US` range from May 8 to June 8 in the same year reads `5/8 – 6/8`. Each month belongs to its endpoint.
