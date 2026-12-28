package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// opening_bottom_plays.go is Config.OpeningBottomPlays (#8590): the
// London mulligan's bottom pick prefers a keep that casts a spell with
// its own lands.
//
// openingKeepValue prices each kept spell by itself, discounted for the
// mana it is short with the lands in hand. A pick that bottoms no land
// discounts nothing extra, so two four-drops beside three lands kept
// their price and the keep had no play until a fourth land came. Seed
// 10000101 (lcc-veloci-ramp-tor, three mulligans) kept Forest, Forest,
// Plains, Ripjaw Raptor and Hulking Raptor (16.14), and put Topography
// Tracker and Ranging Raptors, both {2}{G}, on the bottom. The keep with
// Hulking Raptor and Ranging Raptors priced 15.98.
//
// With the switch on, a keep that holds lands and spells but no spell
// those lands cast, by mana value and coloured pips (castableBy, the
// mulligan's own test), loses openingNoPlayCost.

// openingNoPlayCost is what a kept hand with no spell its kept lands can
// cast gives up: about one land drop's worth of a turn, half
// DiscardLandFloor's 2.50.
const openingNoPlayCost = 1.25

// openingNoPlay is the cost of a keep of lands and spells that casts none
// of its spells with its own lands, or 0.
func (p *Policy) openingNoPlay(lands, spells []*protocol.CardView) float64 {
	if !p.cfg.OpeningBottomPlays || len(lands) == 0 || len(spells) == 0 {
		return 0
	}
	kept := make([]protocol.CardView, 0, len(lands)+len(spells))
	manaLands := 0
	for _, l := range lands {
		kept = append(kept, *l)
		if makesManaAlone(l) {
			manaLands++
		}
	}
	for _, c := range spells {
		kept = append(kept, *c)
	}
	if castableByLandsRead(kept, manaLands, true, false, p.cfg.KeepReadsSplitHalves, p.cfg.KeepReadsFetchTypes) {
		return 0
	}
	return openingNoPlayCost
}
