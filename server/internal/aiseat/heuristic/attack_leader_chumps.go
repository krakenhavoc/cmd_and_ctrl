package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_leader_chumps.go — #7943: the table leader's seat is priced
// past the open-seat rule when its blockers could only chump.
//
// #6609's open-seat rule (blockedWhileOpen) drops an attack at a seat
// that can block while another seat is open, because the blocking seat
// gets a free choice: trade, chump or take it. Where none of its
// untapped blockers kills the attacker there is no trade to choose. It
// chumps or takes the damage, and the attack's own price counts both
// ("blockers can't profit", or "gang-blocked at a loss" when a pair
// does kill it). A politics audit of 40 four-seat games (bot70) found
// 14 windows where the bot's price at the leader was +2–3, past a few
// 1/1 tokens at threat ×1.3–1.5, and it sent the attacker at an open
// trailing seat for +0.3–1.3. The leader won 9 of those games.
// #6985's PressRunawayLeader lifts the rule only for a leader with
// twice the next seat's board power.
//
// With Config.LeaderPastChumps, an attack at the threat model's leader
// (with a threat scale above 1) by an attacker that each of its untapped
// blockers could only chump (it dies and the attacker lives) is priced
// like any other; the prices choose the
// seat, so an open seat still wins when it is worth more.

// leaderPastChumps reports whether the attack sends atk at the table
// leader, seat, where each untapped blocker could only chump it.
func (p *Policy) leaderPastChumps(st *state, seat string, atk *protocol.CardView) bool {
	if !p.cfg.LeaderPastChumps || atk == nil {
		return false
	}
	t := st.table()
	if len(t.Ranked) < 2 {
		return false
	}
	if l := t.Leader(); l == nil || l.ID != seat {
		return false
	}
	if st.threatDamageScale(seat) <= 1 {
		return false
	}
	def := st.evals[seat]
	if def == nil || def.Life <= 0 || def.CantLoseLife || def.NoDamage {
		return false
	}
	return onlyChumpsAt(st, seat, atk)
}

// onlyChumpsAt reports whether every untapped creature of seat's that
// could block atk dies blocking it and does not kill it. A blocker that
// survives (a 1/4 in front of a 3/3) walls the attack for free, which
// is the case #6609's rule is for.
func onlyChumpsAt(st *state, seat string, atk *protocol.CardView) bool {
	for _, b := range defenderBlockers(st, seat) {
		if !couldBlock(st, seat, atk, b) {
			continue
		}
		if kills(b, atk) || !kills(atk, b) {
			return false
		}
	}
	return true
}
