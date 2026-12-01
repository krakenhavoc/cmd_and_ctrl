package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bargaining Table — Artifact {5} (Mercadian Masques, #5619):
//
//	"{X}, {T}: Draw a card. X is the number of cards in an opponent's
//	 hand."
//
// X is defined by the text (CR 107.3c), from an opponent the activator
// chooses as they activate: the opponent matters for nothing but the
// number, so the X announced must be one opponent's hand size (#5458,
// S82, game.AbilityCost.DefinedX). The client offers exactly those counts.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "151d9035-c8e8-4794-8405-dc7744eb99a2",
		Name:         "Bargaining Table",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}, {T}: Draw a card. X is the number of cards in an opponent's hand.",
			Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{X}"), effects.TapCost(), effects.XIsTheNumberOfCardsInAnOpponentsHand()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.DrawCards{Player: ctx.Controller(), N: 1}.Apply(ctx)
			},
		}},
	})
}
