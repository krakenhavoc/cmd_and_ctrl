package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bog Rats — Creature — Rat {B}, 1/1 (The Dark, S82 OLD b861, #5638):
//
//	"This creature can't be blocked by Walls."
//
// River Darter's block rule with Walls for Dinosaurs (Juggernaut's second
// line): a blocker's types are read as blockers are declared (CR 509.1b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "035d61a9-5ca2-4275-b8df-fcfa9f5c1b31",
		Name:         "Bog Rats",
		Completeness: effects.CompletenessFull,
		BlockRules: []game.BlockRule{
			effects.CantBeBlockedBy(effects.OnSelf(), effects.Subtype("Wall"), "Walls"),
		},
	})
}
