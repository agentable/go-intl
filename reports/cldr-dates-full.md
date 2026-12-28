# Gregorian interval patterns omit distinct endpoint fields

The [pinned source](../tools/gen-cldr/.cldr-json/package.json) is
`cldr-dates-full@48.1.0`. The entries below are in
`main/<locale>/ca-gregorian.json` under
`main.<locale>.dates.calendars.gregorian.dateTimeFormats.intervalFormats`.
The observations use go-intl at `d6d9afb` with Go 1.27.5 and UTC.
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
