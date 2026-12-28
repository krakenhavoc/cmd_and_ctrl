# #9672: Teferi, Master of Time takes its two extra turns

The catalog row, not a switch: Teferi, Master of Time's −10 declares
`ExtraTurns: 2` (`cards/effects/cards/sy/teferi_master_of_time.go`), so
`Weights.Turn` prices it (ADR 0188 Decision 10). judged119, develop `50506e476`
and the branch, 2026-12-28 UTC.

All runs: `boteval arena --oracle-text`, all heuristic, lockstep, rotation,
`--block-grace 0`, turn budget 40, the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, decision logs on.

| measure | develop | branch |
|---|---|---|
| judged119's game, seed 11910123 (`scratch-battles-mardu, selesnya-tokens, blc-squirreled-away, atraxa-superfriends`) | Teferi at 17, 18 and 21 loyalty in rounds 14–17, the −10 priced −2.1 to −3.3 and never taken | — |
| `atraxa-superfriends, esper-control, blc-family-matters, selesnya-tokens`, seeds 11910200–207 | Teferi reached 10 in 1 game (11910206) and climbed to 20 by round 11, the −10 priced −1.7 to −3.1, never taken | the −10 taken at 11 loyalty in round 8 (+3.97, in an opponent's upkeep): two extra turns |
| `esper-control, atraxa-superfriends, blc-peace-offering, orzhov-aristocrats`, seeds 11910300–307 | Teferi never reached 10 | the same |
| winners, the 16 games | — | 15 of 16 the same deck (11910306: orzhov-aristocrats on develop, esper-control on the branch) |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` (curated) | 14 of 24, Elo +58 | **the same 24 games**: 14 of 24 (58.3%, 38.8–75.5%), Elo +58 |
| strength suite | 2787 / 2975, 0 new misses | 2787 / 2975, 0 new misses |

The games can't show a strength change: Teferi reaches 10 loyalty in about one
game in sixteen at these tables. The row is kept because it removes a clearly
wrong decision: an ultimate that takes two turns, priced as −10 loyalty for
nothing. `TestTeferiMasterOfTimeUltimateDeclaresTwoTurns` pins the row, and
`TestTeferiTakesItsTwoExtraTurns` pins the pick at 17 loyalty.
