package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skinthinner — Creature — Zombie {1}{B} 2/1 (Commander 2019, S82 older-set gap c008, #5517):
//
//	"Morph {3}{B}{B}
//	 When this creature is turned face up, destroy target nonblack creature. It
//	 can't be regenerated."
//
// Morph is the shared alternative cost; the face-up trigger is Ruthless Ripper's
// "turned face up" watch with a targeted destroy that ignores regeneration (the
// shared Terminate body, CR 701.19c). The target is chosen as the trigger goes on
// the stack and is a nonblack creature then and as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "c4dee5fe-36f0-4155-9437-2c0504feba2c",
		Name:             "Skinthinner",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{3}{B}{B}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisIsTurnedFaceUp("Skinthinner — destroy target nonblack creature; it can't be regenerated",
					func(g *game.Game, item *game.StackItem) error {
						return effects.DestroyTheTargetPermanentNoRegen(item, effects.NewContext(g, item))
					}),
				effects.TargetCreature("target nonblack creature", effects.NonBlack())),
		},
	})
}
