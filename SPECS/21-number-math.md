# Exact values and rounding

A NumberFormat or PluralRules value represents a mathematical input that survives until rounding. Signed and unsigned integers and arbitrary precision integers keep their magnitude. A nil big integer represents zero. Float input represents its supplied binary value, including signed zero, NaN and infinities. An exact string is parsed directly. Accept whitespace-only as zero and unsigned radix integer syntax. Invalid tokens report an invalid value with the decimal diagnostic. Preserve the sign when an extreme finite input underflows to zero and handle overflow according to Intl numeric-string semantics.

Keep decimal arithmetic and the backing decimal library private. Shared operations own comparisons, scaling by a power of ten, magnitude, visible fractional digits and exact adjacent rounding candidates. Determine logarithmic magnitude using decimal coefficients and exponents. Float logarithms can cross a power-of-ten boundary during conversion.

## Rounding choices

Fraction-digit rounding quantizes to the selected decimal increment. Significant-digit rounding selects magnitude from the input. More/less precision resolves the two candidates using their rounding magnitudes under the specified priority. Preserve the winning branch and its visible zeros. Rounding increments greater than one require a compatible fraction-digit branch and equal minimum and maximum fraction digits. Apply `stripIfInteger` to the final representation.

For `ceil` and `floor`, direction follows the signed number line. `expand` moves away from zero and `trunc` moves toward zero. At equal distance, `halfCeil`, `halfFloor`, `halfExpand`, and `halfTrunc` take those respective directions. `halfEven` selects the candidate with an even increment index. Avoid reducing these choices to a single absolute-value rounding mode. Recompute the notation exponent after a carry, and preserve a negative sign on rounded zero for the sign-display step.
