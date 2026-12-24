# A sacrifice pick reads the payoff its trigger declares (#7804)

From bot57's audit of sacrifice choices and card-draw engines (round 11).

**What changed.** `SacrificePayoff` gains `DrawsAtPower` and `MillsAtPower`
(`draws_at_power`, `mills_at_power`), declared on Altar of the Wretched's
enters row. With `Config.SacrificePickReadsPayoff`
(`sacrifice_power_payoff.go`), each answer of a `sacrifice_choice` that the
bot's own triggered row asks adds that row's declared payoff for the
creature named. A power draw counts the cards kept under the library clock,
and a loss when the draw and its mill would empty the library.

**The audit.** 16 all-heuristic four-seat precon games on main `9548a674c`
(develop at roll-up 62), lockstep, rotated, `--block-grace 0`, decision log
`all`. The tables were `mkc-deep-clue-sea, dsc-death-toll, blc-squirreled-away,
otc-grand-larceny` (seeds 795700100–107) and `lcc-ahoy-mateys, lcc-blood-rites,
blc-peace-offering, otc-quick-draw` (seeds 795700200–207). The Altar's pick had
more than one option twice. In seed 795700204, turn 12, the empty-handed Blood Rites seat gave
up its 0-power Francisco and drew nothing, beside three 2-power creatures.

**Head to head** against `heuristic-without:SacrificePickReadsPayoff`
(`boteval strength --seeds 16 --seed 7957100 --no-suite`, on develop `8e287ec66`):

| table | games | current | share | 95% CI |
|---|---:|---:|---:|---|
| lcc-ahoy-mateys, lcc-blood-rites, blc-peace-offering, otc-quick-draw | 32 | 16 | 50.0% | 33.6–66.4% |
| lcc-blood-rites, dsc-death-toll, mkc-revenant-recon, m3c-graveyard-overdrive | 32 | 16 | 50.0% | 33.6–66.4% |
| **all** | 64 | 32 | 50.0% | 38.1–61.9% |

All 32 deal pairs were split, so no deal's winner moved. The Altar is one card
in one deck, and the fix removes a clearly wrong pick rather than winning
games.

**Against the pin** (`boteval strength --seeds 8`, curated): 32 / 48, 66.7%
(52.5–78.3%), Elo +120, pairs 12 / 4 / 8. All 48 games have the same winner on
the same turn as develop `8e287ec66`. The suite is 2364 / 2754 on develop
`e243a22fb` (roll-up 64) with no new miss.

Decks come from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened.
