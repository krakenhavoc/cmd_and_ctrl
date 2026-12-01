package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fill with Fright — Sorcery {3}{B} (Battlebond, S82 gap batch c009, #5529):
//
//	"Target player discards two cards. Scry 2."
//
// The two sentences are two steps (ResolveSteps), so the scry waits for the
// discard choice (CR 608.2c). The scry happens even when the target player
// is gone or holds fewer than two cards.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2abaab80-1d0d-4670-8e9e-f4dfc1778f98",
		Name:         "Fill with Fright",
		Completeness: effects.CompletenessFull,
		Purpose: game.Purpose{
			Targets: game.ForTargets(game.TargetPurpose{Slot: 0, Discards: 2}),
			Scry:    2,
		},
		Targets: effects.TargetPlayer("target player"),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(effects.TargetPlayerClauseDiscards(2)),
			effects.Scry{N: 2},
		),
	})
}
