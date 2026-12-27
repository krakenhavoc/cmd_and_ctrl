package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nix — Instant {U} (Future Sight, #5594):
//
//	"Counter target spell if no mana was spent to cast it."
//
// Unravel's read of the target's own payment record while it is still on the
// stack (NoManaWasSpentToCast), checked as Nix resolves: a spell that had
// mana spent on it is left alone, and so is a spell whose payment the engine
// did not record. A copy was not cast and had no mana spent on it (CR 707.10),
// so Nix counters it. Like Unravel it declares ReadsAnotherSpellsAmount.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "fe1a9af0-1774-4d54-b59f-f42dc8afcbe9",
		Name:           "Nix",
		Purpose:        game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
		ReadsManaSpent: game.ReadsAnotherSpellsAmount,
		Completeness:   effects.CompletenessFull,
		Targets:        effects.TargetSpell("target spell"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 {
				return nil
			}
			spell := item.Targets[0].ID
			if !effects.NoManaWasSpentToCast(ctx.Game, spell) {
				return nil
			}
			return effects.CounterTarget{StackID: spell}.Apply(ctx)
		},
	})
}
