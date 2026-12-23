package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// filter_lands.go is Config.KeepCountsFilterLands (#7344, data35).
//
// #6702's KeepCountsManaLands counts, for the mulligan's land floor and
// its colour and cast checks, only the lands that make mana by themselves
// (makesManaAlone), so that Cabal Coffers is not a land drop's mana. It
// counted a filter land the same way: Sungrass Prairie ("{1}, {T}: Add
// {G}{W}") makes nothing until another source pays its {1}. But beside a
// land that does pay it, a filter land turns one mana into two: Plains,
// Forest and Sungrass Prairie make three mana, not two. data35 (835104,
// both seatings, ta11c-15-wbg) mulliganed exactly that seven as "2 lands
// in 7 and nothing castable by 2 mana", where the pin kept it as three
// lands with Love Song of Night and Day castable on turn three.
//
// With the switch on, a land with a {T} mana ability that puts out more
// mana than its mana cost takes in (netManaLand) counts as a land that
// makes mana, and adds its colours, once the hand holds a land that makes
// mana alone to start the chain. Cabal Coffers' "{2}, {T}: Add {B} for
// each Swamp you control" reads as one {B} out for two in, so it still
// does not count, and a hand of filter lands alone pays for none of them.

// netManaLand reports whether a land has a {T} mana ability that costs
// mana and adds more mana than it costs: a filter land.
func netManaLand(c *protocol.CardView) bool {
	for i := range c.ManaAbilities {
		ab := &c.ManaAbilities[i]
		if !ab.TapCost || ab.SacrificeCost || ab.ExileSelf || ab.AddsNoMana || ab.UntapCost || ab.ManaCost == "" {
			continue
		}
		in := manaValue(ab.ManaCost, 0)
		if in > 0 && strings.Count(ab.Produced, "{") > in {
			return true
		}
	}
	return false
}

// handLandMakesMana reports whether the hand's land c counts as a land
// that makes mana: it makes mana alone, or (with filters) it is a filter
// land and another land in the hand makes mana alone to pay it.
func handLandMakesMana(hand []protocol.CardView, c *protocol.CardView, filters bool) bool {
	if makesManaAlone(c) {
		return true
	}
	if !filters || !netManaLand(c) {
		return false
	}
	for i := range hand {
		if o := &hand[i]; o != c && isLand(o) && makesManaAlone(o) {
			return true
		}
	}
	return false
}
