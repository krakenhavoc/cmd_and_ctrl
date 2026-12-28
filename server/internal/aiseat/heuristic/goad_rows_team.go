package heuristic

// goad_rows_team.go is #9688's Config.GoadRowsReadTeams: a goad-only
// activated row (goad_rows.go, #7627) at a table where the bot has a
// teammate.
//
// goadPickValue priced a goad by the blocker it taps and by the attack it
// turns away, "when another opponent is there to take it", and it skipped
// only the bot's own creatures. #8731 (goad_teammate.go) taught the goad
// and suspect picks of a spell that the teammate's creature never attacks
// the bot (CR 102.3), but the row path kept the free-for-all reading. At
// a Two-Headed Giant table, Laurine, the Diversion sacrificed Talisman of
// Indulgence and paid {2} to goad the teammate's Lamentation, then a
// Treasure to goad an Overseer of the Damned that had become the
// teammate's (judged120, seed 12012601, turns 8 and 10). Each made the
// team's own creature attack each combat, which only keeps it from
// blocking.
//
// With the switch on and a teammate at the table:
//
//   - a pick at the teammate's creature is worth nothing;
//   - the turned-away share counts only when the creature's controller can
//     attack someone off the bot's team (attackableBy, as team_mass_goad.go
//     reads a mass goad). At 2HG an opponent's goaded creature can attack
//     only the bot and its teammate, who share one life (CR 810.4, 810.9),
//     so the goad turns no attack away from the team and keeps only the
//     share of the blocker it taps.

// goadOffTeam is how many players the creatures of seat id can attack
// that are neither the bot nor its teammates.
func (st *state) goadOffTeam(id string) int {
	n := 0
	for _, s := range st.attackableBy(id) {
		if s != st.me && !st.mate(s) {
			n++
		}
	}
	return n
}
