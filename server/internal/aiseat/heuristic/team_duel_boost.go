package heuristic

// team_duel_boost.go is Config.TeamDuelBoost (#9871): at a Two-Headed
// Giant table the opposing team is one opponent, so a payoff aimed at
// either of its players gets the duel's LeaderBoost.
//
// LeaderBoost (leaderBoost, moves.go) and RemovalByThreat's graded boost
// (removalBoost, removal_threat.go) single out one opponent: at a
// free-for-all table, what the bot spends on the seat closest to winning
// is worth more than what it spends on a seat behind, which a third
// player would otherwise thank it for. At 2HG there is no third player.
// The two opponents win and lose together (CR 810.1), their damage comes
// off one shared life (CR 810.9), and they attack together (CR 805.10a),
// so a 6/6 of the player the threat model ranks second hits the bot's
// team as hard as a 6/6 of the first. Graded against each other, the
// opposing teammates drew the boost by up to two to one: a "runaway"
// teammate's 4/4 was removed over the other's 6/6, the same counterspell
// was worth half as much against one as against the other, and a face
// burn at one was worth more than the same burn at the other, though
// both come off the one life.
//
// With the switch on and every live opponent on one team
// (teamOpponents, teams_play.go), both get LeaderBoost, as the one
// opponent of a duel does (TestLeaderGradeDuelAndCap). Free-for-all,
// Archenemy and Emperor tables are unchanged.

// teamDuelBoost reports the boost for a payoff at seat under
// Config.TeamDuelBoost, and whether it applies.
func (st *state) teamDuelBoost(cfg Config, seat string) (float64, bool) {
	if !cfg.TeamDuelBoost || seat == "" || seat == st.me || !st.teamOpponents() || !st.isOpponent(seat) {
		return 0, false
	}
	return cfg.LeaderBoost, true
}
