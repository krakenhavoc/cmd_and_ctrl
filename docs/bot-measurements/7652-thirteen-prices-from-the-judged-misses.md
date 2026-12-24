# Thirteen prices from the judged misses (#7652, #7653, #7654, #7655, #7656, S75)

Five issues took 25 judged misses between them. The fixes were measured
together, as one change of thirteen switches, all on in `DefaultConfig()` and
off in `BaselineConfig()`. Twelve are kept; what each does is in
[`../bot.md`](../bot.md). The thirteenth, `CommanderLosesCounters`, counted the
+1/+1 counters an opposing commander loses when the bot's own trigger removes
it. It was dropped after the games: `CommanderPickByRecast` (#6719), which
reached develop first, counts them in the same prompt and passes
`judged-856e1482-1591-s3` alone.

| issue | switches | its positions now passing |
|---|---|---|
| #7652 loyalty abilities | `CreditLandLoot`, `LandLootBeforeDrop`, `PriceLandingSacrifice` | 1 of 5 |
| #7653 creature casts | `PriceEnterEdicts`, `PriceCountedBodies`, `PriceOffspring`, `ExtraBodiesBlock`, `PriceAttackDoubling` | 5 of 5 |
| #7654 noncreature casts and order | `PlanCastPayoffsFirst`, `DrawForLandFirst` | 2 of 6 |
| #7655 effects on everyone | none; Chandra's Ignition declares its sweep | 0 of 4 |
| #7656 triggers and rows | `DeclinePutForSpareDrop`, `TokenRowsPayLife` | 2 of 5 |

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

Strength suite, develop `25f343ed5` against this branch merged with it: 2370 of
2754 before, 2383 after, no new miss. Three of the
thirteen are outside the five issues: `judged-63060be7-1513-s3`,
`judged-17abae7f-2057-s0` and `judged-54012eb0-1554-s2`.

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
- **The branch as merged.** The games ran with `CommanderLosesCounters`, with
  this branch's own `PlanCastPayoffsFirst` (now #7622's, plus the payment
  retry in `plan_payoff_payment.go`), and without the develop commits after
  `064990c03`, several of which change the bot. Only the suite and the unit
  tests cover the final combination.
