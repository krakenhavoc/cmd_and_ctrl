# A kill priced less what the victim's own death makes (#6917, S75)

`Config.PriceVictimDies` and `Config.PriceCountedTokens` (bot.md [A kill
priced less what the victim's own death makes](../bot.md#a-kill-priced-less-what-the-victims-own-death-makes-6917-s75)).
The rest of #6917: Feed the Swarm on Elenda at 24 power (D 13005 ns),
Generous Gift on a five-counter Hangarback Walker over Mycoloth (C 13017
ns), and Wurmcoil Engine the top pick of one-for-one destroy removal in
six of six games of round 12's judged study. Hangarback Walker, Elenda and
Wurmcoil Engine now declare their `self_dies` tokens (the new
`tokens_counted` for a count off the source), and Twitching Doll's
sacrifice row its Spider per counter (#6665). `victim_dies_test.go` pins
the three removal picks and the Doll. Two hand-built strength positions,
`victim-dies-elenda-s0` and `victim-dies-hangarback-s0` (the D 13005 ns
and C 13017 ns boards), pass; develop and the pin miss both.

Measured on develop `e668d7687` plus the change, 2026-12-18 UTC, the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60:

| run | tables | seeds | games | result | deal pairs won both ways |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-novictimdies` | all (A–E) | 61000–61007 | 80 | 40 / 38, 51.3% (40.4–62.1), Elo +9 (−68 to +85) | 2 current, 1 other, 37 split |
| against the pin | mixed M1–M8 | 64000–64003 | 64 | 43 / 21, 67.2% (55.0–77.4), Elo +124 (+35 to +214) | 14 current, 3 pinned, 15 split |
| against the pin, develop `e668d7687`, same deals | mixed M1–M8 | 64000–64003 | 64 | 44 / 20, 68.8% (56.6–78.8), Elo +137 (+46 to +228) | 14 current, 2 pinned, 16 split |
| strength suite | | | 1,024 positions | 872 (+2, the new positions; no new miss), the pin 450 | |

Two games of 80 stalled (table E seed 61003, both seatings); the same
deal stalls with both seats at `heuristic-novictimdies`, so it is not
this change. Against the pin the change flipped one game of 64 from
develop (M3 seed 64002, chairs not swapped, lost at turn 18 where develop
won at 17), within noise. Head to head it is within noise too; kept for
the decisions it fixes, with no regression in the suite.
