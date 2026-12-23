# The runaway-leader positions (#6985, S75)

judged13 (#3615) did not record its 3-seat deck triples, so its two
runaway-leader windows were first kept as a unit test only. Replaying
every candidate triple and seating at develop `62c8ccc61` (the run's own
head, lockstep, `--block-grace 0`) found both games: seed 27604 is
m3c-tricky-terrain, mono-white-weenie, group-hug, and seed 28102 is
blc-peace-offering, lcc-ahoy-mateys, orzhov-aristocrats, each in that
chair order with no rotation. The decision logs reproduce the issue's
reasons word for word, so the windows were harvested as they were played:

| position | window | accept | reject |
|---|---|---|---|
| `runaway-leader-61e71761-471-s2` | 27604 T5: group-hug at 35, the leader at 40 with 11 power and one untapped 4-power blocker, the trailing seat at 23 | Agitator Ant at the leader | Agitator Ant at the trailing seat |
| `runaway-leader-9cbd63c0-518-s2` | 28102 T6: orzhov-aristocrats at 41, the leader at 36 with 10 power and one untapped 3-power blocker, the trailing seat at 31 | Fractal at the leader | Fractal at the trailing seat |

Both are `multiplayer` / `politics` / `runaway-leader`. Today's heuristic
passes both (`PressRunawayLeader`, #7012). With the switch off it misses
both (`TestRunawayLeaderPositions`). The pin misses the Fractal window.
The suite goes to 903 of 1038, the two new positions, with no other
change.
