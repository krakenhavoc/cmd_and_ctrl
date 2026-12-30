package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// mana_denial.go is Config.ManaDenialByHand (#6699): a land or a mana
// rock is worth destroying for what its mana would have cast.
//
// Every opposing land was priced alike, so the leader's boost chose
// among them: Acidic Slime took one of eight lands from a seat with one
// card in hand, and left the duals and rocks of a seat with seven
// (judged-e895f3fd-1399-s2). A seat past the mana it wants with a card in
// hand at most has nothing to spend the next land on, so its mana source
// counts for floodedDenialShare of itself.

// floodedDenialShare is what a flooded seat's mana source is worth
// destroying, of what it would be: half, since it draws a card a turn.
const floodedDenialShare = 0.5

// floodedHand is the most cards in hand a flooded seat holds.
const floodedHand = 1

// manaDenialShare is floodedDenialShare for an opposing land or
// noncreature mana source whose controller has more than LandsWanted
// mana sources and at most floodedHand cards in hand, else 1. A
// permanent with another ability is priced whole: mana is not its only
// job.
func (st *state) manaDenialShare(cfg Config, c *protocol.CardView) float64 {
	if !cfg.ManaDenialByHand || c.Controller == st.me || isCreature(c) || len(c.ManaAbilities) == 0 || len(c.AbilityRows) > 0 {
		return 1
	}
	e := st.evals[c.Controller]
	if e == nil || e.Hand > floodedHand {
		return 1
	}
	n := 0
	for _, b := range st.bfCards() {
		if b.Controller == c.Controller {
			n += repeatableMana(b)
		}
	}
	if n <= cfg.LandsWanted {
		return 1
	}
	return floodedDenialShare
}
