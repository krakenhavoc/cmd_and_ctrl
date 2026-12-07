package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mana Screw — Artifact {1} (Unhinged, S82 GAP8 g016, #6479):
//
//	"{1}: Flip a coin. If you win the flip, add {C}{C}. Activate only as an
//	 instant."
//
// A mana ability (CR 605.1a) whose output is decided by a called coin
// (S8-06, game.ManaRandom). "Activate only as an instant" is OnlyAsAnInstant:
// it is activated only while its controller holds priority, never mid-cast,
// so the call is asked like any coin call and the mana is added when it is
// answered. The auto-tapper never plans it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "fc1b9c05-6ec0-4d00-9fa4-01d7d2976585",
		Name:          "Mana Screw",
		Completeness:  effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{effects.FlipToWinColorless("{1}: Flip a coin. If you win the flip, add {C}{C}. Activate only as an instant.")},
	})
}
