# Floating mana nothing else can spend is free (#10089, S75)

`Config.FloatingManaIsFree` (`floating_crack.go`, `payment_float.go`, `stealXWaste`; off =
`heuristic-without:FloatingManaIsFree`) is on in `DefaultConfig` and off in
`BaselineConfig`. Measured on develop `02bf55c8a` (roll-up 166) plus this change, bot330.

**Unit tests.** `TestBaubleIsCrackedWithFloatingManaNothingElseUses` (seed 11210101) and
`TestSkydiverKickedForTheXItsSourcesPayAnyway` (seed 11210108) fail with the switch off.

**Head to head.** `boteval strength --tables precon --seeds 12 --current heuristic
--baseline heuristic-without:FloatingManaIsFree`: lockstep, rotation, turn budget 60,
each deal in both seatings.

| tables | games | switch on wins | share (95% CI) | Elo | deals won by one side in both seatings |
|---|---:|---:|---|---|---:|
| precon, 6 tables, seeds 1000–1011 | 144 | 72 | 50.0% (41.9–58.1) | +0 (−56 to +56) | 0 of 72 |

Both boards are rare: floating mana that only one move on offer can spend. No deal swung
on the switch.

**Against the pin.** `boteval strength --no-games` against pin `7f9090ce8b6f`: the suite is
2830 of 3017 for today's heuristic, with 0 new misses in any area (combat, targeting,
mana, multiplayer, choice 100%; judged 2406 of 2593, all 187 misses known).

**Kept** because it removes two clearly wrong decisions and nothing regresses.
