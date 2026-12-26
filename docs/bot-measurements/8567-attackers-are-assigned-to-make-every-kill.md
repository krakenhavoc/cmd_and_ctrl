# Attackers are assigned to make every kill (#8567, judged99)

judged99 (#3615, round 11 A) measured `Config.AssignSeparateKills`. Every
run is lockstep with rotation, `--block-grace 0` and turn budget 40, on the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened and
its 2,411 art-series rows dropped. See
[`../bot/8567-attackers-are-assigned-to-make-every-kill.md`](../bot/8567-attackers-are-assigned-to-make-every-kill.md).

| measurement | result |
|---|---|
| judged99's 24 games on develop `de9ffbc72`, four `heuristic` seats, `--oracle-text`, decision log `all`, four tables (seeds 9990000–005, 9990100–105, 9990200–205, 9990300–305) | 1,167 declare-attackers windows re-decided with the switch on and off. 1 differs: 9990105 round 7 (seq 1353), the first of three Vampire Demons goes at the seat on 29, where develop sent it at the seat on 27 (the cause) |
| head to head, `heuristic` against `heuristic-without:AssignSeparateKills`, two chairs each, both seatings of each deal: `mono-white-weenie, boros-voltron, mono-red-aggro, lcc-veloci-ramp-tor` (seeds 9993100–131) and `lcc-blood-rites, blc-family-matters, m3c-creative-energy, otc-most-wanted` (seeds 9993000–031), 128 games | 64 / 128, 50.0% (41.5–58.5%). Deal pairs: 0 won by the switch in both seatings, 0 by its absence, 64 split (the same deck won both seatings of every deal). 0 stalls, 0 draws. The tables apart: 32 / 64 and 32 / 64 |
| `boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f`, seeds 9992000–003, 24 games | the branch 14 / 24, 58.3% (38.8–75.5%), Elo +58, pairs 6 (4 / 2) / 6 split, 0 stalls; develop `de9ffbc72` on the same deals has the same winner on the same turn in all 24 games |
| strength suite | 2739 / 2933 on the branch, 2738 on develop: the one more is `judged-bf2c29f4-1353-s1`, new, which develop misses. The other new position, `judged-71113e9e-1326-s3`, passes on both. 0 new misses |

The case is rare (1 window in 1,167), and the head to head can't separate
the policies. The fix is kept because it removes a clearly wrong decision: a
swing that could have won the game killed two of three open seats. There is
no game or suite regression.
