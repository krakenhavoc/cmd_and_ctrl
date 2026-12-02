package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Soratami Cloudskater — Creature — Moonfolk Rogue {1}{U}, 1/1 (Betrayers of
// Kamigawa, #5602):
//
//	"Flying
//	 {2}, Return a land you control to its owner's hand: Draw a card, then
//	 discard a card."
//
// Soratami Mindsweeper's cost with a loot (LootOne: the discard opens once the
// draw has resolved).
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ec6a09d2-d90a-4c3b-940b-659e471baf88",
		Name:            "Soratami Cloudskater",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, Return a land you control to its owner's hand: Draw a card, then discard a card.",
			Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.ReturnAPermanentToHand("a land you control", effects.Land())),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.LootOne(g, item, 1)
			},
		}},
	})
}
