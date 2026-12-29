package heuristic

// answer_threat.go is Config.AnswersByThreat (#9287): the answers that are
// not removal spells boost the seat that is winning, as removal does.
//
// #6719's RemovalByThreat moved LeaderBoost on a removal pick from
// Weights.Threat's leader to the table threat model's (table_threat.go).
// Weights.Threat ranks a seat as a place to point damage and adds a
// premium for life already lost, so its "leader" can be the seat at 8
// life behind a wall of blockers rather than the seat swinging for the
// game. Three other answers kept that leader:
//
//   - a counterspell at a permanent spell (counterThreatOf), and at a
//     reanimation (reanimatedThreat);
//   - a Terastodon-style destroy-for-a-token (destroyForTokenValue).
//
// So the same creature spell was worth up to half again as much to
// counter from the seat closest to dying as from the table leader, the
// opposite of the removal price on the battlefield a moment later. On turn 6
// of game a2a95e9f (seeds 25600300–311), a Sun Titan from a seat that was
// Weights.Threat's leader but not the table's was priced 14.85 to
// counter, and 9.90 with the switch on. With the switch on these use
// removalSeatBoost: the table leader's LeaderBoost, graded by
// GradeLeaderBoost (#7213) when that is on. Damage at a player (burn,
// drains, Curses) keeps Weights.Threat: "who can I kill" is that
// function's question. Two more keep it, on measurement:
//
//   - an attack at a planeswalker (attack_walker.go). With the table
//     leader's graded boost, Yuriko's attack went at Nissa for 1 loyalty
//     instead of at an open player for her reveal trigger
//     (judged-02a5dffd-1664-s1, a new strength-suite miss);
//   - graveyard denial for spare mana (mana_sink.go): there the boost
//     decides whether the mana is used at all, not where it goes, and in
//     24 replayed games it only turned a growing Lion Sash's activation
//     into a pass.

// answerBoost is LeaderBoost for an answer at something seat controls.
func (st *state) answerBoost(cfg Config, seat string) float64 {
	if !cfg.AnswersByThreat {
		return st.leaderBoost(cfg, seat) * st.starAllyShare(cfg, seat)
	}
	return st.removalSeatBoost(cfg, seat)
}
