# An X spell does not wait for a worse X (#7684, S75)

`Config.LandBeforeXPricesX` (`land_hold.go`; off =
`heuristic-without:LandBeforeXPricesX`). `LandBeforeX` (#6902) played the
Forest in `judged-94fcbfcd-892-s2` to take Cataclysmic Prospecting from X=5
(+8.26) to X=6 (-1.54), which kills the bot's own Moraug, Fury of Akoum. The
rule now prices the cast at the bigger X and stands aside when that is worth
less. On the frozen view the bot then casts the wipe for X=5, which the
position still rejects: it wants Omnath, Locus of Rage first, the other half
of #7684. `TestLandDoesNotGrowAWipeIntoItsOwnCreature` fails with the switch
off.

Head to head against the switch off, both seatings, lockstep, on develop
`ff31426c5` plus #6764's change; both sides had `PriceLandfallTokenBodies`.

| tables | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| jund-landfall, otc-desert-bloom, simic-ramp, mono-red-aggro; otc-desert-bloom, jund-landfall, golgari-reanimator, m3c-tricky-terrain | 7684200–7684205 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0 | 0 / 0, 12 split |

Every deal split, so the games show no effect. How often the rule changed a
decision was not counted.

Strength suite, with both #7684 switches: 2190 of 2639, no new miss, no known
miss passed. `judged-75853e3d-1466-s3`, #6902's Jacked Rabbit, still plays its
Forest first.
