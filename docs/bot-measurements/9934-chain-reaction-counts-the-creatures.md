# Chain Reaction counts the creatures (#9934, S75)

`Config.SweepCountsCreatures` (`sweep_count_creatures.go`; off =
`heuristic-without:SweepCountsCreatures`) is on in `DefaultConfig` and off in
`BaselineConfig`. The field is in `config_stack.go`, after `PriceStackSweeps`.
It came out of the data149 lane's audit: 48 all-heuristic four-seat precon
games on develop `fbb733bd6` (roll-up 144).

**What changes.** Chain Reaction deals X damage to each creature, where X is
the number of creatures on the battlefield. No `SweepCount` named that count,
so the card declared a partial destroy of creatures, an upper bound, and every
reader took half of each creature whatever the board. A new count,
`game.SweepCountCreaturesOnBattlefield` (wire `creatures_on_battlefield`),
extends #6703's `AmountCounted` seam, and Chain Reaction now declares
`Sweep{Creatures, Damage, AmountCounted: creatures_on_battlefield}`. The
heuristic reads it at the board's count in `sweepRemoves` (every stack read,
#7070's `PriceStackSweeps` among them) and in `countedSweeps` (its own cast).
With the switch off it is read as the old partial destroy.

Before the change, in seed 14910101 round 7, `otc-quick-draw` cast Abrade
("destroy target artifact") at a 5/5 Gonti token copy with its own Chain
Reaction on the stack over 13 creatures (+5.71). Conversion Apparatus (+4.80),
Panharmonicon (+4.20) and Aetherworks Marvel (+3.60), which the sweep leaves,
were also offered. `TestRemovalLeavesTheCreatureItsChainReactionKills` pins the
window, and `TestRemovalAtACreatureChainReactionLeaves` checks the other side:
on a board of two creatures the 7/7 survives, and removal at it keeps its
whole price.

**Head to head.** `boteval arena --seats heuristic,heuristic,heuristic-without:SweepCountsCreatures,heuristic-without:SweepCountsCreatures`,
then the same seeds with the seats swapped, on develop `fbb733bd6` plus this
change. Settings: lockstep, `--rotate`, 8 games per table, turn budget 40,
`--block-grace 0`, `--oracle-text`. The tables are six precon tables, each
with `otc-quick-draw` (the only precon with Chain Reaction) and three others,
seeds 14930100 + 100·t.

| games | switch on wins | share (95% CI) | deals won by one side in both seatings | stalls |
|---:|---:|---|---:|---:|
| 96 (48 deals × 2) | 46 | 47.9% (38.2–57.8) | 2 of 48 (on 0, off 2) | 0 |

42 of the 48 deals ended with the same winner on the same turn in both seatings. In
the two deals the old read won both ways (14930205 and 14930403), the change
cast Chain Reaction at its full price where the old read did something else:
+22.07 against +7.71 over 18 creatures, two of them its own, and +27.77
against +11.01 over 16, two of them its own. Both wipes killed every creature on
the board. Those games were then decided rounds later.

**Against the pin.** `boteval strength --tables curated --seeds 4` (pin
`7f9090ce8b6f`): develop `fbb733bd6` and the branch play the same 24 games,
14 of 24 (58.3%, 38.8–75.5), Elo +58 (−79 to +196), pairs 2 / 0 / 10 split,
0 stalls. The curated decks hold no Chain Reaction. The suite is 2805 of 2994
on both, with 0 new misses.

**Kept** because it replaces a wrong reading of the card, an upper bound the
catalog had to declare for lack of a count, with the count itself, and the
games show no harm.
