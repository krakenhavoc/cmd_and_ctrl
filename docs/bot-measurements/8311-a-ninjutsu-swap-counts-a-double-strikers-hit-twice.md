# A ninjutsu swap counts a double striker's hit twice (#8311, data96)

data96 (#3615, round 11 A) played 24 all-heuristic four-seat precon games on
develop `f7b774095`, at seeds 9696000 + 100·t + 0…3, six tables with every precon
once. Only `otc-most-wanted` holds a Ninja (Orochi Soul-Reaver). Its ninjutsu was
offered in 2 windows and taken once: in 9696202, round 10, it returned Goldspan
Dragon, which had double strike and was lethal at a seat on 7.

See
[`../bot/8311-a-ninjutsu-swap-counts-a-double-strikers-hit-twice.md`](../bot/8311-a-ninjutsu-swap-counts-a-double-strikers-hit-twice.md).

| measurement | result |
|---|---|
| unit test (`ninjutsu_double_strike_test.go`) | the Goldspan-for-Orochi swap at a seat on 7 goes from taken (the back-out) to a pass; at 40 life the swap's price falls by the 3 damage it gives up |
| the 24 logged games' 2 ninjutsu windows, replayed through `Decide` on and off | exactly the 9696202 window changes, from the swap to a pass |
| head to head, two on and two off, both seatings, 9696202's table `m3c-eldrazi-incursion, otc-most-wanted, blc-family-matters, lcc-ahoy-mateys`, seeds 9696800–831, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1`, flattened `work/s82-cards` dump, on develop `f7b774095` | on 32 / 64, 50.0% (Wilson 38.1–61.9). All 32 deals split, each with the same deck and length in both seatings, and 0 stalled |
| `boteval strength --seeds 4 --parallel 2` (curated tables) against the pin `7f9090ce8b6f`, develop `f7b774095` vs the branch | identical game for game: 15 / 24 (62.5%, 42.7–78.8%), Elo +89, pairs 5 (4 / 1) / 7 split, 0 stalls |
| strength suite | 2665 / 2870 on both, with 0 new misses |
| the same, rebased on develop `be2336346` (roll-up 97) | identical game for game again: 16 / 24 (66.7%, 46.7–82.0%), Elo +120; the suite is 2675 / 2878 on both, with 0 new misses |

Kept because it removes a clearly wrong decision, a thrown-away kill, with no
regression. Games can't move it: a ninjutsu off a double striker that's lethal only
with double strike is rare, and no curated deck holds a Ninja.
