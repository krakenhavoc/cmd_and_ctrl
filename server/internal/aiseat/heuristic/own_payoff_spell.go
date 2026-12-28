package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_payoff_spell.go is Config.CastWaitsForOwnPayoffSpell (#9284): a cast
// waits while the bot's own permanent spell on the stack pays on it.
//
// #6696's CastWaitsForOwnStack holds a cast while the stack holds only the
// bot's own items and one of them adds mana or cards, and #7015, #8035 and
// #8397 added a land search, a rock or dork, and ramp. A permanent spell
// that pays on the cast was not read. In bot259's instant-speed audit the
// bot cast Lightning Bolt (seed 2590205, turn 11) and Abrade (seed
// 2590005, turn 11) in response to its own Electrostatic Field, so the
// Field's 1 damage to each opponent never came. In seed 2590107, turn 12,
// it cast Return of the Wildspeaker's non-Human +3/+3 in response to its
// own Craterhoof Behemoth, which then entered without the +3/+3.
//
// With only the bot's items on the stack there is nothing to answer, and
// priority comes back once they resolve (CR 117.3b; CR 500.2), with the
// same casts on offer. So with the switch on, the cast also waits while
// one of those items is a permanent spell whose card, once on the
// battlefield, pays on the cast:
//
//   - a triggered cast payoff (cast_payoff: Electrostatic Field, Fiery
//     Inscription, Arcane Bombardment) or a you_cast row (Beast Whisperer's
//     draw, Third Path Iconoclast's Soldier) that the cast sets off; or
//   - a creature spell that the cast's team pump reaches (Return of the
//     Wildspeaker's mode at Craterhoof, Overrun at any creature spell).
//
// An instant cast with flash's own reasons (a response to an opponent's
// item) is not touched: an opponent's item on the stack ends the wait, as
// it always has.

// payoffPermanentSpell reports whether stack item it is a spell whose
// card, once it resolves, is a permanent that pays on cast m of card
// (plan_cast_payoff.go's paysOnCast), or a creature that m's team pump
// reaches (mode_team_pump.go's pumpReaches).
func (st *state) payoffPermanentSpell(it *protocol.StackItemView, m legal.Move, card *protocol.CardView, cp castParams) bool {
	if st.view == nil || it.SourceCardID == "" || card == nil {
		return false
	}
	for i := range st.view.Stack.Cards {
		s := &st.view.Stack.Cards[i]
		if s.InstanceID != it.SourceCardID {
			continue
		}
		if isLand(s) || !isPermanentSpell(s) && !isCreature(s) {
			return false
		}
		if paysOnCast(s, &planCandidate{move: m, card: card}) {
			return true
		}
		return isCreature(s) && castPumpReaches(card, cp, s)
	}
	return false
}

// castPumpReaches reports whether the cast of card (params cp) declares a
// team pump that reaches creature s once s is on the battlefield.
func castPumpReaches(card *protocol.CardView, cp castParams, s *protocol.CardView) bool {
	it := &protocol.StackItemView{AltCost: cp.AlternativeCost, Modes: cp.Modes}
	for _, pv := range stackItemPurposes(card, it) {
		if pv.TeamPump != nil && pumpReaches(pv, s) {
			return true
		}
	}
	return false
}
