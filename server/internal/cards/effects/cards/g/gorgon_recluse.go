package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gorgon Recluse — Creature — Gorgon {3}{B}{B} 2/4 (Commander 2019, S82 older-set gap c007, #5517):
//
//	"Whenever this creature blocks or becomes blocked by a nonblack creature,
//	 destroy that creature at end of combat.
//	 Madness {B}{B}"
//
// Rock Basilisk's pair trigger with "nonblack" as the foe condition, read as the
// other creature stands when it blocks or is blocked. The destruction is the delayed
// trigger at the beginning of the end of combat step on the creature as it was
// (CR 400.7). Madness is the engine's keyword (CR 702.35).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e6c9a699-0468-42f8-aad5-b9d45a3c1d37",
		Name:         "Gorgon Recluse",
		Completeness: effects.CompletenessFull,
		Madness:      "{B}{B}",
		Triggered: []game.TriggeredAbility{
			effects.S82OldB810DestroyBlockPairFoeAtEndOfCombat("Gorgon Recluse — destroy that creature at end of combat",
				func(foe game.Card) bool { return !foe.HasColorWord("B") }),
		},
	})
}
