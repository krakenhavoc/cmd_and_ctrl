# An edict bullet at a player with nothing to sacrifice (#7346, S75)

`Config.EmptyEdictBullets` (`edict_bullets.go`; off is the arena's
`heuristic-emptyedicts`). data35 found it: on cube deal 835104 A, turn 7,
`ta11c-14-wug` cast Dromoka's Command as a sacrifice at a player with no
enchantment plus a fight (+9.75), over a +1/+1 counter on its own
Undercover Crocodelf with the same fight (+8.35). With the switch the
empty sacrifice prices +7.95 and the counter line is cast. Runs: develop
`e42b4ef5c` (roll-up 39) plus the change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened
(the `ta11c-*` cube decks from `work/tapaudit11-probe`, built into the
measuring binary only), lockstep, rotation, `BlockGrace` off, turn
budget 60.

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-emptyedicts`: cube `ta11c-14`…`17` (Dromoka's Command), the four BLC precons (Rootcast Apprenticeship), the four M3C precons (Riveteers Charm) | 838000 + 100·table + 0…15 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0; deal pairs 1 / 1 / 46 split |
| `heuristic` vs `heuristic-pinned`, cube `ta11c-14`…`17`, develop then the branch | 835100–835107 | 16 | 4 / 16 → 5 / 16; the one flip is 835104 A (pin T15 → today's bot T13) |
| `boteval strength --seeds 8`, develop and the branch | 1000–1007 | 48 | 29 / 48 on both, 60.4% (46.3–73.0), Elo +73, pairs 6 / 1 / 17; all 48 games the same winner on the same turn |

The bullet is rare, so the games can't tell the switch from noise. It is
kept for the decision it fixes. Strength suite: 1403 of 1643 on both,
pin 570, no new miss.
