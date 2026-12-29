# Relative time

Format a signed amount and unit, for example yesterday or in three weeks. Construction freezes style, numeric mode, numbering system, number formatter, plural rule and relative patterns. A locale is usable only when relative-time, number and plural data can serve it.

After locale inheritance and before writing runtime tables, the generator checks all eight units. Each needs a long field. An absent short or narrow field inherits the entire long field. Every present field must supply nonempty past and future `other` patterns. Missing plural categories use the corresponding `other` pattern. A pattern can omit or repeat `{0}`. Any other brace is invalid. Direct auto literals are nonempty text and preserve braces verbatim.

The amount is a `float64` representing an ECMAScript Number. Converting large integers to `float64` can merge neighboring values. Validate finiteness and the singular or plural unit spelling at the call boundary. NaN, infinity and unknown units are invalid values. Signed negative zero selects past. Positive zero selects future.

Display and plural selection use the [shortest round-tripping decimal](21-number-math.md#input-and-storage).
For example, `float64(1e18 + 128)` displays as `1,000,000,000,000,000,100` in `ar`.
The final two zeros select the `other` day pattern.

With numeric auto, try the exact locale literal before display rounding. The generator accepts the same keys the formatter looks up, using the shortest round-tripping fixed-point decimal spelling and `0` for either signed zero. Otherwise select the tense from the sign, use the original signed input for plural selection, and partition the absolute amount for display. Embedded number parts, including their literal parts, carry the singular unit. Outer pattern text and a direct auto literal carry none.

In en-US, numeric auto formats 1 day as “tomorrow” and 1.001 days as “in 1.001 days”. Numeric always formats 1.0005 days as “in 1.001 days” using the default three-digit fraction limit and `halfExpand`. The [Node observations](../relativetimeformat/testdata/divergences.md) track these two differences separately.
