package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// surplus_land.go is #6768's Config.LandFloorCountsHand: a surplus land
// is not kept over a spell in the bot's own discard.
//
// While the bot has fewer than RampWantCap (7) mana sources, every land
// in hand was kept at DiscardLandFloor (2.50): the land drop a Commander
// deck still wants. That held for the fourth land in hand too, so at
// five lands with four more in hand the bot discarded Doom Blade (2.00)
// and kept them all (lost game B 11038, #3615 round 11), and An Offer
// You Can't Refuse beside a Shattered Sanctum and an Underground Sea (A
// 11022). The floor now goes only to a land the deck still needs: one
// without which the bot's sources and the other lands in its hand stay
// below RampWantCap. A surplus land is priced by what it brings the hand
// closer to castable, as above seven sources.

// landsCoverCap reports whether, without land c, the bot's mana sources
// and the other lands in its hand already reach RampWantCap: c is then a
// surplus land, not the land drop the deck still wants.
func (st *state) landsCoverCap(cfg Config, c *protocol.CardView, sources int) bool {
	if !cfg.LandFloorCountsHand {
		return false
	}
	n := sources
	for _, h := range st.seatHand() {
		if h.InstanceID != c.InstanceID && isLand(&h) {
			n++
		}
	}
	return n >= cfg.RampWantCap
}
