package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_team_kill.go is #10054's Config.SweepKeepsTeamKill: at a team
// table, a sweep that takes the creatures the team's next swing needs to
// kill the last opposing team.
//
// Emperor, seed 15831105 round 14 (seq 6516): the bot was its team's
// emperor on 44 life with one creature. Its general held 23 creatures, and
// the other team was down to its emperor, on 10 life with 10 creatures.
// The general's turn came next, before the other emperor's, and its swing
// put 30 past those blockers. The bot cast Wakening Sun's Avatar at +70.02
// ("destroy all non-Dinosaur creatures"), which took 22 of the general's
// creatures with the 10. sweepValueFor charged the general's board, but an
// emperor's strength counts EmperorWeight times (emperor.go), so the other
// emperor's board outweighed the general's two to one. The game went on two
// more rounds.
//
// With the switch on, when the team's next swing kills a seat whose death
// ends the other team (an emperor, or any player of a team that shares its
// life), as the board stands, and the sweep's deaths leave it short, the
// sweep is charged what it takes from the opponents' boards (its
// sweepValue, when positive) plus LethalBonus: a board taken from a team
// that loses next turn anyway is worth nothing, and the kill is lost. A
// swing counts the creatures of the bot's team whose turn comes before
// that seat's next one, at an Emperor table only a player seated next to
// it (CR 809.3c), and only those that can attack then. Off (the baseline and
// `heuristic-without:SweepKeepsTeamKill`) it is priced as before.

// sweepBreaksTeamKillCost is the charge, and the reason's note.
func (p *Policy) sweepBreaksTeamKillCost(st *state, sweeps []protocol.SweepView, x int, spares map[string]bool) (float64, string) {
	if !p.cfg.SweepKeepsTeamKill || !p.cfg.PriceSweeps || len(sweeps) == 0 || st.view == nil || len(st.mates) == 0 {
		return 0, ""
	}
	def := st.lastTeamKill()
	if def == nil {
		return 0, ""
	}
	attackers := st.teamSwingBefore(def.ID)
	if len(attackers) == 0 {
		return 0, ""
	}
	gone := func(c *protocol.CardView) bool {
		if spares[c.InstanceID] {
			return false
		}
		for i := range sweeps {
			if st.sweepShare(c, &sweeps[i], x) >= 1 {
				return true
			}
		}
		return false
	}
	if declaredDamage(st, def.ID, attackers, false, nil) < def.Life || declaredDamage(st, def.ID, attackers, false, gone) >= def.Life {
		return 0, ""
	}
	return max(0, p.sweepValue(st, sweeps, x, spares)) + p.cfg.LethalBonus, " (it takes the creatures my team's next swing kills with)"
}

// lastTeamKill is the opposing seat whose death ends the last team still
// against the bot's: the one emperor left among the opponents at an Emperor
// table, or the one opposing team's player with the least life when the
// teams share life (Two-Headed Giant, CR 810.4). Nil when more than one
// opposing team is in the game, or the seat can't lose life.
func (st *state) lastTeamKill() *SeatEval {
	var team int
	var def *SeatEval
	emperors := emperorTable(st.view)
	for _, id := range st.order {
		e := st.evals[id]
		if id == st.me || st.mate(id) || e == nil || e.Eliminated {
			continue
		}
		t := st.teams[id]
		if t == 0 || (team != 0 && t != team) {
			return nil
		}
		team = t
		s := st.seatByID(id)
		switch {
		case emperors:
			if s == nil || !s.Emperor {
				continue
			}
		case !st.sharedTeams:
			return nil
		}
		if def == nil || e.Life < def.Life {
			def = e
		}
	}
	if def == nil || def.Life <= 0 || def.CantLoseLife {
		return nil
	}
	return def
}

// teamSwingBefore is the creatures of the bot's team that can attack seat
// def before def's next turn: the active player's, if it is the team's
// and its combat is still to come, untapped and able to attack now; then
// every later teammate's (and the bot's) up to def's turn, which untap
// first. At an Emperor table a seat not next to def adds none (CR 809.3c).
func (st *state) teamSwingBefore(def string) []*protocol.CardView {
	seats := st.view.Seats
	active := st.view.Turn.ActiveSeat
	if active < 0 || active >= len(seats) {
		return nil
	}
	defTeam := st.teams[def]
	emperors := emperorTable(st.view)
	var out []*protocol.CardView
	for k := 0; k < len(seats); k++ {
		s := &seats[(active+k)%len(seats)]
		if s.Eliminated {
			continue
		}
		if s.ID == def || (defTeam != 0 && st.teams[s.ID] == defTeam) {
			if k == 0 {
				continue // the other team's turn now: the team swings next
			}
			break
		}
		if !st.ally(s.ID) || (emperors && !seatedNextTo(st.view, s.ID, def)) {
			continue
		}
		now := k == 0
		if now && !beforeCombat(st.step) {
			continue
		}
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller != s.ID || !isCreature(c) || combatPower(c) <= 0 ||
				hasKeyword(c, "defender") || hasRestriction(c, "cant_attack") {
				continue
			}
			if now && (c.Tapped || sickToAttack(c)) {
				continue
			}
			out = append(out, c)
		}
	}
	return out
}

// beforeCombat reports whether step comes before the turn's attack.
func beforeCombat(step string) bool {
	switch step {
	case "untap", "upkeep", "draw", "precombat_main", "begin_combat":
		return true
	}
	return false
}
