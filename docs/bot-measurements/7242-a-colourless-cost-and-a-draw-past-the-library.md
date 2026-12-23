# A discard sees a {C} cost and a draw past the library (#7242)

`Config.DiscardSeesUncastable` (`discard_uncastable.go`; off =
`heuristic-without:DiscardSeesUncastable`): a `{C}` pip no source makes counts as
a gap (CR 107.4c), and an instant or sorcery that draws more cards than the
library holds keeps nothing (CR 704.5b). `judged-520d49c6-507-s1` (Eldrazi
Confluence kept over the only land) and `judged-e772f1dc-2289-s3` (Shamanic
Revelation, 32 creatures and 28 cards of library) pass and leave
`known-misses.txt`, with no new miss: 2051 of 2502 (the pin 750).
`issue7242_discard_test.go` holds both with the switch off, and shows that
`judged-50945cb6-1177-s1` and `judged-719f0c8c-1807-s2` already pass under
`DiscardSeesGraveyard` once their frozen views carry `flashback_life` and
`damages_controller`; frozen, they stay known misses.

| measurement | seeds | games | result |
|---|---|---:|---|
| `boteval strength --seeds 4` against the pin | 1000–1003 | 24 | 14 / 24 (4, 5, 5 of 8 by table), the same as develop `3fbdfe47d` |
| the same tables against `heuristic-without:DiscardSeesUncastable` | 1000–1003 | 24 | 12 / 24 |

The games are a smoke test, not evidence of a gain: they show no
regression, and few decks run a `{C}` cost.
