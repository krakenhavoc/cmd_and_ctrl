package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// self_evasion.go — #6809, #6665: an untargeted row that makes its own
// source unblockable this turn, priced by the attack it opens.
//
// Ghostly Pilferer's "Discard a card: This creature can't be blocked this
// turn." declared only that it answers (combat_grant), so it was priced
// as an answer with nothing to answer: −0.1 to −2.3 in every window, and
// never used in 641 windows of #3615's judged13 study, a discard from a
// full hand at a player low on life included.
//
// The row now declares what it gives its source (Purpose.Pump with
// CantBeBlocked), and with Config.PriceSelfEvasion a row of the bot's own
// whose pump is "can't be blocked" and names no target is worth, in place
// of ActivateBase, the attack the grant adds this turn (pumpAttackGain:
// the swing with the creature unblockable, less the swing without it,
// LethalBonus when it makes the kill). Its costs (the discarded card) are
// charged as before. A creature that cannot attack this turn, or is
// already unblockable, gains nothing, so the row stays below passing.

// selfEvasionValue prices a row of the bot's own that makes its source
// unblockable until end of turn. False when the Config or the row does
// not price one.
func (p *Policy) selfEvasionValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, targets int) (float64, bool) {
	if !p.cfg.PriceSelfEvasion || src == nil || row == nil || row.Purpose == nil || targets > 0 || src.Controller != st.me {
		return 0, false
	}
	pump := row.Purpose.Pump
	if pump == nil || !pump.CantBeBlocked || !isCreature(src) {
		return 0, false
	}
	if grantsNothingNew(src, pump) || st.activationsFrom(src.InstanceID, -1) > 0 {
		return redundantGrant, true
	}
	gain, _ := p.pumpAttackGain(st, src, pump)
	return gain, true
}
