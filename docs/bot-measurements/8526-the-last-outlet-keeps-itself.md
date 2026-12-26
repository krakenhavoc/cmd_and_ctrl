# The last outlet keeps itself (#8526, bot192)

bot192 (#3615, round 11 A) measured `Config.KeepLastOutlet`. Every run is
lockstep with rotation, on the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, its 2,411 art-series rows dropped and
27 doubled `X // X` names dropped. See
[`../bot/8526-the-last-outlet-keeps-itself.md`](../bot/8526-the-last-outlet-keeps-itself.md).

| measurement | result |
|---|---|
| bot192's 28 audit games on develop `2c55579e7` (four `heuristic` seats, decision log `all`): `mono-black-aristocrats, orzhov-aristocrats, lcc-blood-rites, dsc-death-toll` (seeds 19200000–007), `mardu-vampires, golgari-reanimator, mono-black-aristocrats, lcc-blood-rites` (19201000–007), and heads-up `orzhov-aristocrats, mono-black-aristocrats` (19202000–011) | 23,932 windows re-decided with the switch on and off: 1 differs, and it is the cause. 19201000, turn 8: Viscera Seer sacrificing itself (+0.28) → pass |
| head to head, `heuristic` against `heuristic-without:KeepLastOutlet`, two chairs each, both seatings, `--block-grace 0`, turn budget 40: `mono-black-aristocrats, orzhov-aristocrats, lcc-blood-rites, dsc-death-toll` (seeds 19250000–015) and `mardu-vampires, golgari-reanimator, mono-black-aristocrats, orzhov-aristocrats` (19251000–015), 64 games | 32 / 64, 50.0% (Wilson 38.1–61.9%), Elo 0; deal pairs 0 on / 0 off / 32 split; 0 stalls (the tables apart: 16 / 32 and 16 / 32) |
| `boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f`, turn budget 40, 24 games | the branch 13 / 24, 54.2% (35.1–72.1%), Elo +29, pairs 5 (3 / 2) / 7 split; develop `2c55579e7` on the same deals: the same winner on the same turn in all 24 games |
| strength suite | 2732 / 2931 on the branch, 2731 / 2928 on develop. The new `judged-7fb5b629-1372-s2` passes (develop misses it). #8527's two Wurmcoil edict positions are added as known misses. 0 new misses |

The case is rare (1 window in 23,932), and the head to head can't separate
the policies: no deal changed winner. The fix is kept because it removes a
clearly wrong decision, the deck's only free outlet thrown away for a scry
beside two death payoffs, and there is no game or suite regression.
