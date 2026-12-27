package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_gang_declared.go is #8501's Config.AttackGangPastDeclared: the
// single-attacker price (attackValueOf, combat.go) counts only the
// declared attackers its blockers could stop, and looks for a gang that
// kills the attacker even where the gang leaves a declared attacker
// unblocked.
//
// attackValueOf takes the defender's blockers that could block this
// attacker and subtracts every attacker already declared at the seat:
// "earlier attackers can draw blocks". A flier drew a block from a
// ground board that can't block it. In bot187's seed 1874 (round 7, seat
// 0) a Thopter (flying) and Stridehangar Automaton (1/4) were declared
// at a seat with Grumgully (3/3) and Incubation Druid (1/3) untapped, and
// Sai, Master Thopterist (1/4, the commander) was priced "outnumbers
// their blockers" for its 1 damage. The two blockers took Sai together
// and killed it. Seed 1875 (round 6) did the same behind five Thopters
// and an Ape.
//
// With the switch on:
//
//   - a declared attacker counts against the blockers only when one of
//     them could block it (couldBlock);
//   - a gang of the blockers that kills the attacker (gangJoinUnder, as
//     the gang price has it) is weighed even when it needs more blockers
//     than the declared attackers leave free. Each blocker it takes off
//     a declared attacker lets that attacker through, so the defender's
//     gain is charged the damage of the smallest declared attackers it
//     gives up, on its life curve. At Sai's seat that is the Automaton's
//     1 damage against Sai's worth, and the gang is the block.

// blockableDeclared is the declared attackers at defender other than
// atk, as declaredAgainst counts them, that one of blockers could block.
func blockableDeclared(st *state, defender string, atk *protocol.CardView, blockers []*protocol.CardView, powered bool) []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		// At a team table the team's attackers at the defending team are one
		// swing at one pool of blockers, as declaredAgainst has them.
		if !st.ourAttacker(c) || !st.atTeamOf(c.AttackingTarget, defender) || c.InstanceID == atk.InstanceID {
			continue
		}
		if powered && combatPower(c) <= 0 {
			continue
		}
		for _, b := range blockers {
			if couldBlock(st, defender, c, b) {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

// gangPastDeclared is what the defender gains by ganging atk with
// blockers, where the gang takes blockers the declared attackers would
// otherwise draw (free short of its size): killed, less the blockers it
// loses, plus atk's damage stopped, less the damage of the smallest
// declared attackers it leaves unblocked. False when no gang kills atk,
// or the gang fits in the free blockers (the ordinary gang price's).
func (p *Policy) gangPastDeclared(st *state, atk *protocol.CardView, def *SeatEval, blockers, declared []*protocol.CardView, free int, killed float64) (float64, bool) {
	if !p.cfg.AttackGangPastDeclared || len(blockers) < 2 {
		return 0, false
	}
	worth := st.w.CombatValue(atk)
	if p.cfg.AttackGangFullWorth {
		worth = killed
	}
	join, ok := st.gangJoinUnder(atk, nil, blockers, worth)
	if !ok || len(join) < 2 {
		return 0, false
	}
	released := len(join) - max(free, 0)
	if released <= 0 {
		return 0, false
	}
	gang := make([]*protocol.CardView, 0, len(join))
	for _, i := range join {
		gang = append(gang, blockers[i])
	}
	dbl := p.attackDamageFactor(st, def.ID)
	life := st.w.MarginalLife(def.Life)
	powers := make([]int, 0, len(declared))
	for _, d := range declared {
		powers = append(powers, combatDamage(d))
	}
	slices.Sort(powers)
	through := 0
	for i := 0; i < released && i < len(powers); i++ {
		through += powers[i]
	}
	gain := killed - st.lossValue(atk, gang) + float64(combatPower(atk)*dbl)*life - float64(through*dbl)*life
	return gain, true
}
