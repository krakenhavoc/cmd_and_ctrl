# A mana reserve leaves a held card payable (#9978, #10000, S75)

`Config.ReserveKeepsHeldCard` (`keep_mana_held_spare.go`, hooked from `sparePick`; off =
`heuristic-without:ReserveKeepsHeldCard`) is on in `DefaultConfig` and off in
`BaselineConfig`. Measured on develop `02bf55c8a` (roll-up 166) plus this change, bot330.

**Unit tests.** `TestTheReserveLeavesAHeldSorceryPayable10000` (Kamber's board) and
`TestTheReserveLeavesAHeldInstantPayable9978` (the Killer Service and Infernal Grasp
boards) fail with the switch off. Each also has a guard: with nothing else held, the
reserve is unchanged. The #8120 and #8513 tests now turn this switch off in their own
"switch off" guards, because it fixes those boards by itself. On Elspeth's board (#8513)
the Swords reserve becomes Reflecting Pool, which pays Swords or the Offer.

**Head to head.** `boteval strength --tables precon --seeds 8 --current heuristic
--baseline heuristic-without:ReserveKeepsHeldCard`: lockstep, rotation, turn budget 60,
each deal in both seatings, 0 stalls.

| tables | games | switch on wins | share (95% CI) | Elo | deals won by one side in both seatings |
|---|---:|---:|---|---|---:|
| precon, 6 tables, seeds 1000–1007 | 96 | 48 | 50.0% (40.2–59.8) | +0 | 2 of 48 (on 1: otc seed 1005; off 1: dsc seed 1005) |

**Against the pin.** `boteval strength --no-games` against pin `7f9090ce8b6f`: the suite is
2830 of 3017, with 0 new misses in any area. A first version also broke ties between
picks that each paid a held card by colours. That version missed
`tap-reserve-26fa5367-1044-s0` (it kept Path of Ancestry over a blue dual for
Counterspell), so the colour tie-break now applies only when no pick pays a held card.

**Kept** because it removes the clearly wrong reserves in #9978 and #10000 and nothing
regresses.

## Re-measured on develop `66850eb96` (roll-up 194), bot385

Roll-up 171 returned the first version because tap117-1's
`TestTheDecisionLogKeepsTheLocksOfARepaidCast` lost its premise: with the switch on, the
mana keep already locks sources that pay Wayta, so `planKeepPrices` re-pays nothing. That
test is about the decision log, so it now runs with `ReserveKeepsHeldCard` off, where the
Sunwing is still re-paid.

`boteval strength --current heuristic --baseline heuristic-without:ReserveKeepsHeldCard`,
lockstep, rotation, turn budget 40, each deal in both seatings, 0 stalls:

| tables | games | switch on wins | share (95% CI) | Elo | deals won by one side in both seatings |
|---|---:|---:|---|---|---:|
| curated, seeds 38540000–007 | 48 | 24 of 46 decided | 52.2% (38.1–65.9) | +15 | 1 of 24 (on 1), 1 with a draw |
| precon, seeds 38550000–003 | 48 | 24 of 47 decided | 51.1% (37.2–64.7) | +7 | 0 of 24, 1 with a draw |

Against the pin (`--seeds 4 --seed 38530000`, curated): 15 of 24, 62.5% (42.7–78.8%),
Elo +89, the same as develop on those deals. Suite: 2884 of 3071, 0 new misses, the same
as develop.

Rebased on develop `a082b75b1` (roll-up 196), where `keep_mana_alt.go`'s `sparePickAlt`
now passes the held card's id to `sparePick`. Against the pin, on the same deals: 14 of
24, 58.3% (38.8–75.5%), Elo +58, the same as develop on `a082b75b1`. All 24 games have
the same winners; two end on a different turn. Suite: 2891 of 3077, 0 new misses. Head to
head, curated, seeds 38560000–003: 12 of 24, 50.0% (31.4–68.6%), every pair split.
