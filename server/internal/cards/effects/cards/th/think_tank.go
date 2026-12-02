package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Think Tank — Enchantment {2}{U} (Odyssey, #5613):
//
//	"At the beginning of your upkeep, surveil 1. (Look at the top card of your
//	 library. You may put that card into your graveyard.)"
//
// Mindwhisker's upkeep surveil, on the shared Surveil primitive.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c13b9ee5-cf4f-47bc-a6e8-1dbf98df3d9c",
		Name:         "Think Tank",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Think Tank — surveil 1", effects.Do(effects.Surveil{N: 1})),
		},
	})
}
