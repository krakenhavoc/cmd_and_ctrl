package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spare_rock_instants.go is #7276's Config.SpareRockHoldsInstants: a mana
// rock is not spare while the instants in hand need its mana open.
//
// spareManaSource counts the sources the bot will have next turn, not the
// mana open now. In judged-746f15a1-2729-s2 the bot was on 7 life with
// thirteen sources, three of them untapped, one of those Mind Stone, and
// Heroic Intervention ({1}{G}) and Fog ({G}) in hand: exactly the three.
// The other twelve made the Stone spare, and its draw left one mana for
// the two instants. holdUp (holdup.go) let the draw go, because a reserve
// holds one shield and Fog's was still open.
//
// With the switch on, an untapped rock is not spare when the untapped
// mana pays for the hand's instant and flash cards together
// (heldInstantMana, the count idleRock keeps a new rock's cost from) and
// without the rock it does not. In the end step before the bot's turn it
// is read as before: the instants had their windows, and every source
// untaps next.

// rockHoldsInstants reports whether the mana open now covers the instants
// in the bot's hand only with rock c, one of the permanents (`paid`) a
// cost gives up.
func (p *Policy) rockHoldsInstants(st *state, c *protocol.CardView, paid []string) bool {
	if !p.cfg.SpareRockHoldsInstants || c.Tapped || st.beforeMyUntap {
		return false
	}
	need := st.heldInstantMana(-1)
	if need == 0 {
		return false
	}
	mm := p.manaModel(st)
	if len(st.manaAvailable(mm)) < need {
		return false
	}
	with := st.manaAvailable(mm)
	mm.skip = map[string]bool{c.InstanceID: true}
	for _, id := range paid {
		mm.skip[id] = true
	}
	without := st.manaAvailable(mm)
	return len(without) < need || st.rockHoldsAColour(with, without)
}

// rockHoldsAColour reports whether an instant or flash card in hand that
// the mana with the rock pays for can't be paid without it (#10250). The
// count above misses a rock that is the only source of a colour: with
// Commander's Sphere and Thought Vessel open, the Vessel's {C} still
// "covered" Pongify's one mana, so the Sphere was sacrificed for a card
// and Pongify's {U} was gone (judged-09525113-2925-s1).
func (st *state) rockHoldsAColour(with, without []manaUnit) bool {
	for i := range st.seat.Hand.Cards {
		h := &st.seat.Hand.Cards[i]
		if isLand(h) || h.ManaCost == "" || !(isType(h, "instant") || hasKeyword(h, "flash")) {
			continue
		}
		cost := parseManaCost(h.ManaCost, 0)
		if canPay(with, cost) && !canPay(without, cost) {
			return true
		}
	}
	return false
}
