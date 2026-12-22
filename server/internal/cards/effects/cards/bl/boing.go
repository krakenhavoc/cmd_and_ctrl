package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Boing! — Instant {1}{U} (Unfinity, S82 gap7 batch f023):
//
//	"Return target creature to its owner's hand, then roll a six-sided die.
//	 If the result is 3 or less, scry a number of cards equal to the
//	 result."
//
// The die is the bounce's continuation (BounceToHand.ThenTail), so it waits
// for any prompt the move asks. It rolls even when the creature could not be
// returned; a spell whose target is illegal does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8b1fc306-0d8f-4edb-b197-2e99f10c599e",
		Name:         "Boing!",
		Purpose:      game.Purpose{Answers: game.AnswerRemove, RemovesByBounce: true},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			return effects.BounceToHand{Target: id, ThenTail: ctx.ItemTail(boingBounced)}.Apply(ctx)
		},
	})
}

var boingBounced = effects.CardTail("then/boing-bounced", func(ctx *effects.Context, _ game.TailOutcome) error {
	return effects.RollDice{Sides: 6, N: 1, Then: boingRolled}.Apply(ctx)
})

var boingRolled = effects.CardTail("dice/boing", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	if r := effects.DiceResult(o); r >= 1 && r <= 3 {
		return effects.Scry{Player: ctx.Controller(), N: r}.Apply(ctx)
	}
	return nil
})
