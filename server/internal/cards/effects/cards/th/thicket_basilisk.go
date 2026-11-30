package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Thicket Basilisk — Creature — Basilisk {3}{G}{G}, 2/4 (Limited Edition Alpha,
// S82 OLD batch 904, #5642):
//
//	"Whenever this creature blocks or becomes blocked by a non-Wall creature,
//	 destroy that creature at end of combat."
//
// Rock Basilisk's block-pair trigger and delayed destruction.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c4822813-cd81-465d-9fe8-3a4c2dcd31ef",
		Name:         "Thicket Basilisk",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.S82OldB810DestroyBlockPairFoeAtEndOfCombat("Thicket Basilisk — destroy that creature at end of combat",
				func(foe game.Card) bool { return !foe.HasSubtypeWord("Wall") }),
		},
	})
}
