package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// emperor_deploy_mana.go is #10438: the emperor keeps at home a creature
// with its own {T} mana ability.
//
// deployMove sends the emperor's highest-power creature to a general
// beside an opponent, and it decides that first in the window, before
// any cast. A deploy costs {T} (CR 804.2), so a mana creature deployed is
// mana the emperor does not have this turn, and its ramp is the
// general's from then on. In seed 20220102 the emperor deployed Llanowar
// Elves in round 2 on one land with seven cards in hand, and cast
// nothing; in seed 20220003 it deployed Elvish Mystic on two lands, then
// cast Commander's Sphere as its whole turn. The general got a 1/1. A
// land that Nissa, Who Shakes the World made a creature for good is one
// too: in seed 20220202 the emperor deployed six of them in five rounds,
// a land each time.
//
// It is read with Config.EmperorDeployLasting, beside castEngine
// (#10395): what serves the emperor better at home stays there.

// tapsForMana reports whether creature c has a mana ability of its own
// whose cost includes {T}. A granted one (ADR 0093 Decision 8) is its
// grantor's business and is left alone.
func tapsForMana(c *protocol.CardView) bool {
	if c == nil {
		return false
	}
	for i := range c.ManaAbilities {
		if m := &c.ManaAbilities[i]; m.TapCost && m.GrantedBy == nil {
			return true
		}
	}
	return false
}
