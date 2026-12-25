# A grown commander's counters don't come back (#8195, S75)

`Config.CommanderCapCounters` (`commander_cap_counters.go`, one call in
`removal_threat.go`'s `threatRemovalValue`; off =
`heuristic-without:CommanderCapCounters`). It was found by bot116's
commander-damage audit: 64 all-heuristic four-seat precon games on develop
`7a1829317` (roll-up 88), seeds 11600000–015 + 100·t, `--rotate --lockstep
--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, decision log `all`. The decks
came from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened.

## The window

Seed 11600315, round 10, heads-up. otc-most-wanted was at 41 life with
Terminate, facing dsc-endless-punishment's Valgavoth, a 4/4 flier grown to
12/12 by eight +1/+1 counters. Two of his hits are 24 commander damage.

| | develop | branch |
|---|---|---|
| Terminate at Valgavoth | 6.72 | 20.64 |
| Terminate at Demon of Fate's Design | 13.07 | 13.07 |
| the cast | the Demon | Valgavoth |

Replayed alone with its rotation's deck order, the branch takes Valgavoth and
lasts two more rounds, though dsc-endless-punishment still wins (turn 13
instead of 11).

## Head to head

Two `heuristic` seats against two `heuristic-without:CommanderCapCounters`,
both seatings of each deal, `--rotate --lockstep --block-grace 0`, turn
budget 40, `GOMAXPROCS=1`, develop `7a1829317`, seeds 11650000–015 + 100·t:

| table | games | switch on won | Wilson 95% | same policy won both seatings (on / off / split) |
|---|---:|---:|---|---|
| boros-voltron, otc-most-wanted, lcc-blood-rites, dsc-endless-punishment | 32 | 17 | 36.4–69.1% | 2 / 1 / 13 |
| otc-most-wanted, mkc-deep-clue-sea, dsc-endless-punishment, lcc-blood-rites | 32 | 16 | 33.6–66.4% | 1 / 1 / 14 |
| boros-voltron, mkc-revenant-recon, otc-quick-draw, mono-green-stompy | 32 | 17 | 36.4–69.1% | 1 / 0 / 15 |
| total | 96 | 50 (52.1%) | 42.2–61.8% | 4 / 2 / 42 |

36 of the 48 deals had the same winner on the same turn in both seatings, with
0 stalls.

## Strength

`boteval strength --seeds 4` against the pin (`7f9090ce8b6f`), develop
`7a1829317` against the branch: identical game for game. Both are 16 / 24,
66.7% (46.7–82.0%), Elo +120, pairs 6 (5/1) / 6 split, 0 stalls. The suite is
2630 / 2848 on both, with 0 new misses.

A first version also added the counters inside the bot's own "any target"
prompt. It lost `judged-d8b11db9-1077-s3`, where Pyrogoyf's 6 damage went at a
5/9 Ms. Bumbleflower it does not kill. Every own target prompt is now left to
`CommanderPickByRecast`.

Verdict: kept. It is within noise in games and removes a clearly wrong
removal pick.
