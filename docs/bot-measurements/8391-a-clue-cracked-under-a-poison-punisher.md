# A Clue cracked under a poison punisher (#8391, S75)

This measures `Config.SacrificePoisonWithoutCost` (`sacrifice_punisher_nocost.go`).
With the switch off, the seat is `heuristic-without:SacrificePoisonWithoutCost`.
A move with no `legal.MoveCost`, such as a Clue's crack, is charged the poison an
opponent's per-sacrifice punisher gives, and refused at the tenth counter
([entry](../bot/8391-a-clue-cracked-under-a-poison-punisher.md)).

## The issue's window

data102's seed 10210303, round 8, seq 1859, in
`heuristic/testdata/data102-clue-at-eight-poison.json.gz`. `mkc-deep-clue-sea` is at
8 poison under `blc-animated-army`'s Bloodroot Apothecary.

| | with the switch off | with it on |
|---|---|---|
| decision | cracks a Clue (+1.20), as logged, and loses to the tenth counter | doesn't crack it |
| the Clue at 0 poison | +1.20 | below +1.20, and not refused |
| no Apothecary on the board | cracks the Clue | cracks the Clue |

## Games

All-heuristic four-seat tables, with two seats on and two off. `--rotate --lockstep
--block-grace 0 --turn-budget 40 --oracle-text` and `GOMAXPROCS=1`, on develop
`42e0a17a4` (roll-up 103), using the flattened `work/s82-cards` dump. Each deal is
played twice with the policies swapped. The rule was set before the first game: drop
the switch if a changed decision is a clear mistake, or if the on side's interval
lies wholly below 50%.

| table | seeds | games | on side wins | Wilson 95% |
|---|---|---:|---:|---|
| `blc-animated-army, mkc-deep-clue-sea, otc-desert-bloom, dsc-jump-scare` | 8391000–015 | 32 | 16 | 33.6–66.4% |
| `blc-animated-army, mkc-deep-clue-sea, blc-squirreled-away, lcc-blood-rites` | 8391100–115 | 32 | 16 | 33.6–66.4% |
| **both** | | **64** | **32 (50.0%)** | **38.1–61.9%** |

All 32 deals were split: the same deck won in both seatings. 31 of 32 were the same
game (the same winning deck on the same turn). 0 stalls. The other, 8391107, was
replayed with decision logs against an all-off table. It changed at the switch's
own decision: in round 10 `mkc-deep-clue-sea`, at 4 poison under the Apothecary,
priced its Clue at −0.08 instead of +1.20 and passed. `lcc-blood-rites` won both
times, on turn 13 instead of 12.

## Strength

`boteval strength --seeds 4` against the pin `7f9090ce8b6f`: develop `42e0a17a4` and
the branch were **identical game by game** (24 of 24), 15 / 24, 62.5% (42.7–78.8%),
Elo +89, pairs 5 (4 / 1) and 7 split. The suite is 2689 / 2894 on both, with 0 new
misses.

## What the games cannot show

The window needs an opponent's Bloodroot Apothecary and a Clue in play
on the same board, which is rare. The head-to-head games reached it in one deal of
32. The change is kept because it removes a clear mistake, the crack that gives the
tenth poison counter, and changes nothing else that was measured.
