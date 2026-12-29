# Interval patterns omit selected fields

The [pinned source](../tools/gen-cldr/.cldr-json/package.json) is
`cldr-dates-full@48.1.0`. The Gregorian entries are in
`main/<locale>/ca-gregorian.json` under
`main.<locale>.dates.calendars.gregorian.dateTimeFormats.intervalFormats`.
The Gregorian observations use go-intl at `d6d9afb` with Go 1.27.5 and UTC.
All calls succeeded without an error.

## Swahili month changes

For `sw`, both `yMMMd.M` and `yMMMd.d` use `d – d MMM y`.
With numeric year and day and short month, both May 8–June 12 and
May 8–12, 2026 rendered as `8 – 12 Mei 2026`. Reversing the first
interval produced `12 – 8 Jun 2026`. Node v26.15.0 with ICU 78.3 and
CLDR 48.0 rendered the first interval as `8 – 12 Jun 2026`, losing May.

The month-change pattern needs both `Mei` and `Jun`. Consider
`d MMM – d MMM y` for `yMMMd.M` and keep the shared month for `yMMMd.d`.

## Changes of era

Use May 8, 2026 and June 10, year 0 (1 BCE) in both orders. Request short
era, weekday and month, numeric year and day. For Italian use numeric month.

| Locale | Key | Pattern | Observed defect |
| --- | --- | --- | --- |
| az | `GyMMMEd.G` | `G d MMM y, E – d MMM y, E` | Only the first era appears and is marked shared. |
| fi | `GyMMMEd.G` | `E d.M.y – E d.M.y G` | The trailing era describes only the start. |
| it | `GyMEd.G` | `E dd/MM/y – E d/dMM/y GGGGG` | Only one era appears and the end day repeats in `10/1006/1`. |
| hy | `GyMMMEd.G` | `G y թ. MMM d E – G MMM d E` | The second year is absent and 2026 is marked shared. |

Each endpoint needs its own era and year when both differ. Locale
maintainers should also check the duplicated day in Italian. Testing the
greatest differing field alone misses the Armenian year omission.

The library now falls back to complete endpoints when a shared date field
would conflate distinct values. The source patterns are unchanged.
Run [the regression cases](../datetimeformat/range_date_test.go) with
`go test ./datetimeformat -run '^TestDateRange'` after a data update.

## Afrikaans day periods

In the same CLDR version, the Afrikaans `Bhm` single-time pattern is
`hh:mm B`. Its minute interval uses `hh:mm–hh:mm`, omitting the period.
With UTC, hour cycle `h12`, numeric hour, two-digit minute and long day
period, the intervals starting at 03:05 and 15:05 and lasting one minute
both read `03:05–03:06`. Node v26.15.0 with ICU 78.3 matches this output.

The minute pattern could share the day period as `hh:mm–hh:mm B` when
both endpoints fall in the same period. Until a suitable pattern is
available, go-intl [retains both endpoints](../SPECS/31-datetimeformat-skeleton.md)
to preserve `die nag` or `die middag`.

## ISO calendar years within an era

In `main/en/ca-generic.json`, under
`main.en.dates.calendars.iso8601.dateTimeFormats`, `availableFormats.Gy`
uses `G y` but `intervalFormats.Gy.y` uses `y–y`. With `en-u-ca-iso8601`,
UTC, numeric year and short era, years −1 to 0 read `BC 2` and `BC 1`
individually. Applying the interval pattern produced `2–1`, identical to
years 2 to 1 AD. Node v26.15.0 with ICU 78.3 also renders both as `2–1`.

Consider sharing the era as `G y–y` when the year is the greatest
difference. Until then, go-intl renders `BC 2 – BC 1` and `AD 2 – AD 1`.
Run `go test ./datetimeformat -run '^TestDateRangePreservesEra$'` to
check both directions, changes of era and Gregorian era sharing.
