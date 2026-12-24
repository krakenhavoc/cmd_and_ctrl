package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Blazing Salvo — Instant {R} (Odyssey, S82 gap batch d010, #5613):
//
//	"Blazing Salvo deals 3 damage to target creature unless that creature's
//	 controller has Blazing Salvo deal 5 damage to them."
//
// Dwarven Scorcher's "unless" on a spell: the target creature's controller,
// read as the spell resolves, picks. Taking 5 means the creature takes nothing;
// declining means Blazing Salvo deals 3 damage to it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e6681d22-821a-47c8-9c0d-042a7d44f843",
		Name:         "Blazing Salvo",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      game.Purpose{Targets: game.ForTargets(effects.DamageToTarget(0, 3)), Answers: game.AnswerRemove, DamagesUntargetedPlayer: true},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.OldD010BlazingSalvo(ctx.Game, item)
		},
	})
}
