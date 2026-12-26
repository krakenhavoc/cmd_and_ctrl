# #7943: spreading attacks away from a seat hit hard this round

**What changed.** `Config.SpreadAttacks` (`attack_spread.go`, entry
[`../bot/7943-spreading-attacks-across-the-table.md`](../bot/7943-spreading-attacks-across-the-table.md))
prices ordinary damage and the focus bonus lower at a seat that lost more life
this round, since the bot's own last turn, than the other opponents' average
(`SpreadWeight` 0.10 a point, floor 0.25). Past `SpreadHardHit` (3) of excess the
seat is no open door for the open-seat rules, attrition tries it last, a race there
is weighed a turn slower, and with `SpreadSkipsPlans` no new race or attrition line
starts there. Kills this turn are untouched. The engine sends the life each seat
lost since each player's last turn as `PlayerView.life_lost_since_turn_of`. This is
the owner's decision of 2026-12-25 (#8030's option 2). Develop is `f517d34bb`
(roll-up 102).

## Pressure (`boteval arena --pressure`)

focus1's setup from #8030, unchanged: four seats, lockstep, `--rotate`,
`--block-grace 0`, turn budget 40, 40 life, `GOMAXPROCS=1`, the `work/s82-cards`
dump, three lineups × four deck shifts × four rotated games = 48 games a split on
seeds `8030000 + 100·lineup + 10·shift + game`. The watched seat is contestant 0:
the heuristic in A, `random` (the seat with the fewest blockers) in B. All games
ended normally.

Per round with all four alive. Excess is the watched seat's life lost a round
minus an average other seat's, with a 95% interval. A dogpile is a four-alive round
in which three or more seats attacked, all at one seat.

| split | build | rounds | life lost watched / other | excess (life/round) | dogpiles (on watched) | watched out first |
|---|---|---:|---|---|---|---:|
| A heuristic | develop | 372 | 2.62 / 2.89 (0.91×) | −0.27 ± 0.53 | 8/133 (1) | 10/48 |
| A heuristic | v1 | 374 | 2.65 / 2.87 (0.92×) | −0.22 ± 0.54 | 5/131 (1) | 10/48 |
| A heuristic | **v5 (shipped)** | 397 | 2.80 / 3.18 (0.88×) | −0.39 ± 0.47 | **3/143 (0)** | 9/48 |
| B random | develop | 352 | 4.07 / 2.10 (1.93×) | +1.96 ± 0.91 | 14/95 (13) | 28/48 |
| B random | v1 | 356 | 4.17 / 2.04 (2.04×) | +2.12 ± 0.90 | 9/94 (8) | 27/48 |
| B random | v2 | 358 | 4.29 / 2.03 (2.11×) | +2.26 ± 0.90 | 10/93 (9) | — |
| B random | v3 | 360 | 4.43 / 1.98 (2.24×) | +2.45 ± 0.90 | 11/93 (10) | — |
| B random | v4 | 362 | 4.30 / 2.00 (2.15×) | +2.30 ± 0.89 | 10/91 (9) | — |
| B random | **v5 (shipped)** | 372 | 4.13 / 2.15 (1.92×) | +1.98 ± 0.73 | **4/94 (3)** | 30/48 |

The variants, in order:

- **v1:** weight 0.05, hard hit 6, read over the defender's own "since your last
  turn"; price, focus, open seat and attrition order only.
- **v2:** weight 0.10, hard hit 4, and of two races that end as soon the seat not
  hit hard.
- **v3:** hard hit 3, and a race at a hit-hard seat weighed a turn slower.
- **v4:** v3 read over the bot's own round (`life_lost_since_turn_of`). v1–v3 read
  each defender over its own round, and that backfired. The seat just after the
  dogpiled one had lost nothing since its own turn, so it looked like the least
  hit. Its damage at the watched seat went from 1.66 to 1.82 a round.
- **v5:** v4 with `SpreadSkipsPlans`: no new race or attrition line at a hit-hard
  seat.

**Reading.** The dogpiles are gone: 14 → 4 in B (13 → 3 on the weak seat) and 8 → 3
in A. The weak seat's life lost per round is unchanged (+1.96 → +1.98, 1.93× →
1.92×). Its damage now comes in fewer bursts and over more rounds (352 → 372
four-alive rounds), but it is not less. The rest of the excess is races and kills
at a seat that does not block. The owner's rule keeps those: a kill this turn is
never discounted. In v5 the term changed 44 of the 48 B games and 45 of the 48 A
games.

## Strength

`boteval strength --tables precon`, six precon tables, 48 deals in both seatings,
576 games, in four runs of 12 deals (seeds 782100, 782112, 782124, 782136),
`GOMAXPROCS=1 --parallel 1`. The branch (v5) played develop `f517d34bb`, pinned with
`scripts/pin-heuristic.sh`.

| deals | branch / develop | share (Wilson 95%) | Elo (95%) | pairs (branch both / develop both / split) |
|---|---|---|---|---|
| 782100–111 | 79 / 65 | 54.9% (46.7–62.8) | +34 (−23 to +91) | 16 / 9 / 47 |
| 782112–123 | 78 / 66 | 54.2% (46.0–62.1) | +29 (−28 to +86) | 18 / 12 / 42 |
| 782124–135 | 73 / 71 | 50.7% (42.6–58.7) | +5 (−52 to +61) | 11 / 10 / 51 |
| 782136–147 | 75 / 69 | 52.1% (44.0–60.1) | +14 (−42 to +71) | 11 / 9 / 52 |
| **all** | **305 / 271** | **53.0% (48.9–57.0)** | **+21 (−8 to +49)** | 56 / 40 / 192 |

One game, 782142 unswapped (LCC), hit the 10-minute wall at turn 11 while test
builds were starving the box. Replayed alone, it finished on turn 11 as a develop
win, and it is counted that way above. The run itself reported 305 / 270 with one
draw.

By table: BLC 43/53 (44.8%, 35.2–54.7), LCC 54/42 (56.2%), MKC 49/47, OTC 58/38
(60.4%, 50.4–69.6, the only table whose interval clears 50%), DSC 49/47, M3C
52/44. BLC is lowest, as it was in strength18 and strength21, and within noise.

**Suite** (`boteval strength --no-games` against the same pin): 2688 / 2893,
against the pin's 2687, with **0 new misses**.
