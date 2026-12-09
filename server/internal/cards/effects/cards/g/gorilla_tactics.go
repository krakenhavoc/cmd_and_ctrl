package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gorilla Tactics — Instant {1}{G} (Mystery Booster 2 playtest, S82 gap7 f039,
// #6479):
//
//	"Create a 2/2 green Gorilla creature token.
//	 When a spell or ability an opponent controls causes you to discard
//	 Gorilla Tactics, create two 2/2 green Gorilla creature tokens."
//
// Guerrilla Tactics' shape (ADR 0153 §4): the spell makes one Gorilla; the
// "this card" trigger watches from wherever the discard left the card
// (WhereverDiscarded, #3859), on a discard an opponent's spell or ability
// caused, and makes two.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "f0616b31-6f05-4056-b96c-559ca4ca085a",
		Name:              "Gorilla Tactics",
		Completeness:      effects.CompletenessFull,
		DiscardByOpponent: game.DiscardByOpponentTrigger,
		Purpose:           game.Purpose{Tokens: 1, Answers: game.AnswerMakesBlocker},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.CreateToken{Template: effects.TokenCard("2/2 green Gorilla"), N: 1}.Apply(ctx)
		},
		Triggered: []game.TriggeredAbility{
			effects.WhereverDiscarded(effects.On(game.EventDiscardCard, effects.DiscardedByAnOpponent(true),
				"Gorilla Tactics — discarded: create two 2/2 green Gorilla creature tokens",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 green Gorilla"), N: 2}))),
		},
	})
}
