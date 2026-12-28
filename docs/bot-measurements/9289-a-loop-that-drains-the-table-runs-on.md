# A loop that drains the table runs on (#9289): measurements

- `Config.WinningLoopsRunOn` (`winning_loop.go`; off = `heuristic-without:WinningLoopsRunOn`), on develop `6c1a0b8d3e`.
- Decks from the `work/s82-cards` dump, its `reversible_card` printings flattened.

| run | games | switch-on wins | share (Wilson 95%) | deals won by the same policy both ways (on / off / split) | stalls |
|---|---:|---:|---|---|---:|
| head to head, two seats with the switch vs two `heuristic-without:WinningLoopsRunOn`, both seatings, `--rotate --lockstep --block-grace 0 --oracle-text`, turn budget 40, `GOMAXPROCS=1`: data70's table `otc-most-wanted, lcc-ahoy-mateys, dsc-endless-punishment, m3c-graveyard-overdrive` (seeds 9289000–007), `lcc-blood-rites, blc-family-matters, otc-grand-larceny, m3c-graveyard-overdrive` (9289100–107), `dsc-death-toll, mkc-blame-game, blc-squirreled-away, lcc-veloci-ramp-tor` (9289200–207) | 48 | 24 | 50.0% (36.4–63.6%) | 0 / 0 / 24 | 0 |
| `boteval strength --seeds 24 --parallel 3` vs the pin `7f9090ce8b6f` | 144 | 93 | 64.6% (56.5–71.9%), Elo +104 | current 26 / pin 5 / split 41 | 0 |

The head to head's 24 deals played the same game in both seatings: the same
chair won on the same turn, so the switch never changed a decision in these
games, where no loop of the bot's own drains the table. `boteval strength`
plays the same 144 games as develop `6c1a0b8d3e` (same winner, turn and decks
in each; develop is also 93 / 144, Elo +104), and the suite is 2769 / 2960 on
both, with 0 new misses.

What the switch changes is the loop it was written for, which these tables
do not deal: `aiseat/winning_loop_game_test.go` plays data70's seed 7007407
loop with Zulaport Cutthroat added, whole-engine, and the bot wins in the turn
(three opponents at 30, 30 casts); with the switch off it stops at the cap of
25 with all three alive. 7007400–407 on data70's own table replay to an end
on develop (8 of 8 decided, turns 10–12).
