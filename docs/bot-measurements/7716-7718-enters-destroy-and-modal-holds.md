# An enters trigger that destroys an artifact or enchantment, and a modal instant fired at players (#7716, #7718, S75)

Two switches, both on in `DefaultConfig()` and off in `BaselineConfig()`.

**`judged-5707d650-1445-s3` (#7716): passes with the declaration.** With
7 lands the bot cast Secret Arcade (+2.80) over Loran of the Third Path
(+2.45), whose enters trigger would destroy heuristic2's Arcane
Bombardment. `Config.PriceEnterDestroys` (`enter_destroy.go`) prices a
declared `enters_destroys` trigger as a removal pick on the best opposing
permanent of its types. The position was frozen before the declaration,
so it stays a known miss; with `enters_destroys: "artifact,enchantment"`
stamped on its Loran, as a live view now carries it, the bot casts Loran,
and with the switch off it does not (`TestLoranDestroysTheBombardment`).
35 catalog cards declare it; `TestEntersDestroysMatchesThePrintedCard`
holds each to the printed text both ways.

**`judged-a260daac-447-s3` (#7718): now passes.** On turn 3 the bot cast
Kolaghan's Command for a discard and 2 damage to a player (+0.93), with
nothing else to spend the mana on. `Config.HoldModalInstants`
(`modal_hold.go`) passes instead when such a modal instant, whose every
target is a player, is the line's only cast in the bot's own main phase.
`TestKolaghansCommandWaits` fails with the switch off;
`TestModalInstantAtACreatureIsCast` keeps a pick at a creature cast.

Card dump with its 35 `reversible_card` printings flattened, lockstep,
rotation, turn budget 60, Wilson 95% intervals. The head to head is two
chairs with both switches against two without
(`heuristic-without:PriceEnterDestroys+HoldModalInstants`), each deal in
both seatings, on precon tables holding Loran, Foundation Breaker and
Kolaghan's Command.

| run | seeds | games | result |
|---|---|---:|---|
| m3c-graveyard-overdrive, dsc-miracle-worker, mkc-deep-clue-sea, blc-animated-army | 7716000–7716009 | 20 | 10 / 20, 50.0% (29.9–70.1) |
| m3c-creative-energy, m3c-graveyard-overdrive, dsc-miracle-worker, m3c-tricky-terrain | 7716000–7716009 | 20 | 9 / 20, 45.0% (25.8–65.8) |
| both tables | | 40 | 19 / 40, 47.5% (32.9–62.5), Elo −17; pairs 0 / 1 / 19 split |
| `boteval strength --seeds 8` against the pin | 1000–1007 | 48 | 32 / 48, 66.7% (52.5–78.3), Elo +120; pairs 11 / 3 / 10, the same as develop `49d9f4dbb` |

Strength suite: 2255 of 2692, one known miss fewer than develop
`49d9f4dbb` (2254), no new miss; the pin passes 805.

What the games can't show: 40 games detect only a large change, so this
is no evidence of a gain, and a small loss is not ruled out. 19 of 20
deals split between the seatings. The two switches were measured
together. The change is kept for the two positions above.
