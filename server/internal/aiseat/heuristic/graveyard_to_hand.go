package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// graveyard_to_hand.go is #7071's Config.PriceGraveyardToHand: a graveyard
// pick whose clause puts the card, or a duplicate of it, into the bot's
// hand (TargetPurpose.ToHand: Bind to Secrecy's second mode) is worth the card in the bot's hand, whoever
// owns the graveyard.
//
// cardTargetValue prices a graveyard card the bot owns at cardValue and
// an opponent's at the flat OwnPermanentTarget (0.40), which fits a
// graveyard-hate pick but not a card the bot takes: Bind to Secrecy chose
// among an opponent's creature cards at one price, so it took whichever
// came first. With the flag the pick is priced as the bot's own card in
// hand would be (cardValue), the one price for every owner.

// graveyardToHandValue is a declared to-hand entry's price at the
// graveyard card `id`. False for a pick it does not price: no declared
// to-hand clause, the flag off, or a card the view does not show in a
// graveyard; targetsValue prices those as before.
func (p *Policy) graveyardToHandValue(st *state, id string, e *protocol.TargetPurposeView) (float64, bool) {
	if !p.cfg.PriceGraveyardToHand || e == nil || !e.ToHand {
		return 0, false
	}
	c := st.graveyard[id]
	if c == nil {
		return 0, false
	}
	return st.cardValue(p.cfg, c), true
}
