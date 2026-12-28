package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Keeper of the Nine Gales — Creature — Bird Wizard {2}{U}, 1/2 (Legions, S82
// OLD gap batch d034, #5609):
//
//	"Flying
//	 {T}, Tap two untapped Birds you control: Return target permanent to its
//	 owner's hand."
//
// The two Birds are a second cost, not the {T} symbol (CR 302.6): a Bird that
// arrived this turn may pay it, and it does not target. The Keeper itself has
// already tapped for {T} and so is not one of them.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "39c4357b-6093-486b-8131-041a3f89af75",
		Name:            "Keeper of the Nine Gales",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Tap two untapped Birds you control: Return target permanent to its owner's hand.",
			Cost:    effects.Plus(effects.TapCost(), effects.OldD034TapTwoOtherBirds()),
			Targets: effects.TargetPermanent("target permanent"),
			Purpose: game.Purpose{Answers: game.AnswerRemove, RemovesByBounce: true},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.BounceEachLegalTarget(g, item)
			},
		}},
	})
}
