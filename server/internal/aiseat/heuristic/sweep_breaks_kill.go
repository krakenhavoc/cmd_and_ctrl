package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_breaks_kill.go is data145's Config.SweepKeepsDeclaredKill (#9876):
// a sweep cast in the bot's own combat, once its attack is declared, that
// takes an attacker the declared swing needs to kill the seat it attacks.
//
// Seed 14510602, round 11: seat 0 swung Ulalek (2/5), Eternal Witness
// (2/1), Oblivion Sower (5/8) and Cayth (4/4) at a seat on 12 life with no
// creatures, 13 into an empty board. Still in declare attackers it cast
// Kozilek's Return (+1.70) for the opponents' small creatures. The 2
// damage also killed its own attacking Eternal Witness, 11 got through and
// the defender lived on 1. sweepValueFor charges the Witness as a 2/1 off
// the bot's board, not as the creature that made the swing lethal.
//
// With the switch on, a sweep cast between the declaration of the bot's
// attack and combat damage is charged LethalBonus for each seat the
// declared attack kills as the board stands and no longer kills once the
// creatures the sweep removes whole are gone, the bot's attackers and the
// defender's blockers alike. A sweep that leaves the kill alone, or that
// opens it by removing the blocker, is priced as before. Off (the baseline
// and `heuristic-without:SweepKeepsDeclaredKill`) the sweep is priced by
// the boards it takes, as at any other time.

// sweepBreaksKillCost is LethalBonus for each seat the bot's declared
// attack stops killing when sweeps resolve now, and the reason's note.
//
// #10079 (sweep_kill_blockers.go): it also carries LethalBonus for a sweep
// that opens the next lethal swing at the bot by taking its blockers.
func (p *Policy) sweepBreaksKillCost(st *state, sweeps []protocol.SweepView, x int, spares map[string]bool) (float64, string) {
	// #10054 (sweep_team_kill.go): the kill the team's next swing has.
	if c, why := p.sweepBreaksTeamKillCost(st, sweeps, x, spares); c > 0 {
		return c, why
	}
	cost, why := p.declaredKillCost(st, sweeps, x, spares)
	if oc, owhy := p.sweepOpensKillCost(st, sweeps, x, spares); oc > 0 {
		cost += oc
		why += owhy
	}
	return cost, why
}

// declaredKillCost is sweepBreaksKillCost's own part (#9876).
func (p *Policy) declaredKillCost(st *state, sweeps []protocol.SweepView, x int, spares map[string]bool) (float64, string) {
	if !p.cfg.SweepKeepsDeclaredKill || !p.cfg.PriceSweeps || len(sweeps) == 0 || st.view == nil || !st.myTurn {
		return 0, ""
	}
	blocked := false
	switch st.step {
	case "declare_attackers":
	case "declare_blockers":
		blocked = true
	default:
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
	byTarget := map[string][]*protocol.CardView{}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.AttackingTarget == "" {
			continue
		}
		if e := st.evals[c.AttackingTarget]; e == nil || e.Eliminated || c.AttackingTarget == st.me {
			continue
		}
		byTarget[c.AttackingTarget] = append(byTarget[c.AttackingTarget], c)
	}
	cost := 0.0
	for seat, attackers := range byTarget {
		e := st.evals[seat]
		if e.CantLoseLife || e.Life <= 0 {
			continue
		}
		before := declaredDamage(st, seat, attackers, blocked, nil)
		if before < e.Life {
			continue
		}
		if declaredDamage(st, seat, attackers, blocked, gone) < e.Life {
			cost += p.cfg.LethalBonus
		}
	}
	if cost == 0 {
		return 0, ""
	}
	return cost, " (it kills an attacker my declared kill needs)"
}

// declaredDamage is the damage the bot's attackers at seat deal it: with
// blocks declared, the ones no creature blocks; before, the ones seat's
// untapped creatures can't stop. With gone, the creatures it names are
// off the battlefield first: a blocker that dies leaves its attacker
// blocked, so it deals no damage then either.
func declaredDamage(st *state, seat string, attackers []*protocol.CardView, blocked bool, gone func(*protocol.CardView) bool) int {
	out := func(c *protocol.CardView) bool { return gone != nil && gone(c) }
	var left []*protocol.CardView
	for _, a := range attackers {
		if !out(a) {
			left = append(left, a)
		}
	}
	var through []*protocol.CardView
	if blocked {
		isBlocked := map[string]bool{}
		for i := range st.view.Battlefield.Cards {
			b := &st.view.Battlefield.Cards[i]
			if b.BlockingTarget != "" {
				isBlocked[b.BlockingTarget] = true
			}
			for _, t := range b.BlockingTargets {
				isBlocked[t] = true
			}
		}
		for _, a := range left {
			if !isBlocked[a.InstanceID] {
				through = append(through, a)
			}
		}
	} else {
		var blockers []*protocol.CardView
		for _, b := range defenderBlockers(st, seat) {
			if !out(b) {
				blockers = append(blockers, b)
			}
		}
		weight := func(a *protocol.CardView) float64 { return float64(combatPower(a)) }
		through = unblockedAt(st, seat, left, blockers, weight)
	}
	dmg := 0
	for _, a := range through {
		if !hasKeyword(a, "infect") {
			dmg += combatPower(a)
		}
	}
	return dmg
}
