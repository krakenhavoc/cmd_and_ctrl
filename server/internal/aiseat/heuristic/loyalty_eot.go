package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// loyalty_eot.go is #6681's Config.LoyaltyInEndStep: a planeswalker that
// may activate its loyalty abilities on any player's turn (Teferi, Master
// of Time) uses the turn's activation in that turn's end step.
//
// A loyalty ability may be activated once per turn (CR 606.3), so the
// activation a turn offers is lost when the turn ends. In 48
// decision-logged games Teferi, Master of Time used one on an opponent's
// turn only in an upkeep, 4 times, and in 0 of 18 opponents' end steps:
// its +1 ("draw a card, then discard a card") is priced at 1.00, under
// InstantThreshold, and ADR 0126 §5's leftover bar is for moves that
// cost only mana and taps.
//
// A loyalty ability that ADDS loyalty and costs nothing else spends
// nothing the bot keeps: the walker grows and the turn's activation is
// gone at cleanup either way. So in an end step with an empty stack, the
// last window of any turn in which the activation is still there, such a
// move needs only LeftoverThreshold. A minus ability spends loyalty, and
// keeps the normal bar.

// loyaltyUseOrLose reports whether m is a plus loyalty activation that
// gets LeftoverThreshold in this window.
func (p *Policy) loyaltyUseOrLose(st *state, m legal.Move) bool {
	if !p.cfg.LoyaltyInEndStep || m.Kind != legal.KindActivate || st.step != "end" {
		return false
	}
	if len(st.view.Stack.Cards) > 0 || len(st.view.StackItems) > 0 {
		return false
	}
	c := m.Cost
	if c == nil || c.Loyalty <= 0 || c.Mana != "" || c.Life > 0 || len(c.Counters) > 0 || c.Hand > 0 || c.Energy > 0 || c.Exert {
		return false
	}
	return !paramsSet(m.Params, nonManaActivateKeys)
}
