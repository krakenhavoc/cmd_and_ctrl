package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vengeful Dreams — Instant {W}{W} (Torment, #5612):
//
//	"As an additional cost to cast this spell, discard X cards.
//	 Exile X target attacking creatures."
//
// DiscardXCost with X target attacking creatures (Firestorm's X targets).
// Each target still an attacking creature as the spell resolves is exiled in
// one go (CR 608.2b); at X = 0 it is castable with no targets and does
// nothing.
//
// No simplification.
func init() {
	targets := effects.TargetCreature("X target attacking creatures", effects.AttackingCreature())
	targets.CountFromX = true
	effects.Register(effects.Spec{
		OracleID:       "55d01851-2669-4552-b580-088e445ac30c",
		Name:           "Vengeful Dreams",
		Completeness:   effects.CompletenessFull,
		AdditionalCost: effects.DiscardXCost(),
		Targets:        targets,
		Purpose:        game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ExileEveryLegalCardTarget(ctx.Game, ctx.Item)
		},
	})
}
