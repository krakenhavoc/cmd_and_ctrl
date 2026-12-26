# A commander chump for commander damage waits a turn (#8542, judged96)

judged96 (#3615, round 11 A) measured `Config.CommanderChumpWaits`. Every run
is lockstep with rotation, `--block-grace 0`, turn budget 40 and
`GOMAXPROCS=1`, on the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, 2,411 art-series rows dropped and 27 doubled `X // X`
names cut. See
[`../bot/8542-a-commander-chump-for-commander-damage-waits.md`](../bot/8542-a-commander-chump-for-commander-damage-waits.md)
and the round file
[`3615-judged-positions-judged96.md`](3615-judged-positions-judged96.md).

| measurement | result |
|---|---|
| judged96's 32 games on develop `2c55579e7`, four `heuristic` seats, `--oracle-text`, decision log `all`, four tables (seeds 9610100–107, 9610200–207, 9610300–307, 9610400–407) | 633 block decisions re-decided with the switch on and off: 1 differs, the cause. Seed 9610104 round 5: `Block Bello, Bard of the Brambles with Aurelia, the Law Above` (`block for commander damage (+7.20)`) → `No blocks`. The trampling-Goreclaw chump (9610300 round 5) is unchanged |
| head to head, `heuristic` against `heuristic-without:CommanderChumpWaits`, two chairs each, both seatings, tables `boros-voltron, gruul-counters, selesnya-tokens, blc-animated-army` (seeds 9620000–015) and `boros-voltron, mono-green-stompy, gruul-counters, wubrg-dragons` (seeds 9621000–015), 64 games | 32 / 64, 50.0% (Wilson 38.1–61.9%); deal pairs 0 on / 0 off / 32 split, 0 stalls, 0 draws. Each table was 16 / 32. Every deal was won by the same chair's deck in both seatings |
| `boteval strength --tables curated --seeds 4 --seed 9630000 --turn-budget 40` against the pin `7f9090ce8b6f`, 24 games | the branch 15 / 24, 62.5% (42.7–78.8%), Elo +89, pairs 5 (4 / 1) / 7 split. Develop `2c55579e7` on the same deals has the same winner on the same turn in all 24 games |
| strength suite | 2732 / 2929 on the branch, 2731 on develop: the one more is `judged-6d39e7ab-765-s0`, new, which develop misses. 0 new misses |

The case is rare (1 window in 633), so the head to head can't separate the
policies. The fix is kept because it removes a clearly wrong decision: the
deck's commander was thrown away at 27 life, 12 points from losing to
commander damage, while it held two answers to the attacker. There is no
game or suite regression.
