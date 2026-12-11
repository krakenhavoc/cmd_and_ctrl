package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fire and Brimstone — Instant {3}{W}{W} (The Dark, S82 OLD b857, #5638):
//
//	"Fire and Brimstone deals 4 damage to target player who attacked this turn and 4 damage to you."
//
// The target must have declared at least one attacker this turn, checked on cast and again as
// it resolves; both halves are one damage event (CR 120.2). If the target is gone you still take 4.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b1f857c5-cd22-4a4e-8039-1e7eeb3754d8",
		Name:         "Fire and Brimstone",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player who attacked this turn", effects.OldB857PlayerAttackedThisTurn),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 4)), game.AnswerRemove),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.OldB857TargetAndYou(effects.OldB857Fixed(4), effects.OldB857Fixed(4))(ctx.Game, item)
		},
	})
}
