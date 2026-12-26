# Removal is not priced for a spent trigger (#8444, bot165)

bot165 (#3615, round 11 A) measured `Config.RemovalDropsSpentRows`. Every run
is lockstep with rotation, turn budget 40, on the `work/s82-cards` dump with
its `reversible_card` printings flattened. See
[`../bot/8444-removal-is-not-priced-for-a-spent-trigger.md`](../bot/8444-removal-is-not-priced-for-a-spent-trigger.md).

| measurement | result |
|---|---|
| the audit's 16 games on develop `c34b051fa`, four `heuristic` seats, `--oracle-text`, decision log `all`, four tables (seeds 165000–003, 165100–103 ×3) | 3,964 windows that offered a targeted move, re-decided with the switch on and off: 1 differs, the cause. 165102 (orzhov set) T4, seat 1, end step: Beast Within at Rapacious Dragon (Treasures made) → pass |
| head to head, `boteval strength --current heuristic --baseline heuristic-without:RemovalDropsSpentRows`, on the branch (`25f32f837`, develop `0479cee5e` with #8438), tables `orzhov-aristocrats, wubrg-dragons, atraxa-superfriends, mono-green-stompy` and `esper-control, golgari-reanimator, wubrg-dragons, mardu-vampires`, seeds 165400–407, both seatings, 32 games | 17 / 32, 53.1% (36.4–69.1%), Elo +22, deal pairs 1 / 0 / 15 split, 0 stalls |
| `boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f`, seeds 165500–503, turn budget 40, 24 games | the branch (`25f32f837`, with #8438 and #8444) 17 / 24, 70.8% (50.8–85.1%), Elo +154, pairs 7 / 2 / 3 split; develop `0479cee5e` on the same deals the same: the same winning side in all 24 games, 22 identical move for move |
| strength suite | 2700 / 2906 on the branch and on develop (pinned 892), 0 new misses |

The case is rare (1 window in 3,964), and the head to head is noise. The fix
is kept because it removes a clearly wrong price, removal paid for a trigger
it can't take away, with no game or suite regression.
