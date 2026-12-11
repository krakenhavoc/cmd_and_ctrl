package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Inspired Sprite — Creature — Faerie Wizard {3}{U}, 2/2 (Morningtide, #5592):
//
//	"Flash
//	 Flying
//	 Whenever you cast a Wizard spell, you may untap this creature.
//	 {T}: Draw a card, then discard a card."
//
// Ballynock Trapper's optional untap on a cast of a spell of a type (here the
// Wizard type, a word of the Sprite's text) and Rona's loot.
//
// No simplification.
func init() {
	const name = "Inspired Sprite"
	effects.Register(effects.Spec{
		OracleID:        "c3700173-d23a-4b73-b710-72aae82f0dfd",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		Purpose:         game.Purpose{Answers: game.AnswerMakesBlocker},
		PrintedKeywords: []string{"flash", "flying"},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.WheneverYouCast(effects.Subtype("Wizard"), name+" — untap it", effects.B31UntapSelf), name+" — untap this creature?"),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Draw a card, then discard a card.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.TapCost(),
			Effect:  func(g *game.Game, item *game.StackItem) error { return effects.LootOne(g, item, 1) },
		}},
	})
}
