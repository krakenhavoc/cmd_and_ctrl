package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// team_last_chance.go is Config.TeamLastChance (#9575): the two attack rules
// for a bot that dies on the next swing whatever it keeps home, at a
// Two-Headed Giant table.
//
// deadAnywayAttack (dead_anyway.go) and doomedAtHome (home_worth.go) ask for
// one opponent left, because with more nobody knows whose creatures come at
// the bot. An opposing team is two opponents, so neither rule ever ran at a
// Two-Headed Giant table. But that team attacks together, at one life total
// (CR 805.10a, 810.9), and has one life total itself. In seed 9510060, turn
// 10, a team on 6 life had 26 power attacking 15 life, kept Malcolm, a 4/4
// flier, home and died to about 28 power coming back.
//
// With the switch on, an opposing team (teamOpponents) is the one opponent:
//
//   - the swing is the attackers the bot's team has declared at either of
//     them, the ones the bot can still send, and the teammate's undeclared
//     ones only when the bot may count on them (mateSwing, mateJoins) and
//     the teammate has not finished declaring;
//   - doomedAtHome reads both opponents' creatures as one attack, against
//     both teammates' blockers (CR 805.10d), those the teammate has the open
//     mana to cast included. It still errs toward "not doomed".
//
// crackBackKillers already reads the team's one swing (teams_play.go). With
// one opponent left both rules read exactly what they did.

// lastOpponents is the opponents the bot's last chance is aimed at: the only
// one left, or under the switch both players of the one team left. Nil when
// there is another player whom the next swing could go at.
func (p *Policy) lastOpponents(st *state) []*SeatEval {
	if len(st.opps) == 1 || (p.cfg.TeamLastChance && st.teamOpponents()) {
		return st.opps
	}
	return nil
}

// hittable is defs less those no damage reaches, or nil when one of them
// can't lose life: the total they share then doesn't move.
func hittable(defs []*SeatEval) []*SeatEval {
	var out []*SeatEval
	for _, d := range defs {
		if d.CantLoseLife {
			return nil
		}
		if !d.NoDamage {
			out = append(out, d)
		}
	}
	return out
}

// isSeat reports whether id is one of defs.
func isSeat(defs []*SeatEval, id string) bool {
	for _, d := range defs {
		if d.ID == id {
			return true
		}
	}
	return false
}

// mateSwingPower is the power the teammate adds to a swing at defs: its
// attackers declared at them, and those the bot may count on to join. 0
// unless defs is the opposing team.
func (st *state) mateSwingPower(defs []*SeatEval) int {
	if !st.teamOpponents() || len(defs) == 0 {
		return 0
	}
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if st.mate(c.Controller) && isCreature(c) && isSeat(defs, c.AttackingTarget) {
			n += max(combatPower(c), 0)
		}
	}
	if st.mateDeclared() {
		return n
	}
	for _, c := range st.mateSwing() {
		n += combatPower(c)
	}
	return n
}

// mateDeclared reports whether the teammate's attack declaration is over. The
// active seat declares first and its pass hands the team's one declaration to
// the other player (CR 805.10b), so a bot that isn't the active seat has seen
// all its teammate sends.
func (st *state) mateDeclared() bool {
	as := st.view.Turn.ActiveSeat
	return st.step == "declare_attackers" && as >= 0 && as < len(st.view.Seats) && st.mate(st.view.Seats[as].ID)
}

// mateStandsHome is what doomedAtHome counts beside the bot's own blockers:
// the teammate's creatures that are untapped or attacking now, and the
// creature cards its open mana casts. Nil unless st.teamOpponents().
func (st *state) mateStandsHome() []*protocol.CardView {
	if !st.teamOpponents() {
		return nil
	}
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if st.mate(c.Controller) && isCreature(c) && (!c.Tapped || c.AttackingTarget != "") && !st.leavesHome(c) {
			out = append(out, c)
		}
	}
	for id := range st.mates {
		s, e := st.seatByID(id), st.evals[id]
		if s == nil || e == nil {
			continue
		}
		for i := range s.Hand.Cards {
			// A team sees its hands (CR 810.5).
			if c := &s.Hand.Cards[i]; isCreature(c) && manaValue(c.ManaCost, 0) <= e.UntappedMana {
				out = append(out, c)
			}
		}
	}
	return out
}
