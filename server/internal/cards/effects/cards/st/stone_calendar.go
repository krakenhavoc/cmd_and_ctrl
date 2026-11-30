package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stone Calendar — Artifact {5} (The Dark, S82 OLD b863, #5638):
//
//	"Spells you cast cost {1} less to cast."
//
// Foundry Inspector's cost reduction for every spell its controller casts
// (CR 601.2f): it lowers only the generic part of the cost and never below
// zero, and it applies to a spell cast from any zone.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "301a59c1-e372-4c31-a2a8-88c5ba7d822a",
		Name:         "Stone Calendar",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Spells you cast cost {1} less to cast.", effects.YourSpell()),
		},
	})
}
