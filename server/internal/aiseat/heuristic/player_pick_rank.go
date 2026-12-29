package heuristic

// player_pick_rank.go is Config.PlayerPickRanksOpponents: a pick of a player
// for harm the bot can't size ("target opponent", "another target player")
// ranks the opponents who don't lead by threat, not by seat.
//
// targetsValue prices such a pick at DamageToPlayer, LeaderBoost times that
// at the threat leader, and the same flat price at every other opponent. When
// the leader is no legal pick, the rest tie, and the tie went to the move
// enumerator's first, the lowest seat. The bot's audit of four-seat
// free-for-all games (#9728) found The Lord of Pain's "deals damage
// equal to that spell's mana value to another target player", with the
// leader the spell's caster and so no legal pick, priced 1.20 at a seat on
// 32 life and 1.20 at one on 18, and going to the first (seed 2799206, turn
// 8). There the first seat also ranked higher by threat, but only by chance.
//
// With the switch each opponent below the leader gets a tiebreak that falls
// with its place in the threat ranking (st.opps, the order leaderBoost's
// leader heads), small enough to decide only a tie: the next most
// threatening opponent takes the harm. The bot and its teammate are never
// ranked.

// playerRankStep is the tiebreak between two neighbouring places in the
// threat ranking: far below any price that differs on purpose.
const playerRankStep = 0.005

// playerPickRank is the tiebreak for a harmful pick of opponent seat.
func (st *state) playerPickRank(cfg Config, seat string) float64 {
	if !cfg.PlayerPickRanksOpponents || seat == st.me || st.mate(seat) {
		return 0
	}
	for i, o := range st.opps {
		if o.ID == seat {
			return playerRankStep * float64(len(st.opps)-1-i)
		}
	}
	return 0
}
