# Scientific and engineering plural operands

Reviewed 2026-10-15 with Go 1.27.2, generated CLDR 48.1.0, and host
Node v26.10.0 / ICU 78.3 / CLDR 48.0. These host observations are not a refresh
of the repository's active Node v26.0.0 fixture lane.

## Decision

Use the decimal string returned by source-value `FormatNumericToString` for
N/I/V/W/F/T, including its option-induced zeros. Determine C/E with the existing
scientific/engineering exponent operation on that rounded source value. Do not
replace the decimal string with a mantissa, or round that mantissa and restore
its magnitude for classification. Special values keep their existing handling.

This follows ECMA-402 `ResolvePlural`, which passes the source formatted string
to `PluralRuleSelect`. The latter's notation-dependent classification is
implementation-defined. Our CLDR implementation retains the scientific exponent
instead of copying FormatJS's exponent-zero choice. Compact selection is a
separate, unchanged contract described in `compact-review.md`.

## Finite evidence matrix

All rows use cardinal rules, halfExpand, and the shown min/max fraction digits.
`both` means scientific and engineering produced the same observations.
Source, mantissa and candidate categories were calculated with the current
Go digit engine and generated rules. Node categories were executed independently.
The FormatJS column is derived from its source algorithm (source string, E=0),
using these CLDR rules; it is not a claim that its polyfill was executed.

| Locale / input | Notation | min/max | Source string | Notation mantissa / E | Chosen source N / I / V / E | Chosen category | Node category | FormatJS-derived category |
|---|---|---|---|---|---|---|---|---|
| en / 1000 | both | 0/3 | 1000 | 1 / 3 | 1000 / 1000 / 0 / 3 | other | other | other |
| fr / 12345678 | scientific | 0/3 | 12345678 | 1.235 / 7 | 12345678 / 12345678 / 0 / 7 | many | many | other |
| fr / 12345678 | engineering | 0/3 | 12345678 | 12.346 / 6 | 12345678 / 12345678 / 0 / 6 | many | many | other |
| ca / 12345678 | scientific | 0/3 | 12345678 | 1.235 / 7 | 12345678 / 12345678 / 0 / 7 | many | many | other |
| ca / 12345678 | engineering | 0/3 | 12345678 | 12.346 / 6 | 12345678 / 12345678 / 0 / 6 | many | many | other |
| ca / 999999.6 | both | 0/0 | 1000000 | 1 / 6 | 1000000 / 1000000 / 0 / 6 | many | many | many |
| en / 1 | both | 2/3 | 1.00 | 1.00 / 0 | 1.00 / 1 / 2 / 0 | other | other | other |
| ru / 1001 | both | 0/0 | 1001 | 1 / 3 | 1001 / 1001 / 0 / 3 | one | many | one |
| en / 0.001 | both | 2/3 | 0.001 | 1.00 / -3 | 0.001 / 0 / 3 / -3 | other | other | other |
| ar / 0.001 | both | 0/0 | 0 | 1 / -3 | 0 / 0 / 0 / 0 | zero | other | zero |

The prior Go path used the mantissa directly: en 1000 became `one`, French
scientific 12345678 became `one`, and the carry case became `one`. Restoring
the rounded mantissa fixes those examples but does not preserve the source
rounding boundary. It changes ru 1001 to N/I=1000 (`many`); for en 0.001 it
produces 0.00100 with V=5/F=100 instead of V=3/F=1 (both T=1); for ar 0.001
it retains N=0.001 instead of the source-rounded zero. These are the reasons
not to reuse NumberFormat's style-operand restoration for PluralRules.

## Carry after source rounding

With Catalan cardinal rules and `maximumFractionDigits: 0`, the first
endpoint rounds to the second before computing the scientific or engineering
exponent. The scaled values 9.5 and 999.5 carry to E=6. Catalan selects
`many` for that exponent. Equal rounded endpoints return the start category
in either order. Compact notation scales the original input first.

