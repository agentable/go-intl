# Time zones and calendar data

Zone *identity*, transitions, and localized display names have separate authorities. Resolve a named identifier case-insensitively in the generated IANA/CLDR registry and expose the prescribed primary spelling. Country-specific primary zones can differ from raw IANA link targets. Reject unregistered names even if Go can open a file under them. Canonicalize UTC aliases. Fixed offsets accept valid minute-aligned forms strictly below 24 hours, normalize to signed HH:MM and treat negative zero offset as +00:00.

Resolve once at construction. Go supplies the offset and DST flag of the actual transition at the instant. Honor its zoneinfo search order and provide a bundled fallback for minimal systems. A host may supply different transitions from the bundled copy. The IANA identity registry and CLDR metazones cannot determine daylight saving from two sampled offsets. Historical offsets can contain seconds even though explicit offset identifiers have minute precision.

`CanonicalizeTimeZone(value)` resolves an explicit identifier without
constructing a formatter. It returns the same name as `ResolvedOptions().TimeZone`,
for example `America/New_York` for `us/eastern` and `+05:30` for `+0530`.
An empty argument returns `""` and an error matching `intl.ErrInvalidOption`.
An empty `Options.TimeZone` still selects the host default at construction.

## Host default

An explicit IANA zone is portable. For the omitted option, snapshot the
process default and resolve a named local zone through the same registry.
A nil or unnamed location resolves to UTC, including an unnamed fixed
offset. Only for the name `Local`, use the part of the `/etc/localtime` symlink target
after a complete `zoneinfo` directory component. Both absolute and relative
targets work. Fall back to UTC when this yields no name, including for a
path such as `/srv/old-zoneinfo/Asia/Tokyo`.

A TZ file path may carry transitions without an Intl identity. A nonempty
unregistered default name can therefore fail construction. Avoid guessing
an identity from an abbreviation, arbitrary path suffix or matching offsets.
Windows hosts with no recognized local identity have the same portable
explicit-zone option.

## Display

For an explicit signed offset, use localized GMT formatting directly.
Preserve the requested name style even at zero. In `en-US`, `-00` displays
as `GMT` with `short` and `GMT+0` with `shortOffset`. Named zones such as
`Etc/GMT+5` still use the name lookup rules below.

Metazone periods include their start and exclude their end. Reject empty,
reversed, out-of-order or overlapping periods during generation. Preserve
gaps so a missing name can fall back to localized GMT, as in `Asia/Chita`
from 16:00 to 17:00 UTC on October 25, 2014. For dates
outside the table's millisecond range, use the nearest covered key from
`MinInt64` through `MaxInt64 - 1`. Derive the date, offset and daylight
saving status from the original instant. Before the Unix seconds range,
extend the earliest available zone rule as described in the
[instant contract](30-datetimeformat.md).

When CLDR omits a period's start, extend it back to `MinInt64`. For
`Europe/Paris`, the `en-US` long name is `Central European Standard Time`
on January 15, 1900, when the long offset is `GMT+00:09:21`. At the Unix
epoch and one millisecond before it, the same name applies with an offset
of `GMT+01:00`. Node v26.15.0 (ICU 78.3) displays the offset for the long
name before the epoch and switches to the standard name at the epoch.

For a specific name, use the active metazone period's CLDR standard and
daylight offsets when both are present and exactly one matches the actual
offset. Otherwise use the transition's DST flag. This keeps Dublin on
Greenwich Mean Time at +00:00 and Irish Standard Time at +01:00 even when
the host models winter as negative daylight saving. The choice affects only
the name. Keep the local clock, offset and transition data unchanged.

Try the zone-specific name before the metazone name. Use the `GMT` metazone
name only when the actual offset is zero. In Abidjan in 1900, for example,
`en-US` shows `GMT-00:16:08` for a long specific name and `Côte d’Ivoire Time`
for a long generic name. Missing specific names fall back to localized GMT.
Preserve offset width, numbering-system digits, sign, direction marks and
historical seconds. Never use the host abbreviation as a localized display name.

Gregorian and ISO dates share calendar arithmetic and localized names.
The generator verifies that both sets of names agree before sharing them.
The [resolved calendar](30-datetimeformat.md#constructing-the-formatting-context)
selects the patterns for each formatter. Flexible day periods use
locale-specific point rules before half-open ranges, including ranges
wrapping midnight. Read at the pattern's displayed precision.

A zone-specific generic name takes precedence. Where a metazone exists and no DST period intersects the 184-day window on either side of the instant, a distinct available standard name may precede the metazone generic name. Traverse transition boundaries within that window. A nonadvancing synthetic end at a leap-year boundary must still allow progress into the next year. Primary-to-display aliases select the CLDR display key independently of the primary identifier reported to callers.

Two cities can share a generic name while observing different offsets.
At 12:00 UTC on March 20, 2022, `en-US` with `shortGeneric` displays
`6 AM CT` in Mérida and `7 AM CT` in Chicago. Node v26.15.0 (ICU 78.3)
adds `(Mérida)` to the first label. Use `ShortOffsetTimeZoneName` to show
`GMT-6` and `GMT-5` in a cross-city schedule.

If no generic or eligible standard name is available, apply the locale's
`regionFormat` to the translated territory when it has a single primary zone
and the zone belongs to that territory alone. Otherwise, or if the translation
is missing, use the exemplar city from the full CLDR zone path, including
subregions such as `America/Argentina/Rio_Gallegos`. Generate the location
labels with the time zone data so formatting does not load the DisplayNames
tables.

If neither location is available, fall back to localized GMT. Never infer
a city name from the identifier. The `en-US` short generic name for
`Australia/Sydney` therefore changes from `GMT+11` in January 2025 to
`GMT+10` in July. Node v26.15.0 (ICU 78.3) shows `Sydney Time` in both months.

Validate `gmtFormat` and `regionFormat` at generation time. Each requires
exactly one `{0}`. Both halves of `hourFormat` must contain `H` or `HH`
followed by `mm`, with an optional separator.

Short GMT offsets use one-digit hours, long offsets two digits. Minute and second fields use two digits. For a whole-hour short form remove the entire minute separator. Preserve locale signs and literal bytes when substituting digits. For historical second offsets repeat the hour/minute separator to introduce the seconds.
