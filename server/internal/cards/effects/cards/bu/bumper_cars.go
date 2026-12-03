package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bumper Cars — Artifact — Attraction (Unfinity, S82 #6479):
//
//	"Visit — Target creature must be blocked this turn if able."
//
// Irresistible Prey's requirement (CR 509.1c), pinned to the creature for the turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f2fe3d93-77f0-400f-85f1-dc6e84111bff",
		Name:         "Bumper Cars",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.Visit("Bumper Cars", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				return effects.BlockRequirementUntilEOT{Target: id, Kind: game.BlockRequirementMustBeBlocked, Label: "Bumper Cars — must be blocked this turn if able"}.Apply(ctx)
			}), effects.TargetCreature("target creature")),
		},
	})
}
