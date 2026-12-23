# Llanowar Loamspeaker's animated land (#6665, S75)

Llanowar Loamspeaker's "{T}: Target land you control becomes a 3/3
Elemental creature with haste until end of turn" declared only a benefit
to its pick and kept the flat `ActivateBase`, so it was never used. Its
target entry now declares `animates` with the creature's size in its
`pump`, and `Config.PriceAnimateAttacks` (`animate_attack.go`; off as the
arena's `heuristic-noanimateattacks`) prices the row, in the bot's own
precombat main phase or beginning of combat, by the animated land's best
attack (`attackGivenUp`). `animate_attack_test.go` pins it: the Forest
swings into an open board (a pass with the switch off), stays home from a
5/5 that would block and kill it, and a tapped Forest is left alone.

Measured 2026-12-21 UTC on develop `4d39eb5f7`, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60:

| run | tables | seeds | games | result |
|---|---|---|---:|---|
| head to head against `heuristic-noanimateattacks` | precon blc (the three Loamspeaker decks and family-matters) | 91000–91015 | 32 | 16 / 16, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split |
| the row's use, all four chairs `heuristic` | precon blc | 91000–91015 | 16 | used 3 times in 2 of 9 seat-games offered (65 windows) |
| the row's use, all four chairs `heuristic-noanimateattacks` | precon blc | 91000–91015 | 16 | used 0 times in 67 windows |
| against the pin | mixed M1–M8 | 92000–92003 | 64 | 34 / 30, 53.1% (41.1–64.8), Elo +22; the same winner as `heuristic-noanimateattacks` on the same deals in all 64 games (63 the same turn) |
| strength suite | | 1038 positions | | 915, as develop; no new miss |

No mixed table holds Loamspeaker, so the run against the pin is a check
that nothing else moved. The games cannot tell; the change is kept for
the decision its tests pin.
