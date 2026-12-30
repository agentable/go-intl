# Number formatting

Construct once with `New(tag, opts)` or `NewForLocales(locales, opts)`. Use `decimal.Int`, `decimal.Uint`, `decimal.BigInt`, `decimal.Float`, or `decimal.Parse` (or the convenience `FormatInt`/`FormatFloat` methods) to express the input without routing exact money through binary floating point. `Format` and `AppendFormat` produce the final display text, and `FormatToParts` retains numeric fields, symbols, and literals. Ranges additionally distinguish start, end, and shared parts via `intl.RangeSource`. Supported currencies, numbering systems, and units are exposed on `numberformat`.

## Resolve and round

Callers that read options one at a time can validate them before constructing
a formatter. `ValidCurrencyCode` accepts any three ASCII letters, including
unregistered codes. `ValidUnitIdentifier` accepts a sanctioned unit or two
sanctioned units joined by `-per-`. Both reject an explicit empty string.

`Options.ValidateDigits()` checks digit limits and rounding in isolation.
It uses the same style, notation and case-insensitive currency defaults as
the constructor. In standard currency notation, an increment of 5 and a
maximum of two fraction digits work for `usd` and fail for `jpy` because the
latter defaults to zero minimum fraction digits. Digit errors match
`intl.ErrInvalidOption`. Only a conflicting rounding strategy also matches
[`intl.ErrRoundingTypeConflict`](12-abstract-operations.md).

Resolve locale and numbering system, style, currency/unit options, digit options, notation, grouping and sign in ECMA-402 order. Currency style requires a well-formed three-letter code, normalized to uppercase. Unit style requires a sanctioned single or compound unit identifier. Digits derive from the chosen style and currency unless explicitly set. Differentiate absent digit limits, explicit zero and conflicting bounds. Expose only the applicable currency, unit, compact and precision fields in resolved options. Disabled grouping serializes as false, enabled grouping as its strategy string.

Round with the same decimal engine used for plurals. Percent scales the mathematical value before choosing an exponent. A carry can change compact magnitude or engineering exponent. Select compact suffixes using the *scaled display decimal* and selected compact exponent. Test an explicit positive-one pattern after rounding, ignoring leading integer zeros and trailing fraction zeros. For example, French long compact 1,000 remains `mille` with a two-digit integer minimum. Select currency names and unit inflections from the formatted decimal with visible precision and full magnitude restored. These decisions differ for a mantissa such as 1.00 and matter in languages whose plural rule sees visible zeros.

Compact notation uses the largest applicable magnitude in the locale data.
For example, Japanese switches from 兆 to 京 at 10¹⁶, including when a
rounding carry crosses that boundary.

## Localized partitions

Compile reachable affixes and plural placements at construction. Use the
locale's default numbering system when none is selected. For ordinary
percent and currency patterns, prefer the locale's row for that system.
If missing, follow the [CLDR root data](50-cldr-data.md). For example,
`arab` supplies a pattern that places USD after the digits in
`en-u-nu-arab` (`١٫٠٠ $`), while `deva` uses the locale's `latn` patterns.
Respect local grouping sizes, minimum grouping thresholds and digit shapes.

Use currency-specific patterns and separators when supplied for standard
symbol or code formatting. Currency digit rules apply independently.
Narrow symbols fall back to ordinary symbols. Currency names use the
applicable plural unit pattern and keep the number's sign. Missing
accounting patterns use the same system's standard pattern. Only suppress
a minus sign when the accounting subpattern encodes the negative value.

A compact scale can span several parts. In Spanish `-1 mil millones`,
the scale consists of `compact("mil")`, `literal(" ")` and
`compact("millones")`. Keep both words and the intervening space when
displaying the scale separately.

Complete compact currency patterns own their signs and placement. An
unquoted minus in a negative compact pattern marks the position of either
sign, even without a currency symbol. In Swahili, long compact −1000
displays as `elfu -1`. With `AlwaysSignDisplay`, 1000 displays as `elfu +1`.

Check currency spacing against the adjacent localized digit. Preserve
existing literals, including direction marks. The `hanidec` glyphs do
not match the Unicode decimal digit class.

