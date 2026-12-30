# JSON records

Use ECMA-402 property names. Include required fields and omit absent properties.
Preserve a present zero, false, or empty value when legal. Use pointers when
the zero value must be distinguishable from absence. Keep internal fields
private to Go. A locale marshals as its canonical text. The
`fractionalSecondDigits` option produces a part named `fractionalSecond`.

## Decimal values

`decimal.Value` encodes as a JSON string. `String`, `AppendText` and
`MarshalText` use the same spelling. Integers that would overflow
[`decimal.Parse`](21-number-math.md#input-and-storage) use full decimal
digits with an optional minus sign. Other magnitudes keep their canonical
spelling, including `-0`, `NaN`, `Infinity` and `-Infinity`.
`UnmarshalText` restores the value. It discards input scale and the
`Int` or `Uint` constructor identity.

Use `*decimal.Value` for optional amounts with `omitzero`. An integer zero
stored by value can appear as `"0"` on the first write and disappear after
decoding. Use `[]*decimal.Value` to preserve `null` entries. Decoding into
`[]decimal.Value` turns `null` into zero. If a blank string is invalid for
your application, check the original text before parsing it as a number.

### Large integer compatibility

For 10⁴⁰⁰, `decimal.BigInt` produces a string of 401 digits. The
[decimal tests](../decimal/decimal_test.go) distinguish exact storage from
Intl numeric input.

| Text | `Value.UnmarshalText` | `decimal.Parse` |
| --- | --- | --- |
| `1` followed by 400 zeros | Restores the exact integer | Positive infinity |
| `1e400` | Returns `intl.ErrInvalidValue` and leaves the receiver unchanged | Positive infinity |

Readers of stored integers must use `UnmarshalText`. For records in exponent
notation, verify the writer's canonical spelling, sign, significant digits
and expanded length before converting known integer values offline. Check
field limits, cache keys and signatures when replacing five bytes of text
with 401. Verify the result against the original value. Unknown provenance
or a stored `Infinity` requires the original data to recover the digits.

## Constructor inputs

The tables below describe output records. For application settings, declare
the JSON fields you accept and map them to the constructor's Go options.
The [NumberFormat example](../numberformat/example_test.go) uses `*int`
for `maximumFractionDigits`, so a limit of zero survives decoding. A
`numberformat.UseGrouping` field distinguishes `false` from an omitted
strategy. Use `json.RejectUnknownMembers(true)` with `encoding/json/v2`
to catch misspelled settings.

## Resolved options

### Intl.NumberFormat

| Go field | ECMA-402 / JSON field | Presence |
|----------|------------------------|----------|
| `Locale` | `locale` | Always |
| `NumberingSystem` | `numberingSystem` | Always |
| `Style` | `style` | Always |
| `Currency` | `currency` | Currency style only |
| `CurrencyDisplay` | `currencyDisplay` | Currency style only |
| `CurrencySign` | `currencySign` | Currency style only |
| `Unit` | `unit` | Unit style only |
| `UnitDisplay` | `unitDisplay` | Unit style only |
| `MinimumIntegerDigits` | `minimumIntegerDigits` | Always |
| `MinimumFractionDigits` | `minimumFractionDigits` | Fraction or precision branch |
| `MaximumFractionDigits` | `maximumFractionDigits` | Fraction or precision branch |
| `MinimumSignificantDigits` | `minimumSignificantDigits` | Significant or precision branch |
| `MaximumSignificantDigits` | `maximumSignificantDigits` | Significant or precision branch |
| `UseGrouping` | `useGrouping` | Always |
| `Notation` | `notation` | Always |
| `CompactDisplay` | `compactDisplay` | Compact notation only |
| `SignDisplay` | `signDisplay` | Always |
| `RoundingIncrement` | `roundingIncrement` | Always |
| `RoundingMode` | `roundingMode` | Always |
| `RoundingPriority` | `roundingPriority` | Always |
| `TrailingZeroDisplay` | `trailingZeroDisplay` | Always |

Currency, unit, and compact display fields use string values with `omitempty`.
Fraction digit limits use `*int` to preserve explicit zero. Significant digit
limits use `int` with `omitzero`. The same digit rules apply to PluralRules.

`ResolvedOptions` always includes `useGrouping`. Its disabled value marshals as Boolean
`false`. Enabled strategies marshal as `"auto"`, `"min2"`, or `"always"`.
Encoding and decoding accept exactly these four values. The string `"false"`
is invalid. Encoding an empty or unknown strategy returns `intl.ErrInvalidValue`.
Rejecting an invalid strategy leaves that value unchanged. A later error
in the surrounding JSON can occur after a valid value was assigned.
Decode into a fresh record when the entire update must succeed. For settings that
use the default, omit `useGrouping` with the `omitzero` tag. Remove legacy
`"useGrouping":""` entries from settings and regenerate incomplete resolved
records with `ResolvedOptions`.

### Intl.DateTimeFormat

| Go field | ECMA-402 / JSON field | Presence |
|----------|------------------------|----------|
| `Locale` | `locale` | Always |
| `Calendar` | `calendar` | Always |
| `NumberingSystem` | `numberingSystem` | Always |
| `TimeZone` | `timeZone` | Always |
| `HourCycle` | `hourCycle` | When an hour field is present |
| `Hour12` | `hour12` | When an hour field is present |
| `Weekday` | `weekday` | When requested/resolved |
| `Era` | `era` | When requested/resolved |
| `Year` | `year` | When requested/resolved |
| `Month` | `month` | When requested/resolved |
| `Day` | `day` | When requested/resolved |
| `DayPeriod` | `dayPeriod` | When requested/resolved |
| `Hour` | `hour` | When requested/resolved |
| `Minute` | `minute` | When requested/resolved |
| `Second` | `second` | When requested/resolved |
| `FractionalSecondDigits` | `fractionalSecondDigits` | When requested/resolved |
| `TimeZoneName` | `timeZoneName` | When requested/resolved |
| `DateStyle` | `dateStyle` | When style shortcut is used |
| `TimeStyle` | `timeStyle` | When style shortcut is used |

Only `Hour12` uses a pointer. Derive it from the resolved hour cycle and
emit it whenever `hourCycle` is present, even when `hour12` is false.
Omit empty component and style strings and a zero `FractionalSecondDigits`.

Automatic AM/PM parts do not imply a `dayPeriod` resolved property. That
property reports the width of a selected flexible day-period field.

### Other Constructors

| Go type | Go field | ECMA-402 / JSON field | Presence |
|---------|----------|------------------------|----------|
| `pluralrules.ResolvedOptions` | `Locale` | `locale` | Always |
| `pluralrules.ResolvedOptions` | `Type` | `type` | Always |
| `pluralrules.ResolvedOptions` | `MinimumIntegerDigits` | `minimumIntegerDigits` | Always |
| `pluralrules.ResolvedOptions` | `MinimumFractionDigits` | `minimumFractionDigits` | Fraction / precision branch |
| `pluralrules.ResolvedOptions` | `MaximumFractionDigits` | `maximumFractionDigits` | Fraction / precision branch |
| `pluralrules.ResolvedOptions` | `MinimumSignificantDigits` | `minimumSignificantDigits` | Significant / precision branch |
| `pluralrules.ResolvedOptions` | `MaximumSignificantDigits` | `maximumSignificantDigits` | Significant / precision branch |
| `pluralrules.ResolvedOptions` | `PluralCategories` | `pluralCategories` | Always |
| `pluralrules.ResolvedOptions` | `Notation` | `notation` | Always |
| `pluralrules.ResolvedOptions` | `CompactDisplay` | `compactDisplay` | Compact notation only |
| `pluralrules.ResolvedOptions` | `RoundingIncrement` | `roundingIncrement` | Always |
| `pluralrules.ResolvedOptions` | `RoundingMode` | `roundingMode` | Always |
| `pluralrules.ResolvedOptions` | `RoundingPriority` | `roundingPriority` | Always |
| `pluralrules.ResolvedOptions` | `TrailingZeroDisplay` | `trailingZeroDisplay` | Always |
| `listformat.ResolvedOptions` | `Locale` | `locale` | Always |
| `listformat.ResolvedOptions` | `Type` | `type` | Always |
| `listformat.ResolvedOptions` | `Style` | `style` | Always |
| `relativetimeformat.ResolvedOptions` | `Locale` | `locale` | Always |
| `relativetimeformat.ResolvedOptions` | `Style` | `style` | Always |
| `relativetimeformat.ResolvedOptions` | `Numeric` | `numeric` | Always |
| `relativetimeformat.ResolvedOptions` | `NumberingSystem` | `numberingSystem` | Always |
| `durationformat.ResolvedOptions` | `Locale` | `locale` | Always |
| `durationformat.ResolvedOptions` | `NumberingSystem` | `numberingSystem` | Always |
| `durationformat.ResolvedOptions` | `Style` | `style` | Always |
| `durationformat.ResolvedOptions` | `<unit>` / `<unit>Display` | camelCase unit fields | Always |
| `durationformat.ResolvedOptions` | `FractionalDigits` | `fractionalDigits` | Option set only |
| `displaynames.ResolvedOptions` | `Locale` | `locale` | Always |
| `displaynames.ResolvedOptions` | `Style` | `style` | Always |
| `displaynames.ResolvedOptions` | `Type` | `type` | Always |
| `displaynames.ResolvedOptions` | `Fallback` | `fallback` | Always |
| `displaynames.ResolvedOptions` | `LanguageDisplay` | `languageDisplay` | Language type only |

---

## Parts and locale information

A successful `FormatToParts` result with no parts encodes as `[]`. This includes an empty list and a duration whose units are all suppressed. Each call returns a caller-owned slice.

| Go type | Go field | ECMA-402 / JSON field | Presence |
|---------|----------|------------------------|----------|
| Formatter `Part` | `Type` | `type` | Always |
| Formatter `Part` | `Value` | `value` | Always |
| Range `Part` | `Source` | `source` | Range parts only |
| `relativetimeformat.Part` | `Unit` | `unit` | Every embedded NumberFormat part, including literals; omitted on outer pattern/auto literals |
| `durationformat.Part` | `Unit` | `unit` | Every embedded NumberFormat part, including literals; omitted on list and digital-shell literals |
| `locale.WeekInfo` | `FirstDay` | `firstDay` | Always |
| `locale.WeekInfo` | `Weekend` | `weekend` | Always |
| `locale.TextInfo` | `Direction` | `direction` | When the direction is known |

`locale.WeekInfo` uses 1 through 7 for Monday through Sunday. Decoding
requires `firstDay` and a `weekend` array, maps every 7 to `time.Sunday`
and leaves the receiver unchanged if any day is invalid. When encoding,
supply Go weekdays from `time.Sunday` (0) through `time.Saturday` (6).
A Go value of 7 is invalid, even though Sunday is 7 on the wire.
With `json.StringifyNumbers(true)`, both encoding and decoding use quoted
weekday numbers, including `"7"` for Sunday. Use `json.RejectUnknownMembers(true)`
to reject extra fields. Encoding and decoding errors for invalid weekdays
include the JSON path down to the weekend element, such as `/1/Week/weekend/1`. For `null` and integers that fit in
`time.Weekday` but fall outside 1–7, the error also identifies the value.

Each `pluralCategories` entry must name a [category](40-pluralrules.md).
JSON `null` is invalid even though `"zero"` is a valid category.
Encoding an out-of-range category returns `intl.ErrInvalidValue`. Older
writers may have stored these as `"other"`. If the original category is
uncertain, regenerate the record from its formatter settings.

`locale.Options.Variants` is a string. An empty value preserves the source
variants. Locale JSON remains the full canonical string, including grammatical
unknown subtags. Decoding `null` into a `locale.Locale` with `encoding/json/v2`
returns `intl.ErrInvalidValue` and leaves the locale unchanged. This also
rejects `null` entries in a `locale.List`.
For legacy records, replace `null` with `"und"` only if that preference was
intended. Remove missing preferences from lists, since each entry affects
matching order. Use `*locale.Locale` for a nullable field.
See [locale identity](10-locale.md).

## Reading complete records

Decode each complete record into a fresh local variable with `encoding/json/v2`.
Reusing a destination can retain omitted fields such as `currency` or
`fractionalDigits`. Replace the old record only after decoding and validation
succeed. A shallow copy can share a locale list or digit pointer with the
active settings. The [configuration reload example](../numberformat/example_test.go)
requires an object. A top-level `null`, invalid options, or a failed
constructor leave the active formatter in place. An empty object `{}`
restores all defaults. For the optional `maximumFractionDigits` pointer,
`null` and omission both select the default, while `0` is explicit.

For a required amount, a pointer distinguishes a missing or `null`
total from `"0"` and `"-0"`.

```go
func readTotal(data []byte) (decimal.Value, error) {
	var row struct {
		Total *decimal.Value `json:"total"`
	}
	if err := json.Unmarshal(data, &row); err != nil {
		return decimal.Value{}, err
	}
	if row.Total == nil {
		return decimal.Value{}, errors.New("missing total")
	}
	return *row.Total, nil
}
```
