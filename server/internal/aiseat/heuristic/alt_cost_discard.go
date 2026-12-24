package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// alt_cost_discard.go is Config.AltDiscardByCard (#7983): a land an
// alternative cost discards from hand is priced as an additional cost's
// discard is (ADR 0126 §7's discardCost), not as fuel.
//
// Radical Idea was offered 366 times in judged65's 24 games and cast 4
// times. Its jump-start discards a card, and that card was charged
// fuelValue: a full card in hand (Weights.Hand) on top of what it is
// worth. Thrill of Possibility's discard, an additional cost, is charged
// what the card is worth alone, so a dead land at 11 lands costs almost
// nothing there and a whole card here. In a blind clear window (seed
// 6565305, round 10) the bot passed with Dunes of the Dead and an Island
// in hand and two idle sources, the jump-start at −1.40. Both discards
// leave the hand the same way (CR 701.9a), so a land now costs the same.
//
// Only a land: a spell's cardValue can be below the Weights.Hand its own
// cast from hand is charged, and with every card priced so Radical Idea
// jump-started by pitching the Ponder that Arcane Bombardment wanted cast
// (judged-de7e1a83-1994-s3, #7895). A spell keeps fuelValue.
//
// Off (the baseline and `heuristic-without:AltDiscardByCard`) the
// discard is fuelValue, as before. A cost that taps or beholds its cards
// is unchanged: it discards nothing.

// altDiscardByCard reports whether card's claimed alternative cost
// discards its cards and the one named id is a land, priced as an
// additional cost's discard.
func (p *Policy) altDiscardByCard(st *state, card *protocol.CardView, cp castParams, id string) bool {
	if !p.cfg.AltDiscardByCard || !p.cfg.DiscardCostByCard || !altCostDiscards(card, cp.AlternativeCost) {
		return false
	}
	c := st.mine[id]
	return c != nil && isLand(c)
}
