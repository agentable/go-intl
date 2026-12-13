# Number formatting

Construct once with a locale list and `numberformat.Options`. Use `Int`, `Uint`, `BigInt`, `Float` or `ParseValue` to express the input without routing exact money through binary floating point. `Format` returns the final display string and `FormatToParts` retains numeric fields, symbols and literals. Ranges additionally distinguish start, end and shared parts.

## Resolve and round

Resolve locale and numbering system, style, currency/unit options, digit options, notation, grouping and sign in ECMA-402 order. Currency style requires a well-formed three-letter code, normalized to uppercase. Unit style requires a sanctioned single or compound unit identifier. Digits derive from the chosen style and currency unless explicitly set. Differentiate absent digit limits, explicit zero and conflicting bounds. Expose only the applicable currency, unit, compact and precision fields in resolved options. Disabled grouping serializes as false, enabled grouping as its strategy string.

Round with the same decimal engine used for plurals. Percent scales the mathematical value before choosing an exponent. A carry can change compact magnitude or engineering exponent. Select compact suffixes using the *scaled display decimal* and selected compact exponent. Select currency names and unit inflections from the formatted decimal with visible precision and full magnitude restored. These decisions differ for a mantissa such as 1.00 and matter in languages whose plural rule sees visible zeros.

## Localized partitions

Compile reachable affixes and plural placements at construction. Select currency-specific patterns and separators when supplied for standard symbol/code formatting, retaining independent currency digit rules. Narrow symbols fall back to ordinary symbols. Currency-name placement uses the applicable plural unit pattern, keeps the number's sign, and preserves any adjacent directional literals. Accounting consumes a negative sign only when its subpattern does so. Complete compact currency patterns own their signs and placement. Respect the locale's group sizes, minimum grouping threshold, digit substitution and numbering-system fallback.

Apply the [plural rules](40-pluralrules.md) to the rounded quantity when choosing a unit name. With `ar` and long day units, `3.5` displays as `3.5 يوم`. With zero maximum fraction digits it displays as `4 أيام`. The `unit` part carries the same word.

Single-value formatting supports negative zero, NaN, and both infinities. Range formatting rejects a NaN endpoint while retaining its argument name. Preserve endpoint order and signed-zero distinctions. Compare the formatted identities before deciding whether an approximate single value or an interval pattern conveys the range. Tag every range part with its source, including shared punctuation. [Decimal arithmetic](21-number-math.md)
