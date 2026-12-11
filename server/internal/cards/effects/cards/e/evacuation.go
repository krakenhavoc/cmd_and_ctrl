package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Evacuation — Instant {3}{U}{U}:
//
//	"Return all creatures to their owners' hands."
//
// The blue wrath, and the one that is an INSTANT — cast in response
// to the alpha strike, or at the end of the turn before yours. Five
// mana rather than four is the price for that plus the fact that
// nothing dies.
//
// What bounce buys over destruction, all of it relevant at a
// Commander table:
//
//   - Indestructible, regeneration and "can't be destroyed" are
//     irrelevant; the permanent leaves the battlefield regardless.
//   - Tokens cease to exist entirely rather than becoming graveyard
//     fuel.
//   - No dies-triggers, so a table full of aristocrats payoffs does
//     not drain anyone.
//   - And the cost: everyone REBUYS their board, so against a deck
//     of cheap creatures this is a tempo play, not an answer.
//
// Symmetric — your own creatures come back to your hand too.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fdd94383-b573-439a-8e1c-925af887c5a6",
		Name:         "Evacuation",
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepBounce}, Answers: game.AnswerSurvive | game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.BounceAllMatching{Match: effects.Creature()}.Apply(ctx)
		},
	})
}
