# A token's death that pays more than the token (#7723, S75)

**Change.** `Config.BlockDeathSurplus` (`block_death_surplus.go`).
`blockLossValue` charged each lost blocker `max(blockerLoss -
ownDeathCredit, 0)`, so a death payoff could make a death free but the
surplus was dropped. Under the bot's own Butcher of Malakir, at 34 life,
a 1/1 Vampire token would not chump a 7/6 Sakashima
(`judged-c4dd01c6-1379-s0`, "No blocks" at −0.61): 7 life at 34 was worth
less than the counter Elenda gets for the death (`deathGrowthCost`,
1.45), and the two edicts (credit 13.25) counted only up to the token's
0.87. With the switch on, a creature token that is not a commander is
charged its loss less the credit even below zero, once, as one of the
deaths the block adds. A card and a commander keep the floor (Yuriko and
Ingenious Infiltrator on the same board), and a token dearer than its
payoff is still charged the rest. Off:
`heuristic-without:BlockDeathSurplus` and `BaselineConfig`.

`blocks3-dictate-gang-s0` (six Spirits and a Faerie Rogue on Valgavoth
under Dictate of Erebos and Teysa) still passes. The surplus builds the
same gang on its own, so `TestFreeDeathsGangUpOnTheCommander` and
`TestBlocks7141Positions` now turn both `BlockFreeGangKills` and this
switch off for their "switch off" half.

All runs: four seats, lockstep, rotated, both seatings of every deal,
turn budget 60, `GOMAXPROCS=4`, decks from the `work/s82-cards` dump with
its 35 `reversible_card` printings flattened. Wilson 95% intervals over
decided games. The head to heads ran on develop `49d9f4dbb`; the branch was then rebased on `d48e9d78a` (#7683, which moved `blockLossValue`'s credit to `sweptDeathCredit`), and the pin run and the suite are on that base.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:BlockDeathSurplus`, curated tables (two aristocrats decks among them) | 7723000–7723007 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| head to head, the six precon tables | 7723100–7723103 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| `boteval strength --seeds 8` against the pin (curated), develop `d48e9d78a` with both #7732/#7723 switches off vs the branch | 1000–1007 | 48 | both 32 / 48, 66.7% (52.5–78.3), Elo +120, pairs 11 / 3 / 10; all 48 games the same winner, one (seed 1006, table 2, unswapped) won on turn 10 instead of 12 |

**Strength suite:** 2267 / 2692 on the branch against develop `d48e9d78a`'s 2265 (pin 805): `judged-c4dd01c6-1379-s0` and `judged-051f7e10-2480-s1` (#7732, the same branch) leave known-misses, no new miss; `blocks3-dictate-gang-s0` still passes.

**Tests.** `block_death_surplus_internal_test.go`: the window chumps and
says "No blocks" with the switch off; on the same board the Vampire nets
the surplus, Yuriko (commander) and Ingenious Infiltrator (a card) net 0,
and a token worth 3 more than its payoff nets 3.

**Kept** because it removes a clearly wrong pass with no regression in the
games or the suite. Every deal split the same way in both seatings: the
games cannot show an effect.
