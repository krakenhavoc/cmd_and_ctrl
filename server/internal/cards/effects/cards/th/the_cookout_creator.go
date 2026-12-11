package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Cookout Creator — {W}{B}{G} Legendary Creature — Human Gamer 3/3
// (Unknown Event, S82 gap7 f072, #6479):
//
//	"When The Cookout Creator enters, create a Food token.
//	 At the beginning of your upkeep, create a 1/1 colorless Human creature
//	 token for each Food you control.
//	 Tapped four untapped Humans you control: You draw a card and create a
//	 Treasure token."
//
// The ability's cost, misprinted "Tapped", is Skirk Fire Marshal's: tap four
// untapped Humans you control (the Creator itself may be one of them; the cost
// has no {T}). The Food count is read as the upkeep trigger resolves.
//
// No simplification.
func init() {
	// S82 GAP12: a Food is read as the trigger's controller reads it.
	isFood := effects.HasSubtype("Food")
	effects.Register(effects.Spec{
		OracleID:     "59361f63-967c-420a-a57b-cecf73ce5209",
		Name:         "The Cookout Creator",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("The Cookout Creator — create a Food token", effects.Do(effects.CreateToken{Template: effects.FoodToken(), N: 1})),
			effects.AtYourUpkeep("The Cookout Creator — create a 1/1 colorless Human creature token for each Food you control",
				func(g *game.Game, item *game.StackItem) error {
					n := effects.CountControlled(g, item.Controller, func(c game.Card) bool { return isFood(g, item.Controller, c) })
					if n <= 0 {
						return nil
					}
					return effects.CreateToken{Template: effects.TokenCard("1/1 colorless Human"), N: n}.Apply(effects.NewContext(g, item))
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Tapped four untapped Humans you control: You draw a card and create a Treasure token.",
			Purpose: game.Purpose{Draws: 1, Tokens: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.TapNUntapped(4, "four untapped Humans you control", "Human")),
			Effect:  effects.Do(effects.DrawCards{N: 1}, effects.CreateToken{Template: effects.TreasureToken(), N: 1}),
		}},
	})
}
