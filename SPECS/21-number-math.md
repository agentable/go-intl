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

`decimal.Parse` applies the Intl string range to decimal strings and to
binary, octal and hexadecimal integers. A magnitude at or above
2¹⁰²⁴ − 2⁹⁷⁰ becomes infinity with the input sign. A magnitude at or
below 2⁻¹⁰⁷⁵ becomes signed zero. These limits apply on both 32-bit and
64-bit systems. Validate the entire literal before applying them. A stray
suffix makes even an overflowing number invalid, and a nonzero digit far
beyond the last digit of the lower midpoint can keep a value above zero.
Use `decimal.BigInt` to preserve an exact integer across both formatting
and plural selection.

`Value.UnmarshalText` restores [stored values](73-json-records.md#decimal-values).
It trims the same whitespace as `Parse` and accepts a full decimal integer with
an optional sign at any representable magnitude. Decimal input containing a
point or exponent that would overflow fails with `intl.ErrInvalidValue`.
The error names `decimal` and `value`, preserves the original input and cause,
and requests full integer digits. A failed read leaves the receiver unchanged.
All other inputs follow `Parse`, including radix integers, explicit infinity,
NaN, and signed underflow.

## Rounding choices

Fraction-digit rounding quantizes to the selected decimal increment.
Increments greater than one require fraction-digit rounding with equal
minimum and maximum fraction digits. Significant-digit rounding selects
the initial magnitude from the input.

When both candidates compete, compare their rounding magnitudes after
any carry. At equal magnitudes, `morePrecision` selects significant digits
and `lessPrecision` selects fraction digits. Keep the winning candidate's
visible zeros before applying `stripIfInteger`. With two fixed fraction
digits and at most three significant digits, `morePrecision` formats
`1.2` as `1.2` and `9.995` as `10.00`. The carry into 10 makes the
fraction-digit candidate more precise.

For `ceil` and `floor`, direction follows the signed number line. `expand` moves away from zero and `trunc` moves toward zero. At equal distance, `halfCeil`, `halfFloor`, `halfExpand`, and `halfTrunc` take those respective directions. `halfEven` selects the candidate with an even increment index. Preserve a negative sign on rounded zero for the sign-display step.

For scientific, engineering and compact notation, go-intl checks for a
carry by rounding the signed mantissa. This project choice differs from
the absolute-value preview in ECMA-402 `ComputeExponent`. In English
scientific notation with zero fraction digits, `ceil` gives `-9E0` for
`-9.9` and `floor` gives `-1E1`. If the exponent changes, rescale the
original value and round it at the new scale. With increment 2 and zero
fraction digits, English compact notation therefore formats `999.5` as
`0K` because `0.9995` is closer to 0 than to 2.

The [NumberFormat differences](../numberformat/testdata/divergences.md)
record where Node treats string range limits or a carry differently.
