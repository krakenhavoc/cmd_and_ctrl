package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// top_order.go is Config.LandOnTopOfUncastable (#6764): the order of the
// cards the bot leaves on top of its own library.
//
// The top card was priced by what it is worth alone, so an expensive card
// went over a land whatever the bot could cast. judged35's
// `judged-ea93e63b-810-s3` put Brainstorm's Ugin, the Spirit Dragon ({8})
// over the only land it held, with four lands out: the next turn draws a
// card it can't cast and misses its land drop, and the turn after draws the
// land it wanted first.

// topStrandsLand reports whether the order draws a card the bot can't cast
// next turn before a land in the same pile, when the hand holds no other
// land to play that turn. The mana is the bot's own sources, all untapped by
// then, without a land drop, since there is none to make.
func (p *Policy) topStrandsLand(st *state, order []string, lookup func(string) *protocol.CardView) bool {
	if !p.cfg.LandOnTopOfUncastable || len(order) < 2 {
		return false
	}
	first := lookup(order[0])
	if first == nil || isLand(first) || manaValue(first.ManaCost, 0) <= st.manaSources() {
		return false
	}
	if p.cfg.TopReadsMiracle && st.miracleWithin(first, st.manaSources()) {
		// #9590: drawn first, it is cast for its miracle cost
		// (miracle_top.go).
		return false
	}
	if !slices.ContainsFunc(order[1:], func(id string) bool {
		c := lookup(id)
		return c != nil && isLand(c)
	}) {
		return false
	}
	hand := st.seatHand()
	for i := range hand {
		if isLand(&hand[i]) && !slices.Contains(order, hand[i].InstanceID) {
			return false
		}
	}
	return true
}
