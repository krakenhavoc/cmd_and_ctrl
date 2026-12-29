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
	return sources+st.handSourcesBesides(cfg, c, sources) >= cfg.RampWantCap
}

// handSourcesBesides counts the mana sources in the bot's hand other than
// c: its lands, and with Config.RockCoversLand a rock its sources cast.
func (st *state) handSourcesBesides(cfg Config, c *protocol.CardView, sources int) int {
	n := 0
	for _, h := range st.seatHand() {
		switch {
		case h.InstanceID == c.InstanceID:
		case isLand(&h):
			n++
		case cfg.RockCoversLand && castableRock(&h, sources):
			// #6768 (judged-2bbd079a-1393-s0): a rock its sources cast
			// is a source too.
			n++
		}
	}
	return n
}

// castableRock reports whether hand card h is a mana rock (a noncreature,
// nonland permanent with a repeatable mana ability, as surplus_rock.go
// reads one) whose mana value the bot's `sources` already pay: the
// mana source it adds is one the bot can put down now, as a land drop
// would (Config.RockCoversLand, #6768).
//
// With six lands out, the land drop already used and Frantic Search's
// discard of two from Talisman of Creativity, Thermo-Alchemist and a
// Mountain, the Mountain kept DiscardLandFloor as the land toward the
// seventh source, and the two spells went. The Talisman, castable with
// the lands Frantic Search untaps, is that seventh source, so the
// Mountain is a surplus land and goes first; the judge kept the
// Thermo-Alchemist.
func castableRock(h *protocol.CardView, sources int) bool {
	if isCreature(h) || !isPermanentSpell(h) || h.ManaCost == "" || repeatableMana(h) <= 0 {
		return false
	}
	return manaValue(h.ManaCost, 0) <= sources
}
