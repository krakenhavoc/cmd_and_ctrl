# The block counts death triggers, and chumps now (#6791, S75)

Two block switches, each head to head against its own arena variant:
`boteval strength --no-suite --seeds 8 --seed 6791000`, both seatings,
rotated, lockstep, no stalls, on three tables with death payoffs
(mardu-vampires, lcc-blood-rites, orzhov-aristocrats, selesnya-tokens;
mono-black-aristocrats, mardu-vampires, gruul-counters, selesnya-tokens;
lcc-blood-rites, orzhov-aristocrats, simic-ramp, mono-white-weenie).

| switch (variant) | seeds | games | today's heuristic won | deals won both seatings |
|---|---|---:|---|---|
| `BlockDeathTriggers` (`heuristic-deathtriggerblind`) | 6791000–6791007 | 48 | 23, 47.9% (34.5–61.7), Elo -14 | 0 / 1, 23 split |
| `BlockChumpNow` (`heuristic-chumpnextturn`) | 6791000–6791007 | 48 | 24, 50.0% (36.4–63.6), Elo +0 | 0 / 0, 24 split |

Neither shows a difference. The suite is 2052 of 2502 with
`BlockDeathTriggers` alone, as on develop, and 2053 with both:
`judged-ff7f3bc2-1933-s3` passes and leaves `known-misses.txt`, and no
other position changes. `BlockDeathTriggers` also keeps the bot chumping at
Dn-9027 (`judged-422b22be-2040-s3`) with `BlockNextAttack` off
(`TestDn9027SeesTheDeathTriggers`).
