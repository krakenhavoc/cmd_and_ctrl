# Thirteen prices from the judged misses (#7652, #7653, #7654, #7655, #7656, S75)

Five issues took 25 judged misses between them. The fixes were measured
together, as one change of thirteen switches, all on in `DefaultConfig()` and
off in `BaselineConfig()`. What each does is in [`../bot.md`](../bot.md).

| issue | switches | its positions now passing |
|---|---|---|
| #7652 loyalty abilities | `CreditLandLoot`, `LandLootBeforeDrop`, `PriceLandingSacrifice` | 1 of 5 |
| #7653 creature casts | `PriceEnterEdicts`, `PriceCountedBodies`, `PriceOffspring`, `ExtraBodiesBlock`, `PriceAttackDoubling` | 5 of 5 |
| #7654 noncreature casts and order | `PlanCastPayoffsFirst`, `DrawForLandFirst` | 2 of 6 |
| #7655 effects on everyone | none; Chandra's Ignition declares its sweep | 0 of 4 |
| #7656 triggers and rows | `CommanderLosesCounters`, `DeclinePutForSpareDrop`, `TokenRowsPayLife` | 3 of 5 |

Head to head against `heuristic-without:` all thirteen joined with `+`, on
`abc13dc09` (this branch with develop `064990c03`), seeds 1000–1023, both
seatings, lockstep, rotation, turn budget 60, Wilson 95% intervals. No game
stalled.

| run | games | result |
|---|---:|---|
| blc-animated-army, blc-family-matters, blc-peace-offering, blc-squirreled-away | 48 | 23 / 25 |
| lcc-blood-rites, lcc-explorers-of-the-deep, lcc-ahoy-mateys, lcc-veloci-ramp-tor | 48 | 24 / 24 |
| mkc-blame-game, mkc-deep-clue-sea, mkc-revenant-recon, mkc-deadly-disguise | 48 | 24 / 24 |
| otc-most-wanted, otc-desert-bloom, otc-grand-larceny, otc-quick-draw | 48 | 24 / 24 |
| dsc-endless-punishment, dsc-miracle-worker, dsc-death-toll, dsc-jump-scare | 48 | 24 / 24 |
| m3c-tricky-terrain, m3c-graveyard-overdrive, m3c-eldrazi-incursion, m3c-creative-energy | 48 | 24 / 24 |
| **precon tables** | 288 | **143 / 145, 49.7% (43.9–55.4); pairs 2 / 3 / 139 split** |
| mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats | 48 | 28 / 20 |
| mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons | 48 | 25 / 23 |
| mono-blue-artifacts, izzet-spellslinger, orzhov-aristocrats, gruul-counters | 48 | 26 / 22 |
| **curated tables** | 144 | **79 / 65, 54.9% (46.7–62.8); pairs 9 / 2 / 61 split** |

Strength suite, with develop `ff31426c5` merged in: 2188 of 2639 before, 2203
after, no new miss. Four of the fifteen are outside the five issues:
`judged-63060be7-1513-s3`, `judged-17abae7f-2057-s0`,
`judged-54012eb0-1554-s2` and `judged-8e917e32-1261-s3`.

Neither run shows a difference: both intervals hold 50%. The change is kept
because it fixes the judged positions with no new miss and no measurable loss.

What the games cannot show:

- **Which switch did what.** The thirteen ran together, so one that helps could
  hide one that hurts. None was measured alone.
- **A small loss.** The precon interval reaches down to 43.9%.
- **Much about the precons.** 139 of the 144 pairs split, so the switches
  rarely changed who won there.
- **`ExtraBodiesBlock`'s cap of 3.00**, and `DrawForLandFirst`'s assumed share
  of lands in the library. Both are judgment, not fitted values.
- **The merge of develop after `abc13dc09`.** #7570, #7679 and #7680 came in
  after the games. Only the suite and the unit tests cover the two together.
