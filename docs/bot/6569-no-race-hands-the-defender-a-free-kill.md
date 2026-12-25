# No race hands the defender a free kill (#6569, S75)

A race that does not kill this turn counts every attacker the
defender's block kills as dead for NEXT. So a swing could qualify on
NEXT alone, the rest of the board being lethal next turn, while the
attacker it sent went into a blocker that kills it and lives. A 4/4
Zombie attacked into an untapped 4/6 Consecrated Sphinx on "0 now + 46
next turn": the Zombie dealt nothing and was lost.

With `Config.RaceRefusesFreeKills` (on), the race and the attrition
horizon turn down a swing that does not kill now and sends a new
attacker into such a block (blockToSurvive's answer kills it, and none
of the creatures blocking it dies) when the swing without it connects
for as much now (`givesFreeKill`). An attacker that draws the free
block so that the rest connects is still sent, as #2310's commander and
two Bears are. The
ordinary attack price then decides that attacker, which prices the
Sphinx's block as the loss it is. A swing that kills now is the all-in,
which may spend a creature to draw a block. `BaselineConfig()` turns it
off; `heuristic-racefreekills` seats today's heuristic with it off.
