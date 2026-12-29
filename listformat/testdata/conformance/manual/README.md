# Empty list elements

Use `[]` for no items and `[""]` for one empty item. The formatting runner
rejects `null` and `[null]`.

ECMA-402 `CreatePartsFromList` gives each input string its own element part,
including empty strings. The [Node observations](../node-v26/empty-elements.json)
and the [adopted cases](basic.json) agree on text but differ on parts.
The [difference records](../../divergences.md) pair each observation with its
corresponding test.
