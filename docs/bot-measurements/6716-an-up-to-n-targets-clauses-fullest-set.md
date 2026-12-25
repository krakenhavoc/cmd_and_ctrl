# An "up to N targets" clause's fullest set (#6716, S75)

Lord Windgrace's −11 ("Destroy up to six target nonland permanents") was
fired at one permanent in four of the games the heuristic lost to the pin
in [Learning from lost games](3615-learning-from-lost-games.md)
(E 5014 un, E 5015 un, E 5017 un, E 5008 un). The enumerator's cap was
spent on single picks, so no larger set was offered. With
`Config.FullestTargetSets` (bot.md [An "up to N targets" clause's fullest
set](../bot/687-ordering-target-expansion-by-threat.md#an-up-to-n-targets-clauses-fullest-set-6716-s75)) the clause is
also offered its fullest set on each side of the table, and
`TestWindgraceMinusElevenDestroysSixOpposingPermanents` (botarena, on the
real engine and enumerator) has the heuristic fire the −11 at six of twelve
opposing creatures and none of its own. The suite cannot hold the lost
games' windows, since a position freezes the move list it was offered, so
the suite does not change.

Wide tables (jund-landfall holds Windgrace), both seatings, lockstep,
rotation, develop `98c3df32e`, 2026-12-17 UTC, no stalls:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both seatings (current / other) |
|---|---|---:|---|---|---|---|
| head to head against `heuristic-singletargets` | 1000–1031 | 128 (3 draws) | 62 / 63 | 49.6% (41.0–58.2) | −3 (−63 to +58) | 1 / 2 |
| develop against the pin | 1000–1015 | 64 (2 draws) | 34 / 28 | 54.8% (42.5–66.6) | +34 (−52 to +120) | 7 / 4 |
| this change against the pin | 1000–1015 | 64 | 39 / 25 | 60.9% (48.7–71.9) | +77 (−9 to +164) | 10 / 3 |

Eight of the 64 games against the pin changed winner. Neither run can tell
the change from noise. It is kept for the decision it fixes, and because
it removes a move the engine allowed but never offered.
