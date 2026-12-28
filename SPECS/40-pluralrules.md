# Plural categories

A message selector constructs `pluralrules.New` with cardinal or ordinal rules and digit options. `Select` returns one of zero, one, two, few, many, or other. Classification depends on the localized rounding policy. Apply it before deriving the operands. The sign does not create a new category. Nonfinite single values select other.

`Category` encodes and decodes the six lowercase category names as text.
Invalid names return `intl.ErrInvalidValue` without changing the receiver.
JSON readers should use the quoted category name in `pluralCategories`.
Numeric enum values are no longer accepted during JSON decoding.

Compute the CLDR operands from decimal text before digit substitution. Preserve integer magnitude, the visible fraction with and without trailing zeros, and both fraction lengths. Generate read-only cardinal and ordinal functions from CLDR. An unknown data locale has no rule and cannot advertise support. Never fabricate an English fallback. Resolved categories must reflect the selected rule.

CLDR `=` ranges contain integers only, including after modulo. A visible zero fraction still represents an integer. For Arabic cardinal rules, `3.0` selects `few`, `3.5` selects `other`, and rounding `3.5` to `4` selects `few`. The `!=` relation excludes the entire list of matching values and ranges.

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

Under scientific and engineering notation preserve the source magnitude for N/I/V/W/F/T and compute C/E from the rounded magnitude, with carry and engineering multiples of three. Option-supplied visible zeros affect either path.

`SelectRange` rejects NaN and returns `Other` with `intl.ErrInvalidValue`.
The error names the first invalid endpoint (`start` before `end`) and reports
only `NaN` as its value, as in [number ranges](20-numberformat.md).

Resolve both endpoints independently. Equal unsigned rounded values return
the start category. In compact notation both the displayed mantissa and the
exponent after rounding must match. Otherwise look up the ordered category
pair in the locale's range table and use `other` for an absent pair. An
infinity's category is `other`.

In French compact notation with zero maximum fraction digits, 1 to 1,000,000
and 1,000,000 to 1,000,000,000 both select `other`. The range from 999,500 to
1,000,000 selects `many` because both endpoints round to one million.

[Decimal arithmetic](21-number-math.md)
