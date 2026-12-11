package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hapato's Might — Instant {2}{B} (Astral, digital):
//
//	"Target creature gets +X/+0 until end of turn, where X is a number from 0
//	 to 6 chosen at random."
//
// X is drawn from the keyed pick stream as the spell resolves, each whole
// number from 0 to 6 equally likely; a target that is gone gets nothing (CR
// 608.2b), and +0/+0 changes nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b819990c-802c-4847-9857-756dd66ec74a",
		Name:         "Hapato's Might",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.WithAnswers(effects.ForTargets(game.TargetPurpose{Slot: 0, UntilEndOfTurn: game.TargetBenefit}), game.AnswerPump),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			var target uuid.UUID
			for _, t := range ctx.LegalTargets() {
				if t.Kind == game.TargetCard {
					target = t.ID
					break
				}
			}
			if target == uuid.Nil {
				return nil
			}
			x := effects.OldF092RandomBetween(ctx.Game, item.Controller, item.SourceCardID, 0, 6)
			if x == 0 {
				return nil
			}
			return effects.BoostUntilEOT{Target: target, Power: x, Label: "Hapato's Might — +X/+0"}.Apply(ctx)
		},
	})
}
