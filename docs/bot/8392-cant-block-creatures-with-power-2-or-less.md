# "Can't block creatures with power 2 or less" (#8392, S75)

The blocker's side of [#7550](7550-cant-be-blocked-by-creatures-with-power-2-or-less.md).
Sidar Kondo of Jamuraa says "creatures your opponents control without flying
or reach can't block creatures with power 2 or less". The rule was a closure
the view never carried, so `couldBlock` counted every opposing ground
creature as a blocker of a 1/1 token, and the Sidar seat kept its tokens
home. With `Config.ReadAttackerBars` (`blocker_bars.go`) it reads the view's
`cant_block_attackers` ([ADR 0045](../decisions/0045-combat-restrictions.md),
amendment of 2026-12-26) on the blocker and leaves out a pair the rule
refuses, by the attacker's power in the view it is given. Ironclaw Orcs'
"can't block creatures with power 2 or greater" and the other own-rule
comparisons of power are read the same way. "It can block only creatures
with flying" is not on the wire yet and is still missed. `BaselineConfig()`
turns it off; `heuristic-attackbarsblind` seats today's heuristic without
it.
