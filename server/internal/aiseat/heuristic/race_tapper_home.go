package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// race_tapper_home.go — #8744 (Config.RaceKeepsTappersHome): a two-turn
// race that holds without a mana creature doesn't spend it on a free block.
//
// Of the swings that race, Config.RaceEndsSoonest sends the one that ends
// the game soonest and then the one with the most damage now (swingKey),
// so a race that qualified on "8 now + 23 next turn" against 26 life took
// Boreal Druid 1/1 along for "9 now". The defender's one blocker, a 3/3,
// ate it for free. The free-kill count (freeLosses) could not tell the two
// swings apart: that blocker had a free kill either way. And givesFreeKill
// lets an attacker through when it buys damage now, "a Bear the
// defender's 3/3 eats is the price of the commander getting past it". A
// Bear is only its body. A creature with a {T} ability is also its mana,
// or its row, on every turn after this one, and the race charges neither.
//
// So once the swing is chosen, each attacker of it that has a {T} ability
// and that a blocker could kill for free stays home, as long as the swing
// without it still races and ends as soon. That holds even when the
// creature's point of damage is what would let next turn's kill survive a
// removal spell (swingKey.fragile, #7413), as it did for the Druid: that
// rule was for spare bodies, not for a mana source thrown away. A creature
// the attack itself rewards (attackRewards) goes along. A swing that needs
// the creature keeps it, and a swing that kills now is not touched. The
// attrition search is not changed.

// raceSparesTappers is plan, or the smallest swing left of it with every
// such creature at home. try is raceWith's test of one swing.
func (p *Policy) raceSparesTappers(st *state, def *SeatEval, committed, blockers []*protocol.CardView, plan *racePlan,
	try func(swing []*protocol.CardView) *racePlan) *racePlan {
	if !p.cfg.RaceKeepsTappersHome || plan == nil || plan.now >= def.Life {
		return plan
	}
	sent := make(map[string]bool, len(committed))
	for _, c := range committed {
		sent[c.InstanceID] = true
	}
	for i := 0; i < len(plan.swing); {
		a := plan.swing[i]
		if len(plan.swing) == 1 || sent[a.InstanceID] || !hasTapAbility(a) || attackRewards(a) || !p.diesFree(st, def, a, blockers) {
			i++
			continue
		}
		rest := make([]*protocol.CardView, 0, len(plan.swing)-1)
		rest = append(append(rest, plan.swing[:i]...), plan.swing[i+1:]...)
		without := try(rest)
		if without == nil || without.key.turns > plan.key.turns {
			i++
			continue
		}
		plan = without
	}
	return plan
}

// diesFree reports whether one of blockers could block a, kill it and
// live.
func (p *Policy) diesFree(st *state, def *SeatEval, a *protocol.CardView, blockers []*protocol.CardView) bool {
	for _, b := range blockers {
		if !couldBlock(st, def.ID, a, b) {
			continue
		}
		if bk, ak := st.soloExchange(a, b, p.cfg.AttackStrikeOrder); bk && !ak {
			return true
		}
	}
	return false
}
