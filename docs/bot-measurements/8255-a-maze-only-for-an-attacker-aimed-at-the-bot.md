# A Maze only for an attacker aimed at the bot (#8255, bot124)

bot124 (#3615, round 11 A) audited utility lands. It used the same 16 games and
local audit decks as [#8239](8239-a-fetch-land-is-worth-the-land-it-finds.md):
develop `4b7e45a1b`, seeds 12400000–003, 12400100–103, 12400200–203 and
12400300–303, with Maze of Ith in `audit-jund-lands` and `audit-mardu-lands`.

The bot activated Maze of Ith 16 times:

- 3 at an attacker aimed at the bot
- 9 at one aimed at its Lord Windgrace
- 4 at one aimed at another seat: Super Shredder and Creeping Bloodsucker at
  seat 2 (seed 12400001, rounds 7–8, the second at 11 life), Benthic Anomaly at
  seat 1 on 16 (12400302, round 8), and Omo, Queen of Vesuva at seat 0
  (12400301, round 8)

See
[`../bot/8255-a-maze-only-for-an-attacker-aimed-at-the-bot.md`](../bot/8255-a-maze-only-for-an-attacker-aimed-at-the-bot.md).

| measurement | result |
|---|---|
| unit tests (`maze_pick_test.go`; `aiseat/maze_pick_bot_test.go` through Maze of Ith's real row) | an attacker aimed at seat 2, or at seat 2's planeswalker, goes from above the pass threshold to an empty activation (the back-out still Mazes it). An attacker aimed at the bot or its planeswalker keeps its price |
| the 16 logged games' 178 Maze windows, replayed through `Decide` on and off | exactly the 4 windows above change, each from the Maze to a pass |
| head to head, two on and two off, both seatings, T1 (`audit-jund-lands, audit-selesnya-lands, audit-dimir-lands, audit-mardu-lands`), seeds 12430000–003, 12430100–103, 12430200–203 and 12430300–303, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1`, flattened `work/s82-cards` dump, on develop `4b7e45a1b` | on 16 / 32, 50.0% (Wilson 33.6–66.4). Of the 16 deals, 1 went to on in both seatings, 1 to off in both, and 14 split. 12 deals played out the same game, and 0 stalled |
| `boteval strength --seeds 4 --parallel 2` (curated tables) against the pin `7f9090ce8b6f`, develop `2850c6081` vs the branch | identical game for game: 15 / 24 (62.5%, 42.7–78.8%), Elo +89, pairs 5 (4 / 1) / 7 split, 0 stalls |
| strength suite | 2645 / 2856 on both, with 0 new misses |

Kept because it removes a clearly wrong decision, protecting a rival seat, with
no regression. None of the curated decks has a Maze, so strength can't move.
