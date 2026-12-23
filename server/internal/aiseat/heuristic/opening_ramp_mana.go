package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// opening_ramp_mana.go is Config.OpeningRampByMana (#3615 bot28): the
// London mulligan's bottom pick prices kept ramp by the mana it makes.
//
// OpeningBottom kept the cheapest ramp at DiscardLandFloor and a second
// piece at half of it, whatever each made. So Sol Ring, which makes two
// mana for one, and a Talisman, which makes one for two, kept the same
// price, and the tie went to the answer offered first. Seed 7561006
// (simic-ramp, two mulligans, two to the bottom): Sol Ring, Hour of
// Promise, Strip Mine, Forest, Talisman of Curiosity, World Shaper and
// Field of the Dead. It bottomed Sol Ring and Hour of Promise and kept
// the Talisman.
//
// With the switch on, a rock or dork keeps a land drop's price for each
// mana it nets a turn, up to openingRampMaxDrops, and the piece that
// makes the most is counted first, so it is the one that keeps the full
// price. A land search keeps one land drop's price, as before.

// openingRampMaxDrops caps how many land drops one piece of ramp is
// worth in an opening: Sol Ring's two.
const openingRampMaxDrops = 2

// openingRampFloor is the least a kept piece of ramp is worth: a land
// drop's price, times the mana it nets each turn with the switch on.
func openingRampFloor(cfg Config, c *protocol.CardView) float64 {
	if !cfg.OpeningRampByMana {
		return cfg.DiscardLandFloor
	}
	return cfg.DiscardLandFloor * float64(openingRampDrops(c))
}

// openingRampDrops is how many land drops a piece of ramp stands for:
// the mana it nets a turn, at least one and at most openingRampMaxDrops.
func openingRampDrops(c *protocol.CardView) int {
	return min(max(repeatableMana(c), 1), openingRampMaxDrops)
}

// openingRampRank orders a keep's spells so the ramp that makes the most
// mana comes first: 0 for a card that is not ramp the kept lands cast.
func openingRampRank(c *protocol.CardView, lands []*protocol.CardView, manaLands int) int {
	if !openingRamp(c, lands, manaLands) {
		return 0
	}
	return openingRampDrops(c)
}
