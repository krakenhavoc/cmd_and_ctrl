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
