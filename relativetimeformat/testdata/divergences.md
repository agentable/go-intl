# Node v26.15.0 observations with ICU 79.1 and CLDR 49.0

id: relativetimeformat-node-v26-15-0-day-near-one
source: node:v26.15.0:relativetimeformat:day-boundaries
owner: relativetimeformat
status: accepted
adopted_fixture: relativetimeformat-manual-day-near-one
reason: ECMA-402 PartitionRelativeTimePattern looks up the exact input before display rounding. The en-US key 1.001 has no literal. ICU rounds small offsets to hundredths for this lookup, so Node returns tomorrow.
review_after: 2027-06-30
removal_path: Replay on the next Node or ICU upgrade and resolve when text and parts agree with the exact lookup.

id: relativetimeformat-node-v26-15-0-day-half-expand
source: node:v26.15.0:relativetimeformat:day-boundaries
owner: relativetimeformat
status: accepted
adopted_fixture: relativetimeformat-manual-day-half-expand
reason: With three fraction digits and halfExpand rounding, 1.0005 displays as 1.001 and selects other. Standalone Node NumberFormat and PluralRules agree. Node RelativeTimeFormat instead emits in 1 day.
review_after: 2027-06-30
removal_path: Replay on the next Node or ICU upgrade and resolve when text and parts agree with the number and plural results.

# Node v26.15.0 observations with ICU 78.3 / CLDR 48.0 and ICU 79.1 / CLDR 49.0

id: relativetimeformat-node-v26-15-0-sv-arab-group
source: node:v26.15.0:relativetimeformat:number-symbols
owner: relativetimeformat
status: accepted
adopted_fixture: relativetimeformat-manual-sv-arab-group
reason: Swedish with arab digits uses U+066C for grouping in the bundled CLDR 48.1 data, matching standalone NumberFormat. Both Node builds use U+00A0.
review_after: 2027-06-30
removal_path: Resolve when replay agrees on the grouping separator in both text and parts.
