# A counted draw pays the life it loses (#8385)

`Config.PriceDrawLife` against `heuristic-without:PriceDrawLife`, bot190, on bot183's
`feat/bot-r11-bot183-1` (`09e5ee531`), played merged onto develop `2c55579e7`
(roll-up 116), 2026-12-26 UTC. The `work/s82-cards` dump has its 35
`reversible_card` printings flattened, and every run is `GOMAXPROCS=1`.

Head to head, two seats on against two off, every deal in both seatings (`boteval
arena --rotate --lockstep --autopass --oracle-text --block-grace 0 --turn-budget 60`):

| table | seeds | on | Wilson 95% | won both seatings (on / off) |
|---|---|---:|---|---|
| `lcc-blood-rites, lcc-explorers-of-the-deep, blc-squirreled-away, mono-white-weenie` | 8386100–115 | 16 / 32 | 33.6–66.4% | 0 / 0 |
| `lcc-blood-rites, mardu-vampires, lcc-ahoy-mateys, orzhov-aristocrats` | 8386200–215 | 16 / 32 | 33.6–66.4% | 0 / 0 |
| both | | 32 / 64, 50.0% | 38.1–61.9% | the same deck won both seatings in all 32 deals |

Noise. The price only moves a Champion of Dusk cast at low life or beside a large
tribe, and no game turned on one. 0 stalls.

`boteval strength --seeds 4 --parallel 1` against the pin `7f9090ce8b6f`: 13 / 24,
54.2% (35.1–72.1), Elo +29, pairs 3 / 2, 7 split. That is identical to develop
`2c55579e7` game for game (24 of 24). The strength suite goes from 2731 / 2928 to
2732 / 2929 with the new `tribe-drain-90a3b57d-1883-s1` (multiplayer 39 → 40, all
passing), and there are 0 new misses.
