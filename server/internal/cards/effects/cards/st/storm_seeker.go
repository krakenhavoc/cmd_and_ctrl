package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Storm Seeker — Instant {3}{G} (Legends, S82 OLD batch 868, #5639):
//
//	"Storm Seeker deals damage to target player equal to the number of cards
//	 in that player's hand."
//
// Sudden Impact's body (OldB515DamageEqualToTargetsHand): the hand is counted
// as the spell resolves (CR 608.2b), and a target player who has left the game
// takes nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e694bf97-9deb-44f1-9d26-264b57596346",
		Name:         "Storm Seeker",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.OldB515DamageEqualToTargetsHand(ctx.Game, item)
		},
	})
}
