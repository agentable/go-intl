# Node v26.15.0 observations with ICU 78.3 and CLDR 48.0

id: listformat-node-v26-15-0-empty-elements
source: node:v26.15.0:listformat:empty-elements
owner: listformat
status: accepted
adopted_fixture: listformat-manual-empty-elements
reason: Node drops empty elements and merges adjacent separators. CreatePartsFromList preserves each element and its position.
review_after: 2027-06-30
removal_path: Resolve when native parts preserve the empty elements and both separators.

id: listformat-node-v26-15-0-empty-elements-narrow-unit
source: node:v26.15.0:listformat:empty-elements
owner: listformat
status: accepted
adopted_fixture: listformat-manual-empty-elements-narrow-unit
reason: Japanese narrow units concatenate without separators. Node drops the two empty elements despite retaining the same text.
review_after: 2027-06-30
removal_path: Resolve when native parts retain all four elements.
