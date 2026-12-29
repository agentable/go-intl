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

id: numberformat-formatjs-misc-test-ts-e01356b640dd68c3651b243cef6bc555647f2cf43b4425bd6c220a91a7b5d781
source: formatjs:packages/intl-numberformat/tests/misc.test.ts
owner: numberformat
status: accepted
adopted_fixture: numberformat-manual-adopted-compact-percent
reason: Reviewed 2026-10-04. en-BS, input 10000, compact percent: FormatJS expects 1M. ECMA PartitionNumberPattern requires the percentSign part. Generated number payloads omit en-BS; NumberFormat/New uses the shared generated written-new best-fit matcher, selects en-GB, and uses pinned en-GB decimal compact m plus the percent pattern. The adopted output is 1m% with a percentSign part. Host Node v26.10.0 / ICU 78.3 / CLDR 48.0 gives en-BS 1M% and en-GB 1m% but marks % as unit; text agreement does not imply part-type agreement. Sources: numberformat/numberformat.go, internal/ecma402/constructor_locale.go, internal/localematcher/compiled.go, tools/locale-profile.json, tools/gen-cldr/.cldr-json/node_modules/cldr-numbers-full/main/en-GB/numbers.json, .references/ecma402/spec/numberformat.html (PartitionNumberPattern).
review_after: 2026-12-31
removal_path: Re-evaluate this exact input if the reference expectation, cited normative contract, or pinned data changes; retain the independent complete public assertions and resolve only when the observations agree.

id: numberformat-formatjs-misc-test-ts-9cbd1d9e79d927b2a1df62aea18511bcc15ea9cc3dc7334a57089233dda91145
source: formatjs:packages/intl-numberformat/tests/misc.test.ts
owner: numberformat
status: accepted
adopted_fixture: numberformat-manual-adopted-compact-grouping-10000
reason: Reviewed 2026-10-04. en compact short, fraction digits 0..2, input 10000000000000000: FormatJS expects 10000T. ECMA [[UseGrouping]] makes positions and presence implementation-defined. The displayed four-digit mantissa groups under pinned en/min2, producing 10,000T. Host Node v26.10.0 / ICU 78.3 / CLDR 48.0 agrees with complete text/parts/resolved JSON. Sources: numberformat/notation.go, numberformat/finite.go, .references/ecma402/spec/numberformat.html ([[UseGrouping]]), .references/node/deps/icu-small/source/i18n/number_compact.cpp.
review_after: 2026-12-31
removal_path: Re-evaluate this exact input if the reference expectation, cited normative contract, or pinned data changes; retain the independent complete public assertions and resolve only when the observations agree.

id: numberformat-formatjs-misc-test-ts-6274faf88b574c4356a39a694e4d2324b0d3a555db56033722f3fe720302024f
source: formatjs:packages/intl-numberformat/tests/misc.test.ts
owner: numberformat
status: accepted
adopted_fixture: numberformat-manual-adopted-compact-grouping-55000
reason: Reviewed 2026-10-04. en compact short, fraction digits 0..2, input 55000000000000000: FormatJS expects 55000T. ECMA [[UseGrouping]] makes positions and presence implementation-defined. The displayed five-digit mantissa groups under pinned en/min2, producing 55,000T. Host Node v26.10.0 / ICU 78.3 / CLDR 48.0 agrees with complete text/parts/resolved JSON. Sources: numberformat/notation.go, numberformat/finite.go, .references/ecma402/spec/numberformat.html ([[UseGrouping]]), .references/node/deps/icu-small/source/i18n/number_compact.cpp.
review_after: 2026-12-31
removal_path: Re-evaluate this exact input if the reference expectation, cited normative contract, or pinned data changes; retain the independent complete public assertions and resolve only when the observations agree.

id: numberformat-formatjs-misc-test-ts-dc3f2dd7e146f1d083ab6ad725d28421874941cc9bd3c29d3ffcb29ff00f0766
source: formatjs:packages/intl-numberformat/tests/misc.test.ts
owner: numberformat
status: accepted
adopted_fixture: numberformat-manual-adopted-signed-range-positive
reason: Reviewed 2026-10-04. pt-PT EUR suffix, signDisplay always, range 2.9 to 3.1: FormatJS expects +2,90 - 3,10 NBSP EUR. Adopted text keeps + on both endpoints and shares the currency suffix with pinned CLDR 48.1.0 separator. ECMA CollapseNumberRange explicitly permits retaining endpoint affixes. The adopted fixture asserts complete text/range parts/sources/resolved JSON: signs are startRange/endRange and currency/NBSP are shared. Host Node v26.10.0 / ICU 78.3 / CLDR 48.0 shares one +; its legal attribution is a different strategy. Original FormatJS fixture only observes text. Sources: numberformat/range.go, .references/ecma402/spec/numberformat.html (CollapseNumberRange), .references/formatjs/packages/ecma402-abstract/NumberFormat/CollapseNumberRange.ts.
review_after: 2026-12-31
removal_path: Re-evaluate this exact input if the reference expectation, cited normative contract, or pinned data changes; retain the independent complete public assertions and resolve only when the observations agree.

id: numberformat-formatjs-misc-test-ts-e3cc5894b4f5da76aae48d71707a416424697bd476806d00177f5de4aa6b1ad0
source: formatjs:packages/intl-numberformat/tests/misc.test.ts
owner: numberformat
status: accepted
adopted_fixture: numberformat-manual-adopted-signed-range-negative
reason: Reviewed 2026-10-04. pt-PT EUR suffix, signDisplay always, range -3.1 to -2.9: FormatJS expects -3,10 - 2,90 NBSP EUR. Adopted text keeps - on both endpoints and shares the currency suffix with pinned CLDR 48.1.0 separator. ECMA CollapseNumberRange explicitly permits retaining endpoint affixes. The adopted fixture asserts complete text/range parts/sources/resolved JSON: signs are startRange/endRange and currency/NBSP are shared. Host Node v26.10.0 / ICU 78.3 / CLDR 48.0 shares one -; its legal attribution is a different strategy. Original FormatJS fixture only observes text. Sources: numberformat/range.go, .references/ecma402/spec/numberformat.html (CollapseNumberRange), .references/formatjs/packages/ecma402-abstract/NumberFormat/CollapseNumberRange.ts.
review_after: 2026-12-31
removal_path: Re-evaluate this exact input if the reference expectation, cited normative contract, or pinned data changes; retain the independent complete public assertions and resolve only when the observations agree.

id: numberformat-node-v26-15-0-half-degree
source: node:v26.15.0:numberformat:edge
owner: numberformat
status: accepted
adopted_fixture: numberformat-manual-adopted-half-degree
reason: Hebrew long degrees select the one category for 0.5. Node renders the phrase for exactly one degree, making 0.5 and 1 indistinguishable. Use the numeric other pattern for the fraction so both endpoints remain visible in a range.
review_after: 2027-06-30
removal_path: Replay the half-degree fixture after a Node or CLDR upgrade and resolve when both the number and the unit agree.
