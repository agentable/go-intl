# Numeric boundaries and unit ranges

The following comparisons use Node v26.15.0 with ICU 78.3 and CLDR 48.0.
They explain the expectations in [decimal input tests](../../decimal_input_test.go)
and [unit range tests](../range_test.go). They do not skip fixture assertions.

| Input | go-intl | Node Intl |
| --- | --- | --- |
| Decimal strings for (5¹⁰⁷⁵ + k) × 10⁻¹⁰⁷⁵, k = −1, 0, 1 | `0E0`, `0E0`, `2.47033E-324` | `2.47033E-324` for all three |
| Hex strings for 2¹⁰²⁴ − 2⁹⁷⁰ + k, k = −1, 0, 1 | `1.79769E308`, `∞`, `∞` | `1.79769E308` for all three |
| Russian cardinal, floating-point 2⁵⁷ | `many` | `few` |
| Nepali long miles, 2 to 1 | `२ माइल–माइल` | `माइल`, also returned for 0 to 1 and 3 to 1 |

The first two rows use English scientific notation with at most six significant
digits. [Numeric conversion](../../SPECS/21-number-math.md) applies the zero
and infinity thresholds before formatting and retains digits inside them.
For 2⁵⁷, the shortest round-trip decimal ends in 870. Exact integer inputs
end in 872 and select `few`. The [range rule](../../SPECS/20-numberformat.md)
preserves distinct quantities even when the word alone denotes one mile.
