# Node v26.15.0 observations with ICU 78.3 / CLDR 48.0 and ICU 79.1 / CLDR 49.0

id: displaynames-node-v26-dialect
source: node:v26.15.0:displaynames
owner: displaynames
status: accepted
adopted_fixture: displaynames-manual-dialect
reason: Go uses the translated zh-Hans prefix. Node lists the script and region separately.
review_after: 2027-06-30
removal_path: Replay zh-Hans-CN after a Node or CLDR update. Resolve when the name and presence agree.

id: displaynames-node-v26-variants
source: node:v26.15.0:displaynames
owner: displaynames
status: accepted
adopted_fixture: displaynames-manual-variants
reason: Go translates both variants in canonical order. Node returns undefined with fallback none.
review_after: 2027-06-30
removal_path: Replay sl-rozaj-1994 after a Node or CLDR update. Resolve when the name and presence agree.
