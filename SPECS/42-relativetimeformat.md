# Relative time

Format a signed amount and unit, for example yesterday or in three weeks. Construction freezes style, numeric mode, numbering system, number formatter, plural rule and relative patterns. A locale is usable only when relative-time, number and plural data can serve it. Resolve missing short or narrow fields through the long style. Every supported unit/style needs past and future other patterns.

The amount is a `float64` representing an ECMAScript Number. Converting large integers to `float64` can merge neighboring values. Validate finiteness and the singular or plural unit spelling at the call boundary. NaN, infinity and unknown units are invalid values. Signed negative zero selects past. Positive zero selects future.

With numeric auto, try the exact locale literal for the numeric key before interpolating a pattern. The key collapses negative zero to zero. Otherwise select the tense from the sign, use the original signed input for plural selection, and partition the absolute amount for display. Preserve patterns that omit or repeat the amount placeholder. Embedded number parts, including their literal parts, carry the singular unit. Outer pattern text and a direct auto literal carry none.
