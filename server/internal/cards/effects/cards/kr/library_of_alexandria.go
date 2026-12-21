package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Library of Alexandria — Land (Arabian Nights, S82 OLD batch 892, #5641):
//
//	"{T}: Add {C}.
//	 {T}: Draw a card. Activate only if you have exactly seven cards in hand."
//
// A colourless mana ability and a draw ability whose activation condition
// (S82Bns04HandSizeExactly(7)) is read as it is activated (CR 602.5); the hand size is
// not read again as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2111588d-9af5-4a33-989e-b074d83f0463",
		Name:         "Library of Alexandria",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{C}",
			Label:    "{T}: Add {C}",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:     "{T}: Draw a card. Activate only if you have exactly seven cards in hand.",
			Purpose:   game.Purpose{Draws: 1, Answers: game.AnswerValue},
			Cost:      effects.TapCost(),
			Condition: effects.S82Bns04HandSizeExactly(7),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return g.DrawNForEffect(item.Controller, 1)
			},
		}},
	})
}
