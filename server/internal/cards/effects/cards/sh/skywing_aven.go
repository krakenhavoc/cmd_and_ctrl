package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Skywing Aven — Creature — Bird Soldier {2}{U}, 2/1 (Torment, #5612):
//
//	"Flying
//	 Discard a card: Return this creature to its owner's hand."
//
// The discard is the cost (CR 602.2b). On resolution the Aven returns only
// if it is still the object that was activated (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "afc3a65e-7a7a-4bd9-bca4-aa762b9bbbcb",
		Name:            "Skywing Aven",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "Discard a card: Return this creature to its owner's hand.",
			Cost:    effects.DiscardACard(),
			Purpose: game.Purpose{Answers: game.AnswerProtect, SurvivesSourceOnly: true},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if ctx.IsNewSourceObject(item.SourceCardID) {
					return nil
				}
				return effects.BounceToHand{Target: item.SourceCardID}.Apply(ctx)
			},
		}},
	})
}
