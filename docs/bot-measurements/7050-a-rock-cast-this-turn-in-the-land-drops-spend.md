# A rock cast this turn in the land drop's spend (#7050, S75)

`Config.LandSpendRocks` (`land_spend.go`, `land_two_turns.go`): the land
drop's spend search pays for a mana permanent cast this turn first and
counts its mana for the spells after it (`castAddsMana`, the turn plan's
"a rock enters untapped"), and reads a land's `trigger_adds` mana
(Wolfwillow Haven's extra {G}). Off in `heuristic-nolandspendrocks`.

The window is `judged-2e4c6255-374-s1` (`judged` / `land`,
`suite/issue7050_test.go`): blc-animated-army on turn 3 (blc precon table,
seed 91416, seq 374), with a Haven Forest, a Forest and Skullclamp out and
Gruul Signet, Temple of Abandon, Wooded Ridgeline and a Forest in hand.
Before, the Forest read as idle ("this turn's mana goes unused") and the
bot played the Temple. Now it plays the Forest: Gruul Signet off the Haven
Forest's two green, the Signet's {R}{G} and the last Forest for Bello,
Bard of the Brambles on turn 3. Both the rock and the Haven's mana are
needed; either alone leaves Bello a mana short.

Next turn's set in the two-turn rule (`taplandNowOverTwoTurns`) still
reads a rock as a spell. Counting it there made `judged-be9d728a-548-s0`
play a Swamp for Sanguinary Priest now and Commander's Sphere plus
Clavileño next turn, over Goldmire Bridge now and Clavileño on curve. A
rock cast now is counted next turn as a source, as `nextTurnMana` counts it.

The suite goes from 908 of 1038 to 909 of 1039 (the new position), none
lost.

Measured 2026-12-21 UTC on develop `eb070c56f` plus the change, the dump
from `work/s82-cards` with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60, both seatings of every deal, Wilson
95% intervals. The mixed tables are #3615 round 12's M1–M8 as explicit
`--tables` lineups.

| run | tables | seeds | games | result | deal pairs (current / other / split) |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-nolandspendrocks` | blc precon, curated C | 91400–91411 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 0 / 0 / 24 |
| against the pin, this change | mixed M1–M8 | 81000–81005 | 96 | 55 / 41, 57.3% (47.3–66.7), Elo +51 | 12 / 5 / 31 |
| against the pin, develop, same deals | mixed M1–M8 | 81000–81005 | 96 | 55 / 41, 57.3% (47.3–66.7), Elo +51 | 12 / 5 / 31 |

The head to head is an exact mirror: the window is rare. The change is
kept for the judged decision it fixes, with no regression in games or the
suite.
