package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Crookclaw Elder — Creature — Bird Wizard {5}{U}, 3/2 (Legions, S82 gap batch
// d031, #5609):
//
//	"Flying
//	 Tap two untapped Birds you control: Draw a card.
//	 Tap two untapped Wizards you control: Target creature gains flying until end
//	 of turn."
//
// Aphetto Grifter's cost: tapping two untapped creatures of the type, the Elder
// itself among them since it is a Bird and a Wizard. It is not the {T} symbol
// (CR 302.6), so a creature that arrived this turn may pay it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9b851461-d258-41c4-bd0a-d24d5f1be6b2",
		Name:            "Crookclaw Elder",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "Tap two untapped Birds you control: Draw a card.",
				Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
				Cost:    effects.TapTwoUntapped("two untapped Birds you control", "Bird"),
				Effect:  effects.DrawOneCardEffect,
			},
			{
				Label:   "Tap two untapped Wizards you control: Target creature gains flying until end of turn.",
				Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "flying")),
				Cost:    effects.TapTwoUntapped("two untapped Wizards you control", "Wizard"),
				Targets: effects.TargetCreature("target creature"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"flying"}, Label: "Crookclaw Elder — flying"}.Apply(ctx)
				},
			},
		},
	})
}
