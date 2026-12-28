package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Word of Binding — Sorcery {X}{B}{B} (The Dark, S82 OLD b863, #5638):
//
//	"Tap X target creatures."
//
// Icy Blast's X target creatures (the announced X is the number of targets,
// CR 601.2c) and its plain tap: each target still a creature on the
// battlefield as the spell resolves is tapped, and one that has gone is
// skipped (CR 608.2b). X = 0 targets nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8bbc9f21-2b4d-4d03-aef1-f5bf0b79257c",
		Name:         "Word of Binding",
		Completeness: effects.CompletenessFull,
		Targets:      effects.OldB347XTargetCreatures(),
		Purpose:      game.Purpose{Targets: game.ForTargets(effects.TapsTarget(0)), Answers: game.AnswerRestrict},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.S82OldB726TapEachLegalTarget(ctx.Game, ctx.Item)
		},
	})
}
