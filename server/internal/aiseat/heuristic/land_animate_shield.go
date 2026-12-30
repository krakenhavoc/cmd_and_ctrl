package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_animate_shield.go is #10200: a creature land is not animated to
// block lethal damage with the mana a held flash shield needs.
//
// landAnimateValue (land_animate.go) prices the animation in an
// opponent's declare attackers step at shieldLethalSave when the damage
// through the bot's blockers kills it and one more blocker does not. It
// never asked what else the mana was held for. In judged144's seed
// 14410202 (round 9, seq 1713) mkc-deep-clue-sea was on 7 life with four
// untapped mana and Selfless Squire in hand, held for exactly this swing
// (#7116, commander_shield.go). It paid Hostile Desert's {2} to make a
// 3/4 blocker, which left the Squire uncastable, then chumped with three
// creatures, its commander among them, and fell to 1. Cast after blocks,
// the Squire would have prevented all of it.
//
// A flash shield (flashShield: flash and ShieldsController) prevents the
// damage the animated land only blocks some of, and it is credited with
// shieldLethalSave once blocks are known (flashShieldSaves). So when the
// row's mana would leave too little for a held flash shield the bot can
// cast now, the animation is not the lethal save. If the mana pays for
// both, the land is animated as before and the shield stays castable.

// heldShieldNeedsMana reports whether the bot holds a flash shield it can
// cast with its untapped mana, and paying row's mana cost first would
// leave too little to cast it. Only mana value is counted: the shield's
// colours are left to the cast's own legality.
func (p *Policy) heldShieldNeedsMana(st *state, row *protocol.ActivatedAbilityView) bool {
	if st.seat == nil || row == nil {
		return false
	}
	spare := p.spareMana(st)
	rowCost := manaValue(row.ManaCost, 0)
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if !p.flashShield(c) {
			continue
		}
		need := manaValue(c.ManaCost, 0) - st.costReduction(c)
		if need <= spare && spare-rowCost < need {
			return true
		}
	}
	return false
}
