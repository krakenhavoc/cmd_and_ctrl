# Five-land, two-spell keeps on the free mulligan: shipping them doesn't win more (#9936, S75)

No change, so no switch. This is the counterfactual that bot298's mulligan
audit asked for (#3615, round 11). On the free mulligan the heuristic keeps
five lands and two spells whenever one of the two is castable by turn four
(`KeepFloodNeedsCast`, #7480). In the audit, 1 of 8 such keeps won. The
question was whether shipping them wins more.

**Method.** `TestMulliganAudit` (`internal/botarena/mullaudit_internal_test.go`)
on develop `fbb733bd6`, all-heuristic, lockstep, rotation, turn budget 60, on
every precon, curated and wide table. Each five-land, two-spell keep of a
seven-card hand on the free mulligan was replayed with the same seed and
seating, with that one seat forced to mulligan at that window
(`MULLAUDIT_JOBS=<table>:<game>:<pos>:0:mulligan`). Lockstep makes the game
identical up to that window, so each pair compares the same hand kept and
shipped. The rows are bot298's eight keeps (seeds 298000–308003, base games
replayed on this develop and unchanged) and eleven more from a new base run
(`MULLAUDIT_SEED=310000 MULLAUDIT_GAMES=4`, 44 games, 176 seats).

| seed, seat | deck | kept (base) won | shipped (counterfactual) won | mulligans taken in cf | casts own turns 1–4: kept / shipped |
|---|---|---|---|---:|---|
| 301001 s0 | otc-quick-draw | no | no | 1 | 4 / 3 |
| 306001 s3 | orzhov-aristocrats | no | no | 2 | 2 / 3 |
| 304001 s0 | mono-black-aristocrats | no | no | 1 | 3 / 2 |
| 301003 s1 | otc-grand-larceny | no | no | 1 | 2 / 5 |
| 305003 s1 | boros-voltron | yes | yes | 1 | 1 / 3 |
| 308002 s2 | jund-landfall | no | no | 1 | 3 / 6 |
| 304003 s3 | mono-red-aggro | no | no | 1 | 3 / 4 |
| 306003 s3 | mono-blue-artifacts | no | yes | 1 | 3 / 6 |
| 316000 s0 | mono-red-aggro | no | no | 1 | 3 / 5 |
| 312001 s2 | mkc-deep-clue-sea | no | no | 1 | 5 / 2 |
| 316000 s3 | mono-black-aristocrats | no | no | 2 | 3 / 1 |
| 316001 s1 | mono-red-aggro | no | no | 2 | 3 / 4 |
| 319001 s0 | mardu-vampires | no | no | 1 | 4 / 3 |
| 320000 s1 | atraxa-superfriends | yes | yes | 1 | 2 / 5 |
| 318002 s1 | gruul-counters | no | no | 1 | 3 / 2 |
| 310003 s0 | blc-family-matters | yes | no | 1 | 2 / 3 |
| 318003 s3 | mono-blue-artifacts | no | no | 1 | 4 / 4 |
| 316002 s0 | esper-control | no | yes | 1 | 2 / 4 |
| 320003 s2 | dimir-ninjas | no | no | 1 | 4 / 4 |

| | pairs | won | share (Wilson 95%) |
|---|---:|---:|---|
| kept (today) | 19 | 3 | 16% (6–38%) |
| shipped (counterfactual) | 19 | 4 | 21% (9–43%) |

Pairs where only one choice won: kept 1 (310003 s0), shipped 2 (306003 s3,
316002 s0). Both won 2 and neither won 14. A four-seat game's null is 25%,
and both sides sit below it with overlapping intervals. One discordant pair
either way is noise (a sign test on 1 against 2 is nowhere near
significant). Shipping did cast more early: 3.63 against 2.95 spells on own
turns 1–4, but that didn't turn into more wins. In three pairs the
mulligan led to a second one.

For context, the new base run's keeps by land count (seat records, free
mulligan): two lands won 15 of 49, three 13 of 52, four 2 of 20, five 2
of 11.

**Result.** The counterfactual doesn't show that shipping these hands wins
more, so `KeepFloodNeedsCast` stays as it is and no switch is added. A
rule would need roughly ten times the pairs to find a difference of the
size the audit hinted at. The games can't separate a slow keep from a slow
deck: seven of the 19 rows are decks that lose most games from any hand
(mono-red-aggro, mono-black-aristocrats, mono-blue-artifacts).
