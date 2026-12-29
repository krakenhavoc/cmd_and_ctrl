package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// discard_rock.go is #8224's Config.DiscardKeepsWantedRocks: in the bot's
// own discard, a mana rock it still wants keeps a floor, as a land below
// seven sources keeps DiscardLandFloor.
//
// A rock in hand was kept by its board price alone (keptPermanentValue,
// about 1.0 for a two-mana rock), under every land and every three-mana
// spell. On a Planechase table Waffle Hovel's draw-two filled every hand
// in round 1 (seed 9292502), and at one land the cleanup threw away
// Orzhov Signet and Talisman of Hierarchy beside Metamorphosis Fanatic
// ({4}{B}{B}) and Fate Unraveler, and Mind Stone beside Temple Altisaur.
// The bot already prices a wanted rock above an unknown card as a draw
// (draw_fit.go's wantedRock, #7331); the discard now reads it the same way.
//
// A rock (a noncreature permanent with a repeatable mana ability) is
// wanted while the bot has fewer than LandsWanted sources, it
// can cast the rock by its next land drop, and its hand holds a card
// that costs more than its sources and the lands in its hand make. Such
// a rock keeps wantedRockKeepShare of DiscardLandFloor: above a two-mana
// spell, below a land at its floor (a land is free to play) and below a
// three-mana spell.
//
// Off (the baseline and `heuristic-without:DiscardKeepsWantedRocks`) a
// rock keeps its board price.

// wantedRockKeepShare is the share of DiscardLandFloor a wanted rock keeps.
const wantedRockKeepShare = 0.8

// wantedRockKeep is v, raised to the wanted rock's floor for a noncreature
// mana rock the bot still wants. A rock with another row (Mind Stone's
// draw, Commander's Sphere's) is a rock too: the floor only raises its
// keep, so the row's own worth still counts above it.
func (st *state) wantedRockKeep(cfg Config, c *protocol.CardView, v float64) float64 {
	if !cfg.DiscardKeepsWantedRocks || c == nil || isLand(c) || isCreature(c) || !isPermanentSpell(c) || repeatableMana(c) <= 0 {
		return v
	}
	sources := st.manaSources()
	if sources >= cfg.LandsWanted || st.manaShort(cfg, c, sources, "") > 1 || !st.rockReaches(c, sources) {
		return v
	}
	// #9952 (discard_rock_reach.go): and what its mana brings the hand.
	return max(v, cfg.DiscardLandFloor*wantedRockKeepShare, st.rockReachKeep(cfg, c, sources))
}

// rockReaches reports whether the bot's hand holds a nonland card, other
// than rock, that costs more than its sources and the lands in its hand
// make.
func (st *state) rockReaches(rock *protocol.CardView, sources int) bool {
	reach := sources + st.landsHeldBut(rock)
	hand := st.seatHand()
	for i := range hand {
		h := &hand[i]
		if h.InstanceID == rock.InstanceID || isLand(h) {
			continue
		}
		if manaValue(castCost(h), 0) > reach {
			return true
		}
	}
	return false
}
