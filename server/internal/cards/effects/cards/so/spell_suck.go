package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spell Suck — Instant {2}{U}{U} (Unstable, S82 GAP7 f149, #6479):
//
//	"Counter target spell, then assemble a Contraption. (Put the top card of
//	 your Contraption deck face up onto one of your sprockets.)"
//
// Two instructions in printed order (CR 608.2c). A spell whose only target
// has gone is countered whole by the rules (CR 608.2b), so it assembles
// nothing then. You assemble, not a Rigger, so Steamflogger Boss does not
// double it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "89e0fea2-2777-4533-85d8-6a88a1db2512",
		Name:         "Spell Suck",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
		Targets:      effects.TargetSpell("target spell"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 {
				return nil
			}
			if err := (effects.CounterTarget{StackID: item.Targets[0].ID}).Apply(ctx); err != nil {
				return err
			}
			return effects.Assemble{N: 1}.Apply(ctx)
		},
	})
}
