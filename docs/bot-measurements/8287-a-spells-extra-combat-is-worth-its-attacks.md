# A spell's extra combat is worth its attacks (#8287)

`Config.PriceExtraCombatCasts` against `heuristic-without:PriceExtraCombatCasts`,
bot131, develop `7ee3a663d` plus the branch, 2026-12-25 UTC. `boteval strength
--no-suite --current heuristic --baseline heuristic-without:PriceExtraCombatCasts
--seeds 4 --seed 13120000 --turn-budget 40`: two chairs of each, every deal
played in both seatings, lockstep, rotation, with the `work/s82-cards` dump and its
35 `reversible_card` printings flattened. `--tables precon` stopped at the otc
table on #8261/#8271 (Heaven // Earth), so the blc, lcc and mkc tables ran there and
the curated tables ran as `--tables curated`.

| tables | games | switch on wins | Wilson 95% | deals won by the same side in both seatings (on / off) | split |
|---|---:|---:|---|---|---:|
| blc, lcc, mkc | 24 | 12 | 31.4–68.6 | 0 / 0 | 12 |
| curated | 24 | 12 | 31.4–68.6 | 0 / 0 | 12 |
| **all** | 48 | 24, 50.0% | 36.4–63.6 | 0 / 0 | 24 |

0 stalls, 0 draws. Every deal split, so the switch changed no outcome. No arena
deck plays Overpowering Attack, Resurgence, Fury of the Horde, Own the Day or
Waves of Aggression, so `extra_combat_cast_test.go`'s positions are the
evidence: Resurgence for the kill before combat, and Overpowering Attack held
before combat and cast for the kill after it.

`boteval strength --seeds 4` against the pin `7f9090ce8b6f`, on develop
`f7b774095` (after roll-up 94 and #8296) plus the branch: 15 / 24, 62.5%
(42.7–78.8), Elo +89, identical to develop game for game. The suite is 2665 /
2870, as develop, with 0 new misses. The head to head above ran on `7ee3a663d`;
the branch rebased onto `f7b774095` without a conflict.
