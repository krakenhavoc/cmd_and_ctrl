# A race's leftover attacker kills an undefended planeswalker (#8017, S75)

`Config.RaceSpareKillsWalker` (`race_walker_extra.go`, one call at the
top of `raceAttack`'s after-the-swing path in `race.go`). It is off in
`heuristic-without:RaceSpareKillsWalker` and in `BaselineConfig()`. The
branch is `feat/bot-r11-judged67-1` on develop `9f717eed6` (roll-up 74).
The games use the `work/s82-cards` dump, with its 35 `reversible_card`
printings flattened.

**The window.** `judged-ffddfdd9-1496-s2` (judged67, seed 6767101, T1,
round 7). The switch is on in today's heuristic and the position passes;
with it off the bot passes. `TestRaceLeftoverKillsAnUndefendedWalker`
pins that, and pins that nothing changes without
`Config.RaceSpendsSpareReserve`.

**Head to head.** Two seats with the switch against two without, in both
seatings (`on,off,on,off` and `off,on,off,on`). Each game is rotated and
played lockstep, with `--block-grace 0`, turn budget 40 and
`GOMAXPROCS=1`, 16 seeds per seating. The two lineups are judged67's T1
(seeds 6767600–615) and T2 (6767700–715), both with planeswalkers. Result:

| table | games | on wins | share | Wilson 95% |
|---|---:|---:|---:|---|
| T1 | 32 | 16 | 50.0% | 33.6–66.4% |
| T2 | 32 | 16 | 50.0% | 33.6–66.4% |
| all | 64 | 32 | 50.0% | 38.1–61.9% |

All 64 games were move for move the same in both seatings: the switch
never fired. So 0 deals were won by the same policy in both seatings,
and every win came from the chair.

**Where it fires.** judged67's own 16 deals on T1 and T2 (seeds
6767100–107 and 6767200–207) were replayed with all four seats on, then
all four off. It fired once, in game 6767101 at the judged window: "the
race's swing is declared and the reserve is spare; attack planeswalker:
kills Ugin, the Ineffable, undefended (+3.38)". That game played out
differently, and the same deck won. The other 15 games were identical.

**Strength** (`boteval strength --seeds 4`, curated, against the pin):

| | games | suite | pin on the suite |
|---|---|---|---|
| develop `9f717eed6` | 16 / 24 (66.7%, 46.7–82.0%), Elo +120, pairs 5 / 1 / 6 split, 0 stalls | 2561 / 2783 | 840 |
| branch | the same 24 games, same winners and turns | 2566 / 2788 | 843 |

The five new judged positions pass, and no other position changes.

**Verdict.** The switch is kept because it removes a clearly wrong
decision with no regression. It is rare: once in 80 games, and that game
had the same winner. It can't be measured as a win rate.
