# Plural categories

A message selector constructs `pluralrules.New` with cardinal or ordinal rules and digit options. `Select` returns one of zero, one, two, few, many, or other. Classification depends on the localized rounding policy. Apply it before deriving the operands. The sign does not create a new category. Nonfinite single values select other.

`Category` encodes and decodes the six lowercase category names as text.
Invalid names return `intl.ErrInvalidValue` without changing the receiver.
JSON readers should use the quoted category name in `pluralCategories`.
Numeric enum values are no longer accepted during JSON decoding.

Compute the CLDR operands from decimal text before digit substitution. Preserve integer magnitude, the visible fraction with and without trailing zeros, and both fraction lengths. Generate read-only cardinal and ordinal functions from CLDR. An unknown data locale has no rule and cannot advertise support. Never fabricate an English fallback. Resolved categories must reflect the selected rule.

CLDR `=` ranges contain integers only, including after modulo. A visible zero fraction still represents an integer. For Arabic cardinal rules, `3.0` selects `few`, `3.5` selects `other`, and rounding `3.5` to `4` selects `few`. The `!=` relation excludes the entire list of matching values and ranges.

Compact selection shares the same compact scaling and rounding kernel as NumberFormat (`internal/ecma402/numberformat`), so carries across compact thresholds (for example French `999500` rounding up to `1 M` → `many`) match both NumberFormat and ECMA-402. Under scientific and engineering notation preserve the source magnitude for N/I/V/W/F/T and compute C/E from the rounded magnitude, with carry and engineering multiples of three. Option-supplied visible zeros affect either path.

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
