# The race stops once it qualifies (#6597, S75)

`RaceEndsSoonest` ranks the swings that race by how soon they end the
game and then by the damage the defender cannot avoid now. Every small
creature added makes NOW a point or two bigger, so the race sent them
all, and the defender's untapped creatures ate the ones they kill and
survive: eight 1/1 Soldiers went with a Sphinx and Y'shtola at a seat
on 14 behind two 2/2s and a 1/2, and three died for nothing, when the
Sphinx and Y'shtola raced alone (6 now + 8 next turn).

With `Config.RaceSparesFreeKills` (on), a third key sits between the
two (`swingKey.lost`): the free kills the swing offers, counted as
the most of its attackers the defender can block at once, each with an
untapped creature that kills it and lives (`freeLosses`, a matching
over `soloExchange`). Of two swings that end the game as soon, the one
that gives away fewer goes. It asks what the defender can do rather
than what blockToSurvive guessed, because the defender's own blocks
take every free kill: the guess traded a 3/1 for a Tireless Provisioner
that a 2/4 then ate. `BaselineConfig()` turns it off;
`heuristic-racespendsfree` seats today's heuristic with it off.
