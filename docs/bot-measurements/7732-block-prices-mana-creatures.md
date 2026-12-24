# A blocker's mana is part of what a block loses (#7732, S75)

**Change.** `Config.BlockPricesManaCreatures` (`block_mana_creature.go`).
`blockerLoss` priced a blocker by its body and rows; a mana ability is
neither, so at 40 life the bot chumped a 5/9 Salt Road Patrol with Gyre
Engineer (0/1, {T}: add {G}{U}) at +0.15: 0.60 for 5 life against 0.45
for the creature (`judged-051f7e10-2480-s1`). A lost blocker now also
costs its repeatable mana: `killedManaValue` (#6763's price for an
opposing mana creature's kill) while the bot needs the mana, and
`SpareManaSourceCost` once its other sources cover what its hand and
commander want (`manaIsSpare`, split out of `spareManaSource`). Off:
`heuristic-without:BlockPricesManaCreatures` and `BaselineConfig`.

The spare price is there because the full one regressed
`blocks1-keep-windgrace-s0`: at 9 life Elvish Mystic beside eight lands
should chump Morska to keep Lord Windgrace off 2, and at 1.45 + 1.00 it
stopped.

All runs: four seats, lockstep, rotated, both seatings of every deal,
turn budget 60, `GOMAXPROCS=4`, decks from the `work/s82-cards` dump with
its 35 `reversible_card` printings flattened. Wilson 95% intervals over
decided games. The head to heads ran on develop `49d9f4dbb`; the branch was then rebased on `d48e9d78a` (#7683, which moved `blockLossValue`'s credit to `sweptDeathCredit`), and the pin run and the suite are on that base.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:BlockPricesManaCreatures`, curated tables | 7732000–7732007 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| head to head, the six precon tables | 7732100–7732103 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| `boteval strength --seeds 8` against the pin (curated), develop `d48e9d78a` with both #7732/#7723 switches off vs the branch | 1000–1007 | 48 | both 32 / 48, 66.7% (52.5–78.3), Elo +120, pairs 11 / 3 / 10; all 48 games the same winner, one (seed 1006, table 2, unswapped) won on turn 10 instead of 12 |

**Strength suite:** 2267 / 2692 on the branch against develop `d48e9d78a`'s 2265 (pin 805): `judged-051f7e10-2480-s1` and `judged-c4dd01c6-1379-s0` (#7723, the same branch) leave known-misses, no new miss.

**Tests.** `block_mana_creature_internal_test.go`: the window passes and
fails with the switch off; at 5 life with only the Engineer and "No
blocks" offered, it still chumps (the guard for a chump the life needs);
beside sixteen other sources and an empty hand the mana costs the spare
price, and a creature with no mana ability costs nothing more.

**Kept** because it removes a clearly wrong block with no regression in
the games or the suite. Every deal split the same way in both seatings,
so the switch did not change a winner: a mana creature chumped at a
comfortable total is rare on these tables.
