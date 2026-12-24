# Manlands animated when they can't fight (#7802)

Catalog only: six lands whose row makes them a creature until end of turn
now declare #7613's `EmptyWhen: without_combat` (`Config.RefuseEmptyWhen`,
`empty_when.go`): Raging Ravine, Hive of the Eye Tyrant, Lavaclaw Reaches,
Svogthos, the Restless Tomb, The Magical City, New and The Goblin Sparring
Grounds. The heuristic then prices the animation below the pass when the
creature can neither attack nor block this turn. Before, the row kept the
flat ActivateBase and was spent as "mana sink last". There is no switch for
these six alone; `heuristic-without:RefuseEmptyWhen` turns off the whole
reader.

Found by data66 (#3615 round 11): 36 all-heuristic four-seat games on
develop `8e287ec66` (roll-up 63), lockstep, rotation, `--block-grace 0`,
`GOMAXPROCS=1`. Raging Ravine (gruul-counters) was animated 8 times in 4
games. Two of those animations attacked. The other six did nothing: the land
was tapped and played that turn (seed 7970103 turn 9, three times, the 2nd
and 3rd on a creature already; seed 7970101 turn 10), after combat (7970102
turn 7), or in an opponent's end step (7970102 turn 8).

## Replays

The eight logged windows, with the declaration added to the view: the six
that did nothing become a pass, and the two that attacked (7970102 turn 8,
7970103 turn 10) still animate.

## Games

The same deals on develop and on the branch, all-heuristic, lockstep,
rotation, `--block-grace 0`, `GOMAXPROCS=1`, turn budget 40:

| table | seeds | games | same winner on the same turn | Ravine animations, develop / branch |
|---|---|---:|---:|---|
| gruul-counters, azorius-counters, dsc-miracle-worker, mkc-deadly-disguise | 7970100–105 | 6 | 6 | 8 / 2 (both attacked) |
| mkc-deadly-disguise, gruul-counters, azorius-counters, dsc-miracle-worker | 7976000–015 | 16 | 16 | not logged |

There were 0 stalls. The 4 to 12 mana saved in a turn changed no game here
(in 7970103 turn 9 it would have paid Incubation Druid's Adapt 3 instead).
The change removes a clearly wrong decision.

## Strength

`boteval strength --seeds 8` (curated, which seats gruul-counters) against
the pin (`7f9090ce8b6f`), develop `8e287ec66` and the branch: identical.
Both are 32 / 48, 66.7% (52.5–78.3%), Elo +120, pairs 12 / 4 / 8, and every
game has the same winner on the same turn. The suite is 2362 / 2752 on both.
