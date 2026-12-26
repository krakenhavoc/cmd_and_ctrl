# A returned surveil ping finishes a seat: measurement (#6699)

`Config.ReturnSeesSurveilKill` ([../bot/6699-a-returned-surveil-ping-finishes-a-seat.md](../bot/6699-a-returned-surveil-ping-finishes-a-seat.md)),
measured on develop `aedf32e47` (roll-up 114) with the `work/s82-cards` dump
(35 `reversible_card` printings flattened to their front face, art-series rows
dropped), lockstep, rotation, turn budget 60.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head, `boteval strength --tables precon --seeds 8`, heuristic vs `heuristic-without:ReturnSeesSurveilKill` | 18600–18607 | 96 | 48 / 96, 50.0% (40.2–59.8%); pairs: 0 to either side, 48 split |
| against the pin, `boteval strength --seeds 4` (curated), develop | 18640–18643 | 24 | 15 / 24, 62.5% (42.7–78.8%), Elo +89; pairs 3 / 9 split |
| against the pin, the same, this branch | 18640–18643 | 24 | the same 24 games, same winner and turn in each |
| strength suite | | 2915 | 2718 → 2721 (this change and #7242's two stamps); pin 895 on both |

The precon tables include `mkc-revenant-recon` (Mirko, Whispering Snitch,
Tocasia's Dig Site). The switch is narrow: it needs an opponent at the ping's
life, a returned you_surveil pinger and a surveil to make. The games are a check
for regressions, not evidence of a gain. What the change fixes is the frozen
window.
