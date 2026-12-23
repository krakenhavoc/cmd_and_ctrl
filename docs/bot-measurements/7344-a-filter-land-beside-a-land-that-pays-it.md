# A filter land beside a land that pays it (#7344, S75)

`Config.KeepCountsFilterLands` (`filter_lands.go`; off is the arena's
`heuristic-filterlandsnone`). data35 found it: on cube deal 835104 both
seatings dealt `ta11c-15-wbg` Plains, Forest, Sungrass Prairie and four
spells, and today's bot took the free mulligan as "2 lands in 7" where
the pin kept three lands with Love Song of Night and Day castable on
turn three. Runs: develop `e42b4ef5c` (roll-up 39) plus the change,
tapaudit11's 40-card `ta11c-*` cube decks (`work/tapaudit11-probe`,
built into the measuring binary only), decks from the `work/s82-cards`
dump with its 35 `reversible_card` printings flattened, lockstep,
rotation, `BlockGrace` off, turn budget 60.

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-filterlandsnone`, the five `ta11c-*` cube tables (every deck holds one filter land) | 837000 + 100·table + 0…15 | 160 | 80 / 80, 50.0% (42.3–57.7), Elo +0; deal pairs 1 / 1 / 78 split |
| `heuristic` vs `heuristic-pinned`, cube table `ta11c-14`…`17`, develop then the branch | 835100–835107 | 16 | 4 / 16 → 5 / 16; the one flip is 835104 with today's bot holding `ta11c-15-wbg` (pin T17 → today's bot T14) |
| `boteval strength --seeds 8`, develop and the branch | 1000–1007 | 48 | 29 / 48 on both, 60.4% (46.3–73.0), Elo +73, pairs 6 / 1 / 17; all 48 games the same winner on the same turn |

The window is rare (a seven at the two-land floor holding the deck's one
filter land), so the games can't tell the switch from noise. It is kept
for the hand it stops shipping. Strength suite: 1403 of 1643 on both,
pin 570, no new miss.
