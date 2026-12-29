package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// discard_rock_reach.go is #9952's Config.DiscardRockReach: a wanted mana
// rock keeps what its mana does for the rest of the hand.
//
// discard_rock.go (#8224) gives a rock the bot still wants a flat floor,
// 0.8 of DiscardLandFloor, set below a three-mana spell. That floor does not
// read the hand, so a rock that is the bridge to it went first anyway. At
// seed 12710102, on its first turn with one Swamp out and one in hand, the
// `blc-squirreled-away` seat discarded Mind Stone (2.00) to hand size. It
// kept Mycoloth (2.48) and Grothama, All-Devouring (5.29), both three mana
// away (judged127).
//
// A land in hand is priced by what it adds (landKeepValue): each nonland
// card's keep with it, less its keep without. A wanted rock now gets the
// same credit, with its repeatable mana as extra sources, at
// rockReachShare. A rock is a turn slower than a land and costs mana to
// cast, so it gets less. The floor stays as the minimum. The rock's own
// board price still counts if it is higher.
//
// Off (the baseline and `heuristic-without:DiscardRockReach`) a wanted rock
// keeps the flat floor, as before.

// rockReachShare is the share of what a wanted rock's mana adds to the
// rest of the hand that the rock keeps.
const rockReachShare = 0.5

// rockReachKeep is the keep a wanted rock earns from the hand it brings
// closer: for each other nonland card but a hand tutor, its spellKeepValue
// with the rock's mana added to sources, less its value without, times
// rockReachShare. 0 with the switch off.
func (st *state) rockReachKeep(cfg Config, rock *protocol.CardView, sources int) float64 {
	if !cfg.DiscardRockReach || rock == nil {
		return 0
	}
	add := repeatableMana(rock)
	if add <= 0 {
		return 0
	}
	// The cards' own keeps are read without this credit, so a rock in their
	// prices (a tutor's, a discard's) can't come back here.
	inner := cfg
	inner.DiscardRockReach = false
	var v float64
	hand := st.seatHand()
	for i := range hand {
		h := &hand[i]
		// A hand tutor's keep is the best other card's (tutorKeep), the
		// rock's among them: counting it here would count those twice,
		// and loop.
		if h.InstanceID == rock.InstanceID || isLand(h) || handTutor(h) {
			continue
		}
		if d := st.spellKeepValue(inner, h, sources+add, "") - st.spellKeepValue(inner, h, sources, ""); d > 0 {
			v += d
		}
	}
	return v * rockReachShare
}
