# A cast waits for its own Treasures and untapped lands (#8397, bot150)

bot150 (#3615, round 11 A) measured `Config.CastWaitsForOwnRamp` on develop
`f517d34bb` (roll-up 102). Every run is lockstep with rotation, turn budget
60, `--block-grace 0`, on the `work/s82-cards` dump with its 35
`reversible_card` printings flattened. See
[`../bot/8397-a-cast-waits-for-its-own-treasures.md`](../bot/8397-a-cast-waits-for-its-own-treasures.md).

| measurement | result |
|---|---|
| the audit's 116 games, four `heuristic` seats, `--oracle-text`, eight tables (seeds 1500000–007, 1501000–007, 1502000–007, 1503000–007, 1504000–007, 1505000–007, 1506000–011, 1507000–011) | 71 windows with only the bot's own items on the stack, one of them a Treasure or untapped-land item, and a cast on offer (casts that close on pass left out); develop cast in 1 (1505001 T7: Starstorm X=4 under its own Rain of Riches) |
| replay of 1505001, the branch | the bot passes under the Rain and under its Treasure trigger, casts Arterial Alchemy with the Treasures and cascades into Kenrith's Transformation, then casts the Starstorm |
| head to head, `boteval strength --current heuristic --baseline heuristic-without:CastWaitsForOwnRamp`, tables `blc-animated-army, otc-most-wanted, m3c-tricky-terrain, lcc-ahoy-mateys` and `otc-desert-bloom, otc-grand-larceny, blc-family-matters, jund-landfall`, seeds 1508000–011, both seatings, 48 games | 24 / 48, 50.0% (36.4–63.6%), Elo +0, deal pairs 0 / 0 / 24 split, 0 stalls |
| `boteval strength --seeds 8` against the pin `7f9090ce8b6f`, seeds 1509000–007, 48 games | branch 31 / 48, 64.6% (50.4–76.6%), Elo +104, pairs 10 / 3 / 11; develop on the same deals the same, all 48 games with the same winner on the same turn |
| strength suite | 2688 / 2893 on both (pinned 890), 0 new misses; `windfall-discarding-a-spare-land` (Unexpected Windfall under two of Malcolm's combat-damage Treasure triggers) still passes, which is why only entry rows are read |

The case is rare (1 window in 71, in 116 games), and the head to head can't
separate the policies: every deal was split. The fix is kept because it
removes a clearly wrong decision (a cast that throws away the Treasures and
the cascade of the bot's own spell) with no game or suite regression.
