# Empty list elements

ECMA-402 `CreatePartsFromList` gives each input string its own element part,
including empty strings. In the two empty-element cases in `basic.json`,
Node v26.15.0 produces the same text but drops the empty elements and merges
the adjacent English separators. The manual fixtures preserve every position.
