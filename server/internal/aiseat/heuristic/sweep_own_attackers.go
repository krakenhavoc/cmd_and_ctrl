package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// sweep_own_attackers.go is Config.SweepSparesOwnAttackers (#10401).
//
// 2HG seed 61961703, team 1's turn 7, on 1 life against 16: seat 1 held
// Evacuation up, attacked with Benthic Anomaly and Typhoid Rats (10
// through), then cast Evacuation in its own declare-attackers step
// (+17.45, "it stops the attack that kills me next"). Evacuation returns
// every creature to its owner's hand, so it bounced the two attackers
// too, and the 10 damage never landed. The opposing team's Drakes,
// Talrand and Morbid Opportunist, the attack that could kill team 1,
// attack in the opponents' turn, and an instant answers them just as
// well there, after the bot's own damage.
//
// Two reads let it through. #10320's release of the #9818 hold
// (couldBlockMyAttack: "a blocker it clears before blocks") counted an
// untapped opposing creature that could block one of the bot's
// attackers, though the sweep takes that attacker as well; and #8077's
// sweepStopsKillValue gave LethalBonus for a stop that would come just
// the same an opponent's turn later (data196 traced both). With the
// switch on, in the bot's own combat:
//
//   - a blocker counts for #10320's release only if it could block an
//     attacker the sweep leaves in combat;
//   - an instant sweep that takes one of the bot's own attackers gets no
//     LethalBonus while no opponent's item is on the stack. The attack it
//     stops is an opponent's, and the instant is still castable then.
//
// The other releases (a kill the sweep opens, a stack answer, a sweep
// that stops an attack at the bot) are unchanged, and a sweep that
// spares the bot's attackers (one that takes only the opponents'
// creatures) releases and is priced as before.

// sweptOwnAttackers is the bot's declared attackers that sweeps take.
func (st *state) sweptOwnAttackers(sweeps []protocol.SweepView, x int) map[string]bool {
	out := map[string]bool{}
	cards := st.view.Battlefield.Cards
	for i := range cards {
		c := &cards[i]
		if c.Controller != st.me || c.AttackingTarget == "" {
			continue
		}
		for k := range sweeps {
			if st.sweepRemoves(c, &sweeps[k], st.me, x) > 0 {
				out[c.InstanceID] = true
				break
			}
		}
	}
	return out
}

// sweepWaitsForTheirCombat reports whether card, an instant sweep taking
// gone, is cast in the bot's own combat with one of its attackers among
// gone and no opponent's item on the stack, so the lethal attack it stops
// can still be met in an opponent's turn.
func (p *Policy) sweepWaitsForTheirCombat(st *state, card *protocol.CardView, gone map[string]bool) bool {
	if !p.cfg.SweepSparesOwnAttackers || card == nil || !st.myTurn || !ownCombatStep(st.step) ||
		!isType(card, "instant") || isPermanentSpell(card) || st.opponentOnStack() {
		return false
	}
	for id := range gone {
		if c := st.bf[id]; c != nil && c.Controller == st.me && c.AttackingTarget != "" {
			return true
		}
	}
	return false
}
