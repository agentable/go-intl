# Accepted reference differences
# Original reference expectations remain unchanged. Each adopted_fixture checks text, parts and resolved options for the same call.

id: numberformat-node-v26-signed-underflow
source: node:v26.15.0:numberformat:edge
owner: numberformat
status: accepted
adopted_fixture: numberformat-manual-signed-underflow
reason: Node keeps the decimal string and prints -1E-400. ECMA-402 ToIntlMathematicalValue converts this magnitude to negative zero before scientific formatting, giving -0E0.
review_after: 2027-06-30
removal_path: Replay the string input on the next Node update and resolve when the negative zero and exponent agree.

id: numberformat-node-v26-hex-overflow
source: node:v26.15.0:numberformat:edge
owner: numberformat
status: accepted
adopted_fixture: numberformat-manual-hex-overflow
reason: Node treats the hexadecimal string for 2¹⁰²⁴ − 2⁹⁷⁰ as a BigInt and prints 1.79769E308. ECMA-402 ToIntlMathematicalValue applies the overflow midpoint to all numeric strings, giving infinity.
review_after: 2027-06-30
removal_path: Replay the hexadecimal string on the next Node update and resolve when the infinity part agrees.

id: numberformat-node-v26-compact-increment-carry
source: node:v26.15.0:numberformat:edge
owner: numberformat
status: accepted
adopted_fixture: numberformat-manual-compact-increment-carry
reason: Node prints 2K after rescaling the rounded preview of 1000. ECMA-402 PartitionNumberPattern scales the original 999.5 by the new exponent. With increment 2 the resulting 0.9995 rounds to 0K.
review_after: 2027-06-30
removal_path: Replay this compact increment on the next Node update and resolve when text and parts agree.

# The FormatJS fixtures were reviewed on 2026-10-04. Their original capture revision is unknown.
# Comparisons below use the assertions in packages/intl-numberformat/tests/misc.test.ts at 9fbee9289e32a67712cd6136089108c381729456.

id: numberformat-formatjs-misc-test-ts-e01356b640dd68c3651b243cef6bc555647f2cf43b4425bd6c220a91a7b5d781
source: formatjs:packages/intl-numberformat/tests/misc.test.ts
owner: numberformat
status: accepted
adopted_fixture: numberformat-manual-adopted-compact-percent
reason: The historical en-BS fixture expects 1M for 10000. FormatJS 9fbee92 expects 1M% (line 113). Our locale profile selects en-GB, whose compact suffix is m, yielding 1m% with a percentSign part. Node v26.10.0 also prints 1m% for en-GB but labels % as unit.
review_after: 2026-12-31
removal_path: On recapture, compare the resolved locale, suffix case and percentSign part with the adopted fixture.

id: numberformat-formatjs-misc-test-ts-9cbd1d9e79d927b2a1df62aea18511bcc15ea9cc3dc7334a57089233dda91145
source: formatjs:packages/intl-numberformat/tests/misc.test.ts
owner: numberformat
status: accepted
adopted_fixture: numberformat-manual-adopted-compact-grouping-10000
reason: The historical en fixture expects 10000T for 1e16. With min2 grouping the five-digit mantissa becomes 10,000T. FormatJS 9fbee92 (line 674) and Node v26.10.0 agree with the adopted text.
review_after: 2026-12-31
removal_path: Resolve when a fresh capture includes the grouping separator. Keep the adopted parts and options checks.

id: numberformat-formatjs-misc-test-ts-6274faf88b574c4356a39a694e4d2324b0d3a555db56033722f3fe720302024f
source: formatjs:packages/intl-numberformat/tests/misc.test.ts
owner: numberformat
status: accepted
adopted_fixture: numberformat-manual-adopted-compact-grouping-55000
reason: The historical en fixture expects 55000T for 5.5e16. With min2 grouping the five-digit mantissa becomes 55,000T. FormatJS 9fbee92 (line 675) and Node v26.10.0 agree with the adopted text.
review_after: 2026-12-31
removal_path: Resolve when a fresh capture includes the grouping separator. Keep the adopted parts and options checks.

id: numberformat-formatjs-misc-test-ts-dc3f2dd7e146f1d083ab6ad725d28421874941cc9bd3c29d3ffcb29ff00f0766
source: formatjs:packages/intl-numberformat/tests/misc.test.ts
owner: numberformat
status: accepted
adopted_fixture: numberformat-manual-adopted-signed-range-positive
reason: For pt-PT EUR with signDisplay always, the historical fixture and FormatJS 9fbee92 (line 1215) expect +2,90 - 3,10 €. Node v26.10.0 also shares one plus sign. ECMA-402 CollapseNumberRange allows us to keep both signs in +2,90 - +3,10 € and share the currency suffix.
review_after: 2026-12-31
removal_path: On recapture, check that both plus signs remain with their respective endpoints and the currency suffix is shared.

id: numberformat-formatjs-misc-test-ts-e3cc5894b4f5da76aae48d71707a416424697bd476806d00177f5de4aa6b1ad0
source: formatjs:packages/intl-numberformat/tests/misc.test.ts
owner: numberformat
status: accepted
adopted_fixture: numberformat-manual-adopted-signed-range-negative
reason: For pt-PT EUR with signDisplay always, the historical fixture expects -3,10 - 2,90 €. Node v26.10.0 also shares one minus sign. FormatJS 9fbee92 (line 1219) agrees with the adopted text -3,10 - -2,90 €, which keeps a minus sign at each endpoint.
review_after: 2026-12-31
removal_path: Resolve when a fresh capture retains both minus signs. Keep the adopted endpoint source and shared currency checks.

id: numberformat-node-v26-15-0-half-degree
source: node:v26.15.0:numberformat:edge
owner: numberformat
status: accepted
adopted_fixture: numberformat-manual-adopted-half-degree
reason: Hebrew long degrees select the one category for 0.5. Node renders the phrase for exactly one degree, making 0.5 and 1 indistinguishable. Use the numeric other pattern for the fraction so both endpoints remain visible in a range.
review_after: 2027-06-30
removal_path: Replay the half-degree fixture after a Node or CLDR upgrade and resolve when both the number and the unit agree.

id: numberformat-node-v26-tr-percent-unit
source: node:v26.15.0:numberformat:edge
owner: numberformat
status: accepted
adopted_fixture: numberformat-manual-adopted-tr-percent-unit
reason: ICU 78.3 places the minus before the percent sign in -%1. The Turkish short unit pattern %{0} in CLDR 48.1.0 places the signed quantity after the unit, giving %-1.
review_after: 2027-06-30
removal_path: Replay after a Node or CLDR upgrade and resolve when the unit and minus sign appear in the same order.

id: numberformat-node-v26-tr-lira-name
source: node:v26.15.0:numberformat:edge
owner: numberformat
status: accepted
adopted_fixture: numberformat-manual-adopted-tr-lira-name
reason: ICU 78.3 applies the TRY symbol pattern before adding the currency name. The Turkish currency name pattern {0} {1} in CLDR 48.1.0 gives 1,00 Türk lirası with one currency part.
review_after: 2027-06-30
removal_path: Replay after a Node or CLDR upgrade and resolve when both the text and currency parts agree.
