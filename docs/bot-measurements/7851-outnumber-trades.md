# An outnumbering attacker exposed by a trade (#7851, S75)

`Config.AttackOutnumberTrades` (`attack_outnumber_trade.go`; off =
`heuristic-without:AttackOutnumberTrades`). Under `PriceOutnumberLoss` a
blocker that kills the attacker and dies now exposes it when the defender
gains more (the attacker's worth and its commander tax) than the blocker
costs it. That cost, in the single-attacker and wide-swing prices, is the
blocker's body less what its own death pays back (`deathPayback`:
Wurmcoil Engine's Wurms).

| measurement | result |
|---|---|
| strength suite | 2383 / 2754 on develop and on the branch (pin 821), no position changed |
| head to head, switch on vs off, two seats each, rotated, seeds 7851000–7851011, turn budget 40 | 24 / 48, 50.0% (36.4–63.6), pairs 0 same / 24 split, 0 stalls |
| tables | `boros-voltron, mono-green-stompy, mardu-vampires, mono-black-aristocrats` (bot62's table) 12 / 24; `mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats` 12 / 24 |
| `boteval strength --seeds 4` vs the pin (curated) | 19 / 24 (79.2%, 59.5–90.8), Elo +232, pairs 8 / 1 same, 3 split; every game has develop `d4cf00a8f`'s winner on the same turn |
| arena pin, seed 31 (two heuristic seats) | at move 186 seat 0's Commander Bear no longer attacks "outnumbers their blockers (+1.65)" into seat 1's untapped Commander Bear, which traded with it; 372 → 352 moves, same turn 9 |

No difference is detectable in games: every pair split with the seat. The
case for the switch is the wrong decision it removes, shown by seed 31 and
by the unit tests cut down from bot62's 6262504 and 6262509 boards.
