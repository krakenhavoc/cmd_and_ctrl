package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Refibrillator — Artifact — Contraption (Unstable, S82 GAP7 f149, #6479):
//
//	"Whenever you crank this Contraption, return target creature card from
//	 your graveyard to your hand."
//
// The target is chosen as the trigger goes on the stack and re-checked as it
// resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1334adab-9beb-486d-96b5-bb63448117f8",
		Name:         "Refibrillator",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Refibrillator", func(g *game.Game, item *game.StackItem) error {
				return effects.ReturnTargetFromGraveyardToHand(item, effects.NewContext(g, item))
			}), effects.TargetCardInGraveyard("target creature card from your graveyard", effects.YouOwn(), effects.Creature())),
		},
	})
}
