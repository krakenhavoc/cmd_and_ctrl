package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Amnesia — Sorcery {3}{U}{U}{U} (The Dark, S82 OLD b863, #5638):
//
//	"Target player reveals their hand and discards all nonland cards."
//
// Cabal Therapy's reveal-then-discard shape without a name: the hand is shown
// to the table (CR 701.20), then every nonland card in it is discarded at once
// as an effect, not by the player's choice (CR 701.9a); lands stay. A target
// that is no longer legal does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8345187a-a210-49d7-bdce-10fb2909e050",
		Name:         "Amnesia",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			victim := effects.TargetedPlayer(ctx)
			if victim == uuid.Nil {
				return nil
			}
			return effects.S82OldB863RevealHandDiscardAllNonland(ctx, victim)
		},
	})
}
