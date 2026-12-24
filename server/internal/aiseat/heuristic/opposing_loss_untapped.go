package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// opposingLossUntapped is c as removal at an opponent's permanent prices
// it (data70, Config.OpposingLossUntapped): a tapped land or mana rock
// that untaps in its controller's next untap step is read untapped, the
// opponent's side of #7749's untappedLoss. Weights.TappedManaSource is
// the mana a source can't make again this turn; removal takes it for
// every turn after. Without this a Seal of Cleansing at an opponent's Sol
// Ring, tapped on their own turn, was worth less than the same Seal at
// their Wayfarer's Bauble (seed 7007100). A source that won't untap
// keeps its frozen price, and a creature is left as it is
// (cardTargetValue prices a creature by its body).
func opposingLossUntapped(cfg Config, c *protocol.CardView) *protocol.CardView {
	if !cfg.OpposingLossUntapped || c == nil || !c.Tapped || WontUntap(c) || isCreature(c) {
		return c
	}
	u := *c
	u.Tapped = false
	return &u
}
