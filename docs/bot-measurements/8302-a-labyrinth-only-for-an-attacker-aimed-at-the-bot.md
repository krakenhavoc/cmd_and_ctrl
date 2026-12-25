# A Labyrinth only for an attacker aimed at the bot (#8302, data96)

data96 (#3615, round 11 A) played 24 all-heuristic four-seat precon games on
develop `f7b774095`, at seeds 9696000 + 100·t + 0…3, six tables with every precon
once. The bot activated Labyrinth of Skophos 3 times:

- once at an attacker aimed at the bot: Valgavoth (9696502, round 13);
- twice at one aimed at another seat: Fate Unraveler at a seat on 8 (9696502,
  round 12), and Nighthawk Scavenger at a seat on 4 (9696600, round 8). In the
  second, the bot then had no mana for Selfless Squire and died to exactly lethal.

See
[`../bot/8302-a-labyrinth-only-for-an-attacker-aimed-at-the-bot.md`](../bot/8302-a-labyrinth-only-for-an-attacker-aimed-at-the-bot.md).

| measurement | result |
|---|---|
| unit tests (`combat_removal_pick_test.go`; `aiseat/combat_removal_pick_bot_test.go` through Labyrinth of Skophos's real row) | an attacker aimed at seat 2, or at seat 2's planeswalker, goes from above the pass threshold to an empty activation; the back-out still takes it. An attacker aimed at the bot or its planeswalker, and a creature not attacking, keep their price |
| seeds 9696600 and 9696500–502 replayed on the branch, the four seats on, then off | off plays develop's games move for move (turns 11 / 14, 11, 14). On, 9696600 round 8 casts Selfless Squire instead of the Labyrinth, and heuristic2 lives to round 10. 9696502 passes the Labyrinth at Fate Unraveler, which was aimed at a seat on 8, and still uses it on Valgavoth, which was aimed at the bot |
| head to head, two on and two off, both seatings, `mkc-blame-game, mkc-deadly-disguise, mkc-deep-clue-sea, mkc-revenant-recon` (all four hold Labyrinth), seeds 9696700–731, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1`, flattened `work/s82-cards` dump, on develop `f7b774095` | on 32 / 64, 50.0% (Wilson 38.1–61.9). All 32 deals split, the same deck won both seatings in all 32, and 0 stalled |
| `boteval strength --seeds 4 --parallel 2` (curated tables) against the pin `7f9090ce8b6f`, develop `f7b774095` vs the branch (no curated deck holds a Labyrinth) | identical game for game: 15 / 24 (62.5%, 42.7–78.8%), Elo +89, pairs 5 (4 / 1) / 7 split, 0 stalls |
| strength suite | 2665 / 2870 on both, with 0 new misses |
| the same, rebased on develop `be2336346` (roll-up 97) | identical game for game again: 16 / 24 (66.7%, 46.7–82.0%), Elo +120; the suite is 2675 / 2878 on both, with 0 new misses |

Kept because it removes a clearly wrong decision, one that saved a rival seat and
cost the bot the game, with no regression. The head to head can't move: the window
is rare, and none of the curated decks has a Labyrinth.
