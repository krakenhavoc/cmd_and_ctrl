# One all-in at a time, and no overkill (#3615, S75)

`lethalPush` asks of every opponent whether everything the bot could
still send would kill it, and each attacker at a seat that answers yes
earns `LethalBonus`. At a four-player table that sent the whole team:
the bonus stayed on after the attackers already declared had made the
kill sure, so four creatures with 29 power went at a seat on 6 that the
three fliers alone killed, and the bot, on 8, died to the crack-back
its ground creature would have blocked. When two seats could each be
killed by the whole team, both were offered the bonus and the attackers
went wherever each priced best.

With `Config.TrimLethalPush` (`lethal_push.go`), a seat that the
attackers already declared at it kill on their own, blocked as well as
it can block them (the same matching), is secured: no more attackers
go at it, and it leaves the push. Of the seats still in the push one is
kept, the one with the least life left once the attackers already at it
connect (the highest threat on a tie), since that kill needs the fewest
of what is left. What is left after the kill is priced as an ordinary
attack, so the reserve below `ReserveLife` applies to it again, and
because `lethalPush` counts only creatures not yet declared, a second
kill in the same turn is still found. While any seat is secured the
two-turn race and the attrition horizon stay out of it, as they do
while a push is on. `heuristic-nolethaltrim` turns it off in the arena;
`BaselineConfig` leaves it off.

With `Config.TrimCountsLethalCombat` (#7150) and `SearchLethal`, the damage
already declared is counted as the kill check counts it (`lethalCombat`): a
double striker twice, protection from a blocker's colour, and the attack's own
triggers. Before, a 3/2 double striker at a seat on 6 counted 3, so the seat
was never secured and the rest of the team followed it. Off in
`BaselineConfig`.
