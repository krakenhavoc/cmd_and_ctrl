package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Soratami Rainshaper — Creature — Moonfolk Wizard {2}{U}, 2/1 (Betrayers of
// Kamigawa, #5602):
//
//	"Flying
//	 {3}, Return a land you control to its owner's hand: Target creature you
//	 control gains shroud until end of turn."
func init() {
	effects.Register(effects.Spec{
		OracleID:        "63c5f42b-13d0-4391-b033-4ab2f4e3152b",
		Name:            "Soratami Rainshaper",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}, Return a land you control to its owner's hand: Target creature you control gains shroud until end of turn.",
			Purpose: effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "shroud")), game.AnswerProtect),
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.ReturnAPermanentToHand("a land you control", effects.Land())),
			Targets: effects.TargetCreature("target creature you control", effects.YouControl()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id := effects.FirstLegalBattlefieldTarget(ctx)
				if id == uuid.Nil {
					return nil
				}
				return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"shroud"}, Label: "Soratami Rainshaper — shroud"}.Apply(ctx)
			},
		}},
	})
}
