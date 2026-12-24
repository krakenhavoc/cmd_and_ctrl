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
	mm.skip = map[string]bool{c.InstanceID: true}
	for _, id := range paid {
		mm.skip[id] = true
	}
	return len(st.manaAvailable(mm)) < need
}
