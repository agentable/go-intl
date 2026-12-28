# Exact values and rounding

A NumberFormat or PluralRules value represents a mathematical input that survives until rounding. Signed and unsigned integers and arbitrary precision integers keep their magnitude. A nil big integer represents zero. An exact string is parsed directly. Accept whitespace-only as zero and unsigned radix integer syntax. Invalid tokens report an invalid value with the decimal diagnostic. Preserve the sign when an extreme finite input underflows to zero and handle overflow according to Intl numeric-string semantics.

Keep decimal arithmetic and its internal representation private. Shared operations own comparisons, scaling by a power of ten, magnitude, visible fractional digits and exact adjacent rounding candidates. Determine logarithmic magnitude using decimal coefficients and exponents. Float logarithms can cross a power-of-ten boundary during conversion.

## Input and storage

A `decimal.Value` represents the number independently of how it was created.
Formatting and plural selection, including ranges, must agree before and
after a text or JSON round trip. Callers that need the original signed or
unsigned integer retain it separately.

`decimal.Float`, `FormatFloat` and `SelectFloat` use the shortest decimal
representation that rounds back to the supplied `float64`. Preserve signed
zero, NaN and infinities. Even an exactly representable integer can have
a shorter decimal representation. For example, `decimal.Float(1 << 57)`
yields `144115188075855870` and the Russian cardinal category `many`.
The exact integer `144115188075855872` selects `few`. Use `decimal.Int`,
`decimal.Uint` or `decimal.BigInt` to preserve each integer digit.

`decimal.Parse` applies the Intl string range even to a sequence of decimal
digits. A magnitude at or above 2¹⁰²⁴ − 2⁹⁷⁰ becomes infinity with the input
sign. A magnitude at or below 2⁻¹⁰⁷⁵ becomes signed zero. A caller with a
`big.Int` uses `decimal.BigInt` to preserve the exact integer across both
formatting and plural selection.

`Value.UnmarshalText` restores [stored values](73-json-records.md#decimal-values).
It trims the same whitespace as `Parse` and accepts a full decimal integer with
an optional sign at any representable magnitude. Decimal input containing a
point or exponent that would overflow fails with `intl.ErrInvalidValue`.
The error names `decimal` and `value`, preserves the original input and cause,
and requests full integer digits. A failed read leaves the receiver unchanged.
All other inputs follow `Parse`, including radix integers, explicit infinity,
NaN, and signed underflow.

## Rounding choices

Fraction-digit rounding quantizes to the selected decimal increment. Significant-digit rounding selects magnitude from the input. More/less precision resolves the two candidates using their rounding magnitudes under the specified priority. Preserve the winning branch and its visible zeros. Rounding increments greater than one require a compatible fraction-digit branch and equal minimum and maximum fraction digits. Apply `stripIfInteger` to the final representation.

For `ceil` and `floor`, direction follows the signed number line. `expand` moves away from zero and `trunc` moves toward zero. At equal distance, `halfCeil`, `halfFloor`, `halfExpand`, and `halfTrunc` take those respective directions. `halfEven` selects the candidate with an even increment index. Avoid reducing these choices to a single absolute-value rounding mode. Recompute the notation exponent after a carry, and preserve a negative sign on rounded zero for the sign-display step.
