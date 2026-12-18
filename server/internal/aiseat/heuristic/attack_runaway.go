package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_runaway.go — #6985: a runaway leader is attacked, not ignored.
//
// #3615's round-13 judged study (judged13) found the bot spending its
// attack on a trailing seat, killing no one, while one opponent ran away
// with the game: on its 3-seat tables the leader went on to win 75 of
// the 119 such windows, against 26 of the 90 where the bot attacked the
// leader. Two rows never weighed the leader at all:
//
//   - blockedWhileOpen (#6609) drops every attack at a seat that can
//     block the attacker while another seat is open to it, so the
//     leader's threat scale (up to ×1.5) was never priced, and the
//     trailing seat's ×0.5–0.73 still cleared the bar;
//   - the attrition plan (#1548, openSeatsFirst) ranks seats by how soon
//     a line of even trades races them, never by who is winning.
//
// With Config.PressRunawayLeader, when one opponent's board power is at
// least RunawayLeaderPower and at least max(2×, +8) the next opponent's,
// and some attacker that may go at it survives any one of its untapped
// blockers, that seat is the runaway leader:
//
//   - an attack at it by such an attacker competes on price even though
//     another seat is open (the attacker loses nothing to a block, so the
//     open door buys nothing the leader's seat does not);
//   - the attrition plan is not sent at any other seat: a slow line at a
//     trailing seat is the mistake, and the per-attacker prices decide;
//   - a two-turn race (a kill next turn) keeps its priority, as a kill
//     this turn does, but of two races that end as soon, the one at the
//     leader is sent.

// runawayLeader is the opponent the bot should press (see above), or ""
// when there is none.
func (p *Policy) runawayLeader(st *state, moves []legal.Move) string {
	if !p.cfg.PressRunawayLeader {
		return ""
	}
	if st.leaderMemo != nil {
		return *st.leaderMemo
	}
	id := p.findRunawayLeader(st, moves)
	st.leaderMemo = &id
	return id
}

func (p *Policy) findRunawayLeader(st *state, moves []legal.Move) string {
	t := st.table()
	if len(t.Ranked) < 2 {
		return ""
	}
	var lead, next *SeatThreat
	for _, o := range t.Ranked {
		switch {
		case lead == nil || o.Power > lead.Power:
			lead, next = o, lead
		case next == nil || o.Power > next.Power:
			next = o
		}
	}
	if lead == nil || next == nil || lead.Power < p.cfg.RunawayLeaderPower || lead.Power < max(2*next.Power, next.Power+8) {
		return ""
	}
	def := st.evals[lead.ID]
	if def == nil || def.Life <= 0 || def.CantLoseLife || def.NoDamage {
		return ""
	}
	found := false
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		if ap.Target != lead.ID {
			continue
		}
		atk := st.bf[ap.Attacker]
		if atk == nil {
			continue
		}
		if survivesEveryBlocker(st, lead.ID, atk) {
			found = true
			break
		}
	}
	if !found {
		return ""
	}
	return lead.ID
}

// survivesEveryBlocker reports whether atk lives through a block by any
// one untapped creature of seat's that could block it.
func survivesEveryBlocker(st *state, seat string, atk *protocol.CardView) bool {
	for _, b := range defenderBlockers(st, seat) {
		if couldBlock(st, seat, atk, b) && kills(b, atk) {
			return false
		}
	}
	return true
}
