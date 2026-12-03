# Joining lists

Construct with a locale and a conjunction, disjunction or unit style. Defaults are long conjunction. The input is an ordered slice of strings. Empty input returns an empty string and no parts. One element yields one element part, even when its text is empty. Two elements use the pair template. Longer lists use the start, middle and end templates and preserve all caller text, spacing and punctuation.

Compile the four template roles from generated locale data. Each template contains one occurrence each of the two numbered placeholders, including languages with reversed order. Resolve the logical fold without recursive depth or repeated copying of a growing list. The parts path takes linear work in the final number of parts. Joining their values yields the exact output string.

Contextual conjunction selection applies to the original next element at an applicable pair or end pattern. Spanish changes y to e before i/hi except hia/hie, and o to u before o/ho/8 or the exact string 11 or a prefix of 11 followed by a space. For a Hebrew vav pair/end pattern, insert a hyphen when the next element’s first Unicode scalar is outside Hebrew script, including consideration of marks and presentation forms. An empty element retains the base template. Keep these choices with the resolved language and pattern so unit lists and DurationFormat inherit their correct behavior.
