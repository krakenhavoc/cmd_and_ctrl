package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mind Bomb — Sorcery {U} (The Dark, S82 OLD b857, #5638):
//
//	"Each player may discard up to three cards. Mind Bomb deals damage to each player equal to 3 minus
//	 the number of cards they discarded this way."
//
// Each player, from the active player in turn order, picks up to three cards (CR 701.9); their own
// leg then deals 3 minus the cards that actually left their hand, so a player with an empty hand
// or who declines takes 3.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fad1562d-0ab9-4a3f-b80a-476d8132f66d",
		Name:         "Mind Bomb",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.OldB857EachPlayerMayDiscardThreeThenTakesTheRest(ctx, mindBombRun)
		},
	})
}

var mindBombRun = game.RegisterPromptRunThenLeg("prompt-run/s82-old-b857-mind-bomb", effects.OldB857MindBombLeg,
	func(*game.Game, game.RunDone) error { return nil })
