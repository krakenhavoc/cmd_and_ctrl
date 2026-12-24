# Dire Fleet Daredevil waits for the mana for its spell (#7322)

`Config.CastPickNeedsMana` (`cast_pick.go`) declines the cast of a
permanent whose `casts_this_turn` row would strand the best spell it could
exile. `cast_pick_test.go` holds the issue's window (two lands left after
Cazur), the exact mana count, a Treasure, and three boards with nothing in
reach. OTC 390018's own board does not come up when the deal is replayed,
on this branch or on the older one the rule was first written on, so it is
not a strength position.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-strandpick`, the OTC precon table, both seatings, rotated, lockstep | 390000–390023 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |

The switch changed the Daredevil's cast in 3 of the 24 deals. In 390010 the
bot held it from turn 8 to turn 14 and then cast the Stolen Goods it exiled.
The games cannot tell it from noise. The suite is 2049 of 2502 with no new
miss. **Left:** a spell is read at its printed cost, so with six lands the
issue's Blasphemous Act ({8}{R}, three mana with six creatures out) counts
as out of reach and the Daredevil is still cast.
