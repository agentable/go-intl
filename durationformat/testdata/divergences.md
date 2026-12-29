# Node v26.15.0 observations with ICU 78.3 and CLDR 48.0

id: durationformat-node-v26-15-0-numeric-seconds
source: node:v26.15.0:durationformat:digital
owner: durationformat
status: accepted
adopted_fixture: durationformat-manual-numeric-seconds
reason: Numeric seconds start a new list item after textual minutes. Node adds a clock separator after the minute label.
review_after: 2027-06-30
removal_path: Replay on the next Node or ICU upgrade and resolve when the list separator agrees.

id: durationformat-node-v26-15-0-day-seconds
source: node:v26.15.0:durationformat:digital
owner: durationformat
status: accepted
adopted_fixture: durationformat-manual-day-seconds
reason: With both hours and minutes hidden, the seconds start a new list item. Node joins the day and seconds with a colon.
review_after: 2027-06-30
removal_path: Replay on the next Node or ICU upgrade and resolve when the list separator agrees.

id: durationformat-node-v26-15-0-day-minutes-seconds
source: node:v26.15.0:durationformat:digital
owner: durationformat
status: accepted
adopted_fixture: durationformat-manual-day-minutes-seconds
reason: With hours hidden, minutes and seconds form one list item. Node adds a second colon between the day and minutes.
review_after: 2027-06-30
removal_path: Replay on the next Node or ICU upgrade and resolve when the list separator agrees.
