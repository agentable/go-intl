# JSON records

The JSON projection uses ECMA-402 property names. Always include required fields. An absent property is omitted. Preserve a present zero, false or empty value when legal. Pointer fields distinguish optional values from the Go zero value. Keep internal bridge fields private to Go. A locale marshals as its canonical text. A date formatter's fractionalSecondDigits option produces a part named fractionalSecond.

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

NumberFormat branch-only resolved options (`currency`, `currencyDisplay`, `currencySign`, `unit`, `unitDisplay`, and `compactDisplay`) use pointer fields plus `omitempty`; `nil` is the Go bridge for an absent ECMA-402 property.

`UseGrouping` always emits a property. Its disabled value marshals as Boolean
`false`; the enabled strategies marshal as `"auto"`, `"min2"`, or `"always"`.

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

DateTimeFormat branch-only resolved options (`hourCycle`, `hour12`, component fields, `fractionalSecondDigits`, `timeZoneName`, `dateStyle`, and `timeStyle`) use pointer fields plus `omitempty`; `nil` is the Go bridge for an absent ECMA-402 property. `hour12` is present whenever `hourCycle` is present and is derived from the resolved hour cycle rather than from user option presence.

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

Locale options include `Variants *string`: nil preserves the source variants;
an explicit empty string is invalid. Locale JSON remains the full canonical
string, including grammatical unknown subtags. x/text bridge failure does not
restrict text or JSON serialization.