Keep direction marks at the edges of a currency symbol or name in
`literal` parts. For Egyptian pounds, the `currency` part is `ج.م.` at both
standard and compact scales. The following right-to-left mark stays in the
text. Between a number and a unit, group direction marks and adjacent
spaces into a single `literal` part. For Hebrew compact days the separator
after `1K` is `"\u200f "`. In a range, first determine which affixes are shared.
Combine only literals with the same source. From 1 to 2000 days the mark
belongs to `endRange` and the space before the unit is `shared`. When both
endpoints display compact magnitudes, keep each mark with its own magnitude.
For 1000 to 2000000 days, `1K\u200f–2M\u200f ימים` has a `startRange` mark
after `K` and an `endRange` mark after `M`. Only the space and unit form the
shared suffix.

Spaces within a phrase such as `fluid ounces`
stay in the `unit` part. When applying a percent pattern, move only
the direction marks belonging to the sign. Keep any leading mark from
the compact pattern next to the number, including in an equal range.
For Hebrew compact percentages, 10 to 20,000 displays as
`1K\u200f%–2M\u200f%` in short form and
`\u200f1 אלף%–\u200f2 מיליון%` in long form. Each endpoint owns its
magnitude's right-to-left mark, even when the range shares a unit or
currency name. A complete compact currency pattern can share its own
leading mark. A mark supplied by the percent pattern can follow a shared sign.

Apply the [plural rules](40-pluralrules.md) to the rounded quantity when choosing a unit name. With `ar` and long day units, `3.5` displays as `3.5 يوم`. With zero maximum fraction digits it displays as `4 أيام`. The `unit` part carries the same word.

A unit word can express the quantity on its own, as in Arabic `يوم` for one
day. Use a `one` or `two` pattern that omits `{0}` only when the absolute
rounded quantity is exactly 1 or 2 respectively. For other quantities in
those categories, use the same width's `other` pattern to retain the number.
In Hebrew, both 0.5 and 1 select `one`, but long degrees display as
`0.5 מעלות` and `מעלה אחת`. Keep the original category for range selection.

When the pattern omits `{0}`, place any sign selected by `SignDisplay`
before the word. Keep adjacent direction marks in separate `literal` parts.
With the default sign setting, the range from −1 to 1 day retains both
endpoints and assigns `minusSign` to `startRange`.

If applying the range plural form would hide distinct quantities, keep
each original endpoint and share only the range separator. In Nepali
with long mile units, 2 to 1 displays as `२ माइल–माइल`. The final word
represents one mile and belongs to `endRange`.

Use the range plural form only for a shared unit or currency name.
Repeated names keep each endpoint's original form and position. If only
a compound unit's denominator can be shared, repeat the complete unit. In Swahili, long years
display as `mwaka 2–1` for 2 to 1 and `miaka -2–mwaka 1` for −2 to 1.

When only one endpoint needs spacing next to a currency symbol or code,
repeat both complete currency affixes, including any accounting parentheses.
Keep spaces and adjacent direction marks together. For example, Hebrew
compact amounts from 1 to 2,000,000 ILS retain both shekel signs.
If the separator would touch an identical minus sign, surround the
separator with spaces. In Chinese `1% - -2%`, the second hyphen belongs
to the end value.

Single-value formatting supports negative zero, NaN, and both infinities. Range formatting rejects NaN before writing output. The `intl.ErrInvalidValue`
error names the first invalid endpoint (`start` before `end`) and reports
only `NaN` as its value. Read `Name` to locate the endpoint. `FormatRange`
returns an empty string, `AppendFormatRange` returns the original buffer,
and `FormatRangeToParts` returns nil.

A signed range must distinguish two negative values from a range that
crosses zero. English uses `-1–2%` and `-1% – 2%`. When the percent suffix
also collapses across zero, keep each sign and its direction marks with
its endpoint. Accounting parentheses can still enclose the whole range.

Preserve endpoint order and the signed zeros visible after [rounding](21-number-math.md)
and sign selection. When both endpoints format to the same text, show a
single approximate value and mark every part as shared. Otherwise, joining
the two formatted endpoints with the locale's separator gives the full
range. If two full ranges differ for the same formatter, their collapsed
text must also differ. Tag every part with its source, including shared punctuation.
