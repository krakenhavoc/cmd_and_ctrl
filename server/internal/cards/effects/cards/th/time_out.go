package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Time Out — Instant {4}{U} (Unfinity, S82 gap7 batch f023):
//
//	"Roll a six-sided die. Put target nonland permanent into its owner's
//	 library just beneath the top X cards of that library, where X is the
//	 result."
//
// Beneath the top X cards is X+1 from the top (PutIntoLibrary's Depth); a
// library with fewer cards takes it on the bottom. The die is rolled first
// and the target rides the tail.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d82f6c74-003a-43c5-bee4-cb58677b63f0",
		Name:         "Time Out",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetPermanent("target nonland permanent", effects.Nonland()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
				return nil
			}
			return effects.RollDice{Sides: 6, N: 1, Then: timeOutRolled, TailCarry: []uuid.UUID{item.Targets[0].ID}}.Apply(ctx)
		},
	})
}

var timeOutRolled = effects.CardTail("dice/time-out", func(ctx *effects.Context, o game.TailOutcome) error {
	x := effects.DiceResult(o)
	if len(o.Rolls) == 0 || x < 0 || len(o.Tail.Carry) == 0 {
		return nil
	}
	if _, ok := effects.BattlefieldCardForEffect(ctx.Game, o.Tail.Carry[0]); !ok {
		return nil
	}
	return effects.PutIntoLibrary{Card: o.Tail.Carry[0], Depth: x + 1}.Apply(ctx)
})
