# Number formatting comparisons

The following comparisons use Node v26.15.0 with ICU 78.3 and CLDR 48.0.
All fixture assertions remain active.

## Numeric boundaries and unit ranges

These cases explain the expectations in [decimal input tests](../../decimal_input_test.go)
and [unit range tests](../range_test.go).

| Input | go-intl | Node Intl |
| --- | --- | --- |
| Decimal strings for (5¹⁰⁷⁵ + k) × 10⁻¹⁰⁷⁵, k = −1, 0, 1 | `0E0`, `0E0`, `2.47033E-324` | `2.47033E-324` for all three |
| Hex strings for 2¹⁰²⁴ − 2⁹⁷⁰ + k, k = −1, 0, 1 | `1.79769E308`, `∞`, `∞` | `1.79769E308` for all three |
| English USD range from decimal `1.0049999999999999` to floating-point `1.005` | `$1.00–$1.01` | `~$1.00` |
| Russian cardinal, floating-point 2⁵⁷ | `many` | `few` |
| Nepali long miles, 2 to 1 | `२ माइल–माइल` | `माइल`, also returned for 0 to 1 and 3 to 1 |

The first two rows use English scientific notation with at most six significant
digits. [Numeric conversion](../../SPECS/21-number-math.md) applies the zero
and infinity thresholds before formatting and retains digits inside them.
For 2⁵⁷, the shortest round-trip decimal ends in 870. Exact integer inputs
end in 872 and select `few`. The [range rule](../../SPECS/20-numberformat.md)
preserves distinct quantities even when the word alone denotes one mile.

## Numbering system inheritance

Compare `FormatInt` with Node's `Intl.NumberFormat.format` across the 86
number locales, `arab`, `deva` and `latn`, USD standard and accounting
with the default symbol, and percent. For each combination use −1234, 1
and 12345678. Of 2,322 comparisons, 385 differed at `09ed967` and 83 differ
with the [root patterns](../../SPECS/50-cldr-data.md). The change resolved
317 differences, left 68 and introduced 15. All 15 use `arab`. The table
shows a representative output for each group of new differences. Escapes
expose nonbreaking spaces and direction marks.

| Locale | Style | Affected inputs | Example | go-intl | Node Intl |
| --- | --- | --- | --- | --- | --- |
| `fa` | USD standard | All three | −1234 | `\u061c-١٬٢٣٤٫٠٠\u00a0$` | `\u061c-\u200e$١٬٢٣٤٫٠٠` |
| `nb` | USD accounting | 1 | 1 | `١٫٠٠\u00a0USD` | `USD\u00a0١٫٠٠` |
| `nb` | Percent | 1 | 1 | `١٠٠٪\u061c` | `١٠٠\u00a0٪\u061c` |
| `zh`, `zh-Hans` | USD standard | All three | −1234 | `\u061c-١٬٢٣٤٫٠٠\u00a0US$` | `\u061c-US$١٬٢٣٤٫٠٠` |
| `zh`, `zh-Hans` | USD accounting | 1, 12345678 | 1 | `١٫٠٠\u00a0US$` | `US$١٫٠٠` |

The four locales lack `arab` currency and percent rows in CLDR 48.1.0
`cldr-numbers-full/main/<locale>/numbers.json`. The pinned
[root XML](../../tools/gen-cldr/cldr/number-root/root.xml) places the currency
after a nonbreaking space, aliases accounting to standard and attaches the
percent sign directly. ICU's `utils::getPatternForStyle` checks the requested
system in its own resources before trying `latn`. Different resource coverage
could explain the outputs. Keep the pinned patterns without locale-specific
ICU overrides. On a CLDR or Node upgrade, recheck those rows and root aliases,
then repeat the comparison and [numbering system tests](../format_test.go).
