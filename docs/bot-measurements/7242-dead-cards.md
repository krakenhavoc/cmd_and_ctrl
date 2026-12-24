# A discard sees the dead cards in hand (#7242)

`Config.DiscardSeesDeadCards` (`discard_dead_cards.go`; off =
`heuristic-without:DiscardSeesDeadCards`): a spell an opponent's Kaervek makes lethal, a
ritual with nothing to count, spare ramp and a land with no drop to play it.
`judged-7833f2c6-658-s2` (a tapped dual kept over Abrade) and
`judged-d32a21ac-1795-s0` (Farseek kept over Ghostly Prison) pass and leave
`known-misses.txt`, with no new miss: 2067 of 2505 (the pin 752).
`judged-da80e21d-2070-s3` and `judged-3f43e1c9-1821-s0` pass once their frozen
views carry `damage_is_cast_mv` and `mana_counted`; frozen, they stay known
misses. `issue7242_discard_test.go` holds all four with the switch off.

| measurement | seeds | games | result |
|---|---|---:|---|
| the curated tables against the pin | 1000–1003 | 24 | 13 / 24 (4, 4, 5 of 8 by table); the same winner and turn in every game with the switch off |
| the same tables against `heuristic-without:DiscardSeesDeadCards` | 1000–1003 | 24 | 12 / 24 |

The games are a smoke test and show no gain.
