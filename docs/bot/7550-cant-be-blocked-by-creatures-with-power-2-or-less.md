# "Can't be blocked by creatures with power 2 or less" (#7550, S75)

`couldBlock` let any untapped creature block Questing Beast, so a swing at a
6-life seat whose creatures all had power 2 or less was priced as chumped by a
1/1 Human. With `Config.ReadBlockerBars` (`blocker_bars.go`) it reads the
view's `cant_be_blocked_by` ([ADR 0045](../decisions/0045-combat-restrictions.md),
amendment of 2026-12-23) and leaves the barred creatures out: a power at most
or at least a number, or greater or less than the attacker's own. Every attack
price, the wide swing, the kill checks and the crack-back read it. A rule about
a colour, a creature type or artifacts is not on the wire yet and is still
missed. `BaselineConfig()` turns it off; `heuristic-blockbarsblind` seats
today's heuristic without it.
