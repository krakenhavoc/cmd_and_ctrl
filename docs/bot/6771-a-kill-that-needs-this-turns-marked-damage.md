# A kill that needs this turn's marked damage (#6771, S75)

Held instant removal waits for an opponent's turn (above), and the kill
test reads the damage marked on a creature. Marked damage is removed in
the cleanup step (CR 514.2), so the kill a held Lightning Bolt was priced
for is gone before the hold lets it go: Bite Down put 3 on Sun Titan, the
bot held Bolt (priced 9.49 at the Titan) and cast Evolution Witness. With
`Config.ReleaseMarkedKills` (on, `marked_damage.go`) a declared damage
pick that kills its creature only with the damage already marked is not
held. `BaselineConfig()` turns it off; `heuristic-holdmarked` seats
today's heuristic without it.
