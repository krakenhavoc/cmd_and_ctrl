# A wipe in the plan (#6710, S75)

Two of the 100 games the heuristic lost to the pin in #3615's lost-games
pass (see [Learning from lost games](3615-learning-from-lost-games.md))
turned on a turn plan that lost its wipe. In A 5015, Mulldrifter was cast
before its own Damnation. In A 5020, the two-turn rock comparison put
Damnation off a turn for Solemn Simulacrum, against six Goblins and
Purphoros. `Config.PlanKeepsSweeps` (bot.md [A wipe in the
plan](../bot.md#a-wipe-in-the-plan-6710-s75)) fixes both. The two windows are
judged positions `judged-0e2bbafc-2463-s1` and `judged-9a2bf9a0-1374-s3`:
develop misses both, and the change passes both. The suite goes from 518 of
566 to 520 of 568, with no new miss.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-nosweepplan`, curated | 1000–1031 | 192 | 96 / 96, 50.0% (43.0–57.0), Elo +0 (−49 to +49) | 0 / 0, 96 split |
| `boteval strength` against the pin, curated, develop `800e46342` | 1000–1023 | 144 | 84 / 60, 58.3% (50.2–66.1), Elo +58 (+1 to +116) | 19 / 7 |
| the same with this change | 1000–1023 | 144 | 84 / 60, identical: no game's winner moved | 19 / 7 |

A wipe with a drawing body, or a rock against a wipe, is a rare window, so
the games cannot see the change. It is kept for the decision it fixes.
