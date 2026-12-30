# Plural categories

A message selector constructs `pluralrules.New` with cardinal or ordinal rules and digit options. `Select` returns one of zero, one, two, few, many, or other. Classification depends on the localized rounding policy. Apply it before deriving the operands. The sign does not create a new category. Nonfinite single values select other.

`Category` encodes and decodes the six lowercase category names as text.
Decoding an invalid name returns `intl.ErrInvalidValue` without changing
the receiver. Encoding an out-of-range category returns the same error.
`String` still displays unknown categories as `other`.
JSON readers should use the quoted category name in `pluralCategories`.
Numeric enum values are no longer accepted during JSON decoding.

Compute the CLDR operands from decimal text before digit substitution. Preserve integer magnitude, the visible fraction with and without trailing zeros, and both fraction lengths. Generate read-only cardinal and ordinal functions from CLDR. An unknown data locale has no rule and cannot advertise support. Never fabricate an English fallback. Resolved categories must reflect the selected rule.

Reject blank locale keys in cardinal, ordinal and range data. Within each
locale, keys beginning with `pluralRule` or `pluralRange` must match the
table's syntax, even when other entries are valid. Cardinal and ordinal
tables use `pluralRule-count-<category>`. Range tables use
`pluralRange-start-<category>-end-<category>`. Ignore unrelated metadata.

Only `other` may omit its condition. Samples after `@` do not count as a condition.
Require a term on each side of `and` and `or`.
Parse comparison values, range bounds and moduli as decimal
integers even with leading zeros. Each must fit the generated operation
on all supported architectures. Moduli must be positive. Reject empty
list items, negative comparison values and reversed bounds.

For `n`, the supported CLDR constants and range bounds are integers.
Test membership using `I` only when `W` is zero. A nonzero fraction
survives integer modulo and satisfies `!=` for the entire list.
Visible trailing zeros still count for rules that test `V`. For Arabic
cardinal rules, `3.0` selects `few`, `3.5` selects `other`, and rounding
`3.5` to `4` selects `few`.

In compact notation, use NumberFormat's scaling and rounding, including a
carry into the next compact pattern. Shift the rounded mantissa back by the
chosen exponent to derive N/I/V/W/F/T and keep that exponent in C/E. This
differs from ECMA-402 `ResolvePlural`, which passes the unscaled
`FormatNumericToString` result to `PluralRuleSelect`.
With zero maximum fraction digits, French
999,499.6 becomes 999 thousand (`other`) and 999,500.4 becomes 1 million
(`many`). Without scaling, both round to 999,500.

If the mantissa rounds to zero, retain the exponent and apply the first
matching CLDR rule. At zero fraction digits and rounding increment 5,
1,000,000 yields I=0 and E=6. French and Brazilian Portuguese select
`one`, while European Portuguese selects `many`. See the
[compact reference review](../pluralrules/testdata/compact-review.md).

For scientific and engineering notation, round the source value first.
Use that decimal text, including visible zeros, for N/I/V/W/F/T. Compute
C/E from the rounded value, allowing a carry and keeping engineering
exponents divisible by three. With zero maximum fraction digits, Catalan
scientific 949,999.5 rounds to 950,000 before the exponent calculation,
so the mantissa carries and E becomes 6. Both endpoints of the range
949,999.5 to 950,000 select `many`, as does the range itself.
See the [notation reference review](../pluralrules/testdata/notation-review.md).

`SelectRange` rejects NaN and returns `Other` with `intl.ErrInvalidValue`.
The error names the first invalid endpoint (`start` before `end`) and reports
only `NaN` as its value, as in [number ranges](20-numberformat.md).

Resolve both endpoints independently. Equal unsigned rounded source strings
return the start category, even when directed rounding gives the two
scientific or engineering mantissas different exponents. Compact notation
compares both the displayed mantissa and its exponent. When the endpoints
differ, look up the ordered category pair in the locale's range table and
use `other` for an absent pair. An infinity's category is `other`.

For English cardinal rules, −1 and 1 both produce the digits `1`, so the
range selects `one`. Node v26.15.0 with ICU 78.3 selects `other`. Keep the
[original observation](../pluralrules/testdata/conformance/node-v26/range.json)
and the [independent expectation](../pluralrules/testdata/conformance/manual/bridge-equality.json)
together when reviewing this difference.

In French compact notation with zero maximum fraction digits, 1 to 1,000,000
and 1,000,000 to 1,000,000,000 both select `other`. The range from 999,500 to
1,000,000 selects `many` because both endpoints round to one million.

[Decimal arithmetic](21-number-math.md)
