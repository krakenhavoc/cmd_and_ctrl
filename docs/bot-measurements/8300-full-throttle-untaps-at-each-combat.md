# Full Throttle's combats are priced by their attacks (#8300)

`Config.PriceEachCombatUntaps` against `heuristic-without:PriceEachCombatUntaps`,
bot145, develop `f517d34bb` (roll-up 102) plus the branch, 2026-12-26 UTC.

Full Throttle ("After this main phase, there are two additional combat phases. At
the beginning of each combat this turn, untap all creatures that attacked this
turn.") declared nothing, so it sat at the sorcery proxy whatever the board. It now
declares `ExtraCombat: 2` with a new additive `extra_combat_attackers` value,
`each_combat`, and `extra_combat_cast.go`'s `extraCombatValue` prices it through
#8287's attack pricing. Every creature the bot can attack with counts if it is
untapped or attacked this turn, since each combat untaps the attackers. Each one
gets two attacks more. Before combat the turn's own combat follows the two added
ones, so `LethalBonus` counts three swings unless the turn's own swing already
kills.

`boteval strength --no-suite --current heuristic --baseline
heuristic-without:PriceEachCombatUntaps --seeds 4 --seed 14520000 --tables
curated`: two chairs of each, every deal in both seatings, lockstep, rotation,
with the `work/s82-cards` dump and its 35 `reversible_card` printings flattened.

| tables | games | switch on wins | Wilson 95% | deals won by the same side in both seatings (on / off) | split |
|---|---:|---:|---|---|---:|
| curated | 24 | 12, 50.0% | 31.4–68.6 | 0 / 0 | 12 |

0 stalls, 0 draws. Every deal split: no arena deck plays Full Throttle.
`extra_combat_each_test.go`'s positions are the evidence. Before combat, three
4/4s swing three times for 36 at a seat on 30, so Full Throttle is cast over a
vanilla 4/4, and with the switch off the 4/4 is cast. After the three attacked,
the added combats untap them for 24 at a seat on 24, so it is cast there too.
With the creatures tapped but not attackers, it untaps nobody and is not cast.

`boteval strength --seeds 4` against the pin `7f9090ce8b6f`: 15 / 24, 62.5%
(42.7–78.8), Elo +89, pairs 4 / 1, 7 split, identical to develop game for game
(24 of 24). The suite is 2688 / 2893 on both, with 0 new misses.
