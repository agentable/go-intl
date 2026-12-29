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

id: durationformat-node-v26-15-0-ar-negative-second
source: node:v26.15.0:durationformat
owner: durationformat
status: accepted
adopted_fixture: durationformat-manual-ar-negative-second
reason: Node renders positive and negative one second with the same Arabic word. Preserve the direction mark and minus sign on the first displayed unit even when its pattern omits the number.
review_after: 2027-06-30
removal_path: Replay after a Node or ICU upgrade and resolve when the text and parts preserve the sign.

id: durationformat-node-v26-15-0-egypt-latin-digits
source: node:v26.15.0:durationformat
owner: durationformat
status: accepted
adopted_fixture: durationformat-manual-egypt-latin-digits
reason: Node reports latn in resolvedOptions but still renders Arabic-Indic digits. Use the resolved numbering system for each clock field as required by FormatNumericHours, FormatNumericMinutes and FormatNumericSeconds.
review_after: 2027-06-30
removal_path: Replay after a Node or ICU upgrade and resolve when the text and parts use Latin digits.

id: durationformat-node-v26-15-0-lost-nanosecond
source: node:v26.15.0:durationformat
owner: durationformat
status: accepted
adopted_fixture: durationformat-manual-retained-nanosecond
reason: Node drops the final nanosecond when combining these fields. ComputeFractionalDigits preserves the exact sum before truncation.
review_after: 2027-06-30
removal_path: Replay after a Node upgrade and resolve when the last nanosecond appears.

id: durationformat-node-v26-15-0-be-fractional-seconds
source: node:v26.15.0:durationformat
owner: durationformat
status: accepted
adopted_fixture: durationformat-manual-be-fractional-seconds
reason: Node displays the 999 nanoseconds but uses the Belarusian singular. The visible fraction selects other. Truncating to whole seconds selects one.
review_after: 2027-06-30
removal_path: Replay after a Node or ICU upgrade and resolve when the unit agrees at both precisions.
