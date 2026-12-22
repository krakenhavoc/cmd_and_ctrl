package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// hand_flashback.go is #6639's Config.PriceHandFlashback.
//
// A cast from hand is charged the card it spends (Weights.Hand). A card
// with flashback does not spend all of it: it goes to the graveyard,
// where it is a cast again, and fuelValue already prices such a
// graveyard card at FuelRecast of a card in hand plus what it does
// (castableFromHere). The wire now says a hand card has flashback
// (CardView.FlashbackCost, mana-only costs alone), so the hand cast is
// credited the same discounted card. Judged window
// judged-7f1eb202-49-s2 (#3615 round 5): turn 1, a Mountain open,
// Strike It Rich ({R}: a Treasure; flashback {2}{R}) was priced +0.10
// and the bot passed; the expert casts it for the Treasure and keeps
// the flashback for later.

// handFlashbackKept is what a hand card's flashback keeps once it is
// cast: the graveyard cast fuelValue would price it at, less the floor
// every graveyard card has anyway. A jump-start or retrace card
// (CardView.JumpStartCost, RetraceCost; Config.PriceHandRecastDiscard)
// keeps only the spell: its graveyard cast discards another card, which
// pays the hand card's share back.
func (p *Policy) handFlashbackKept(st *state, c *protocol.CardView) float64 {
	if c == nil {
		return 0
	}
	if p.cfg.PriceHandFlashback && c.FlashbackCost != "" && st.flashbackPayable(p.cfg, c) {
		return p.cfg.FuelRecast * (st.w.Hand + p.resolvedValue(st, c))
	}
	if p.cfg.PriceHandRecastDiscard && (c.JumpStartCost != "" || c.RetraceCost != "") {
		// #6639: jump-start's and retrace's graveyard casts discard a
		// card as well, so the second cast pays its own card: the spell
		// is kept, the card it replaces is not.
		return p.cfg.FuelRecast * p.resolvedValue(st, c)
	}
	return 0
}
