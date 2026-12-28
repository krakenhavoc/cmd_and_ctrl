package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// race_freebie_home.go — #9019 (Config.RaceKeepsFreebiesHome): a two-turn
// race that holds without an attacker a free block kills keeps it home.
//
// A race sends a prefix of its attack order, evasive first and then
// biggest, so a creature the defender eats for nothing goes along whenever
// a smaller one behind it does. bot242's seed 2420304: Zinnia, an Angel
// and six Soldiers raced a seat on 24, and Junk Winder 5/6 went with them
// into Octavia 8/8. The race never banked its 5 damage (freeAnswer), NEXT
// counted it dead, and it was not home for the crack-back. freeLosses only
// counts such kills, and Octavia had one whoever went: a Soldier or the
// Winder.
//
// So once the swing is chosen, each attacker of it that the defender's free
// answer kills, with blockers that all live, is tried at home. It stays
// there when the swing without it still races and ends as soon, no more
// fragile (swingKey), and what the swing gives away for free falls by more
// than the damage it can no longer count on is worth
// (Config.DamageToOpponent a point). The last is what the freed blocker
// does next: with the Winder home, Octavia eats a Soldier instead, a cheap
// price; but with one Soldier fewer she eats the next one, so the Soldiers
// still go. Every try is a new estimate, since the blocks and the creatures
// at home change with each attacker kept.
//
// An attacker already declared, one that must attack and one its attack
// rewards (attackRewards) go along, a swing that kills now is not touched,
// and the attrition search is not changed.

// raceSparesFreebies is plan, or what is left of its swing with every such
// attacker at home. try is raceWith's test of one swing.
func (p *Policy) raceSparesFreebies(st *state, def *SeatEval, committed, blockers []*protocol.CardView, plan *racePlan,
	try func(swing []*protocol.CardView) *racePlan) *racePlan {
	if !p.cfg.RaceKeepsFreebiesHome || plan == nil || plan.now >= def.Life {
		return plan
	}
	sent := make(map[string]bool, len(committed))
	for _, c := range committed {
		sent[c.InstanceID] = true
	}
	for len(plan.swing) > 1 {
		eaten, given := p.freelyEaten(st, def, plan.swing, blockers)
		var best *racePlan
		gain := planEpsilon
		for i, a := range plan.swing {
			if !eaten[a.InstanceID] || sent[a.InstanceID] || a.MustAttack || attackRewards(a) {
				continue
			}
			rest := make([]*protocol.CardView, 0, len(plan.swing)-1)
			rest = append(append(rest, plan.swing[:i]...), plan.swing[i+1:]...)
			without := try(rest)
			if without == nil || without.key.turns > plan.key.turns || without.key.fragile > plan.key.fragile {
				continue
			}
			_, less := p.freelyEaten(st, def, rest, blockers)
			g := given - less - p.cfg.DamageToOpponent*float64(plan.key.sure-without.key.sure)
			if g > gain {
				best, gain = without, g
			}
		}
		if best == nil {
			return plan
		}
		plan = best
	}
	return plan
}

// freelyEaten is the attackers of swing the defender's free answer
// (freeAnswer) kills with blockers that all live, and what they are worth
// together. A commander that dies blocking and is cast again is a trade.
func (p *Policy) freelyEaten(st *state, def *SeatEval, swing, blockers []*protocol.CardView) (eaten map[string]bool, worth float64) {
	ans := p.raceNumbers(st, def, swing, blockers).freeAns
	eaten = map[string]bool{}
	for _, a := range swing {
		if !ans.mineDead[a.InstanceID] {
			continue
		}
		var live []*protocol.CardView
		for _, b := range ans.gangs[a.InstanceID] {
			if !blockerDies(a, b) {
				live = append(live, b)
			}
		}
		if gangKills(a, live) {
			eaten[a.InstanceID] = true
			worth += st.attackerWorth(a)
		}
	}
	return eaten, worth
}
