package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_attack_pumps.go — #6724: the bot's own attack triggers in its
// swing.
//
// #6608 taught the crack-back that an opponent's Goreclaw, Terror of
// Qal Sisma pumps its team as it attacks (attackPumped). The bot's own
// swing did not know it. Judged window judged-88b1c169-1161-s3: the
// bot held Goreclaw, Polukranos and a Bristling Hydra back from a
// tapped-out seat at 10 whose blockers were Thalia and a pro-creatures
// Aurelia. Unpumped, the two blockers stop 9 of 16. Goreclaw's trigger
// makes the three big ones tramplers a point bigger, so Aurelia can
// absorb only 5 of one and the swing connects for 12.
//
// With Config.OwnAttackPumps, lethalCombatWith (every check that asks
// what the bot's swing deals: the all-in push, the kill search, a
// finisher's kill, the sweep-after-kill test) runs the bot's attackers
// through attackPumped first: each triggered row on an attacker that
// fires as its source attacks and declares a TeamPump is added to the
// attackers it reaches, in order (CR 611.2c, as attackPumped has it).
// Only rows on a creature in the swing count, since the trigger needs
// its source to attack.
//
// It counts only while the swing is still to come: in the bot's own
// turn before combat, or in its declare-attackers step while it is
// still declaring (an attack or undeclare move is on offer). Once the
// attack is declared the trigger has gone on the stack or resolved, and
// the view's power already shows it.

// ownAttackPumped is attackers with the bot's own attack-trigger team
// pumps added (attackPumped), or attackers itself when there are none
// or the swing is already declared. The view is not touched.
func ownAttackPumped(st *state, attackers []*protocol.CardView) []*protocol.CardView {
	if st == nil || !st.ownAttackPumps || !st.myTurn || !st.attackToCome() {
		return attackers
	}
	mine := attackers[:0:0]
	pumps := false
	for _, a := range attackers {
		if a.Controller != st.me {
			return attackers
		}
		mine = append(mine, a)
		if !pumps && hasAttackPump(a) {
			pumps = true
		}
	}
	if !pumps {
		return attackers
	}
	return attackPumped(mine)
}

// hasAttackPump reports whether c carries a triggered row that pumps the
// team as c attacks (#6608's declaration).
func hasAttackPump(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "self_attacks" && r.Purpose.TeamPump != nil {
			return true
		}
	}
	return false
}

// attackToCome reports whether the bot's attack this turn is still to
// be declared: a step before combat, or its declare-attackers step with
// an attack or undeclare move on offer.
func (st *state) attackToCome() bool {
	switch st.step {
	case "untap", "upkeep", "draw", "precombat_main", "begin_combat":
		return true
	case "declare_attackers":
		for i := range st.landChoices {
			if k := st.landChoices[i].Kind; k == legal.KindAttack || k == legal.KindUndeclareAttack {
				return true
			}
		}
	}
	return false
}
