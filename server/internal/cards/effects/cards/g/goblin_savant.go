package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goblin Savant — Artifact Creature — Goblin Wizard {2}, 2/1 (Unknown Event, S82
// gap7 batch f058, #6479):
//
//	"{T}: Exile the top card of your library. If that card is a Goblin or an
//	 artifact card, you may play it this turn."
//
// The exile and the conditional window are F058ExileTopMayPlayIfGoblinOrArtifact.
// A card of another kind stays in exile with no permission.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "36699e88-1d54-416c-a478-28c80b938bc1",
		Name:         "Goblin Savant",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Exile the top card of your library. If that card is a Goblin or an artifact card, you may play it this turn.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.TapCost(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.F058ExileTopMayPlayIfGoblinOrArtifact(effects.NewContext(g, item))
			},
		}},
	})
}
