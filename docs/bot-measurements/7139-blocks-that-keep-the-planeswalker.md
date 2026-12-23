# Blocks that keep the planeswalker (#7139, S75)

**Windows.** `judged-ff83211e-1056-s1` and `judged-e9b379f8-716-s2` are
judged24's frozen views. blocks1's own two, t12w05 (seed 142206) and
t01w10 (seed 141105), were never captured and their lineups were not kept,
so `blocks1-keep-windgrace-s0` and `blocks1-keep-sorin-s0` are rebuilt by
hand from the issue's table. The Windgrace board already passed before
this change, on `BlockSavesWalkers`: nothing here shows what made the real
one fail. The other three fail with `Config.BlockKeepsWalkerAlive` off
(`TestBlocks7139Positions`). The rule is in
[bot.md](../bot.md#a-block-keeps-the-planeswalker-alive-7139-s75).

Measured 2026-12-22 on develop `a6a5d431e` plus the change, the precon
tables, lockstep, both seatings:

| run | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-walkershareonly` | 271390–271391 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0 | 0 / 0, 12 split |
| strength suite | | 1,453 positions | 1,252 (develop 1,248 of 1,449), no new miss | |

Every deal split, so 24 games say only that nothing broke. The change is
kept for the wrong decisions it removes.
