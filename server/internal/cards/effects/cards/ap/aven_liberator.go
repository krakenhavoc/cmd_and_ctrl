package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aven Liberator — Creature — Bird Soldier {2}{W}{W}, 2/3 (Scourge, S82
// older-set gap d025, #5608):
//
//	"Flying
//	 Morph {3}{W} (You may cast this card face down as a 2/2 creature for
//	 {3}. Turn it face up any time for its morph cost.)
//	 When this creature is turned face up, target creature you control gains
//	 protection from the color of your choice until end of turn."
//
// Alseid of Life's Bounty's protection from a chosen color on a target
// creature you control, as a turned-face-up trigger (CR 702.37).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "0f3fff7a-cc46-4c72-9edc-fdbddd3b51b5",
		Name:             "Aven Liberator",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"flying"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{3}{W}")},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(
				effects.WhenThisIsTurnedFaceUp("Aven Liberator — target creature you control gains protection from the color of your choice until end of turn",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						id, ok := effects.B16FirstLegalTargetCard(ctx)
						if !ok {
							return nil
						}
						effects.ChooseProtectionColorFor(ctx, item.Controller, id, "Aven Liberator", "Aven Liberator — choose a color")
						return nil
					}),
				effects.TargetCreature("target creature you control", effects.YouControl())),
				effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "protection"))),
		},
	})
}
