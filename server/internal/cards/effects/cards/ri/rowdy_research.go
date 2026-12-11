package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rowdy Research — Instant {6}{U} (Wilds of Eldraine, #4471):
//
//	"This spell costs {1} less to cast for each creature that attacked
//	 this turn.
//	 Draw three cards."
//
// The Mary Janes' discount (creaturesThatAttackedThisTurn): distinct
// creatures declared as attackers this turn, anyone's, through the one
// pricer (CR 601.2f). It reduces generic mana only, so the spell never
// costs less than {U}. Then Arcane Epiphany's draw of three.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1a33a5c2-5aa1-48e5-95a8-d52cdce980de",
		Name:         "Rowdy Research",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 3, Answers: game.AnswerValue},
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLessEach(effects.CountCreaturesThatAttackedThisTurn,
				"This spell costs {1} less to cast for each creature that attacked this turn"),
		},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.DrawCards{Player: item.Controller, N: 3}.Apply(ctx)
		},
	})
}
