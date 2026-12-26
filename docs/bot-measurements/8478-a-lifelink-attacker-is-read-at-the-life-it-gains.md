# A lifelink attacker is read at the life it gains (#8478, judged93)

judged93 (#3615, round 11 A) measured `Config.KeepCountsLifelink`. Every run
is lockstep with rotation, `--block-grace 0`, turn budget 40, on the
`work/s82-cards` dump with its `reversible_card` printings flattened and
art-series rows dropped. See
[`../bot/8478-a-lifelink-attacker-is-read-at-the-life-it-gains.md`](../bot/8478-a-lifelink-attacker-is-read-at-the-life-it-gains.md).

| measurement | result |
|---|---|
| judged93's 32 games on develop `4a4ba2659`, four `heuristic` seats, `--oracle-text`, decision log `all`, five combat-heavy tables (seeds 9310000–003, 9310100–103, 9310200–207, 9310300–307, 9310400–407) | 3,857 declare-attackers windows re-decided with the switch on and off: 4 differ, every one a lifelink attacker sent where it stayed home. 9310305 round 7: Archangel of Thune at 13 life → attacks the open seat (the cause). 9310305 round 9: Archangel over Spirit at the runaway leader. Two Wurmcoil Engine attacks, at 6 and 11 life, into seats no blocker profits against |
| head to head, `heuristic` against `heuristic-without:KeepCountsLifelink`, two chairs each, tables `mono-white-weenie, simic-ramp, mono-red-aggro, standard-overgrowth` (seeds 9330000–015) and `orzhov-aristocrats, boros-voltron, mono-black-aristocrats, esper-control` (seeds 9330100–115), both seatings, 64 games | 33 / 64, 51.6% (39.6–63.4%), deal pairs 1 on / 0 off / 31 split, 0 stalls, 0 draws (the tables apart: 17 / 32 and 16 / 32) |
| `boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f`, seeds 9330500–503, turn budget 40, 24 games | the branch 17 / 24, 70.8% (50.8–85.1%), Elo +154, pairs 7 (6 / 1) / 5 split; develop `4a4ba2659` on the same deals: the same winner on the same turn in all 24 games |
| strength suite | 2715 / 2913 on the branch, 2714 on develop: the one more is `judged-c2fb9c43-1406-s1`, new, which develop misses. 0 new misses |

The case is rare (4 windows in 3,857), and the head to head can't separate
the policies. The fix is kept because it removes a clearly wrong decision:
the deck's lifelink flier kept home, at 13 life, from a seat that could not
block it. There is no game or suite regression.