The columns show `select(a)`, `select(b)`, `selectRange(a,b)` and
`selectRange(b,a)` in order. Go used CLDR 48.1.0. The host observations
used Node v26.15.0, V8 14.6.202.34-node.58, ICU 78.3 and CLDR 48.0.

| Notation | a | b | Go | Node |
| --- | ---: | ---: | --- | --- |
| scientific | 949999.5 | 950000 | many, many, many, many | other, many, other, other |
| engineering | 999499.5 | 999500 | many, many, many, many | other, many, other, other |
| compact | 999499.5 | 999500 | other, many, other, other | other, many, other, other |

`TestSelectRangeExponentCarry` also checks the two inputs one tenth
below the carry thresholds. Both select `other`. Recheck the table when
ECMA-402 changes `ResolvePlural` or `ResolvePluralRange`, the Catalan
exponent rule changes, or the Node reference is refreshed. V8 delegates
both operations to ICU in `deps/v8/src/objects/js-plural-rules-internal.cc`
(`Select` and `SelectRange`).

## Directed rounding across zero

With `roundingMode: "floor"` and `maximumFractionDigits: 0`, the scientific
mantissas of −910 and 910 round to −10 and 9. Their exponents differ, but
both unsigned source strings are `910`. ECMA-402 `ResolvePluralRange` returns
the start category for equal source strings. Only compact notation needs
an exponent to distinguish equal mantissas at different scales.

The columns give `select(-x)`, `select(x)`, `selectRange(-x, x)` and
`selectRange(x, -x)`. Node v26.15.0 used ICU 78.3 and CLDR 48.0.

| Locale / type | Notation | x | go-intl | Node |
| --- | --- | ---: | --- | --- |
| lv / cardinal | scientific | 910 | zero, zero, zero, zero | zero, zero, other, other |
| en / ordinal | scientific | 91 | one, one, one, one | other, other, other, other |
| ca / cardinal | scientific | 950000 | many, other, many, other | many, other, other, other |
| ca / cardinal | engineering | 999500000 | many, many, many, many | many, many, other, other |

`TestSelectRangeDirectedRounding` covers both endpoint orders. The Catalan
scientific case distinguishes choosing the start category from always choosing
the same category for the pair.

## Sources and reproduction

- `.references/ecma402/spec/pluralrules.html:ResolvePlural/PluralRuleSelect`
  at `730ca2b`: source formatting precedes implementation-defined classification.
- `.references/formatjs/packages/ecma402-abstract/PluralRules/ResolvePlural.ts`
  at `0f12c63`: source decimal string, scientific/engineering exponent zero.
- `.references/node/deps/v8/src/objects/js-plural-rules.cc:JSPluralRules::ResolvePlural`
  and `.references/node/deps/icu-small/source/i18n/number_decimalquantity.cpp:getPluralOperand/fractionCount`
  at `c883ccf3b2`: native classification consumes ICU FormattedNumber and restores
  its exponent for N/I and fraction counts.
- `internal/ecma402/numberformat/exponent.go:ScientificExponent` handles
  exponent carry. PluralRules uses `internal/plural/plural.go:GetBytesOperands`
  for the rounded source string. NumberFormat uses `GetShiftedBytesOperands`
  to restore the magnitude for unit and currency names.

For the finite evidence matrix, run `new Intl.PluralRules(locale, {notation,
minimumFractionDigits: min, maximumFractionDigits: max}).select(value)`.
For either range table, use the two endpoints in both orders. For directed
rounding use `a = -x`, `b = x` and the type from the row. For the carry
table use `type = "cardinal"` and `roundingMode = "halfExpand"`.

```js
function observe(locale, type, notation, roundingMode, a, b) {
  const r = new Intl.PluralRules(locale, {
    type, notation, roundingMode, maximumFractionDigits: 0
  })
  return [r.select(a), r.select(b), r.selectRange(a, b), r.selectRange(b, a)]
}
console.log(observe("en", "ordinal", "scientific", "floor", -91, 91))
```

Public regression tests and operand tests check the chosen source contract
independently of the host output.
