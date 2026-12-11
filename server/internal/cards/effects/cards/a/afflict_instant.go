package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Afflict — Instant {2}{B} (Odyssey, S82 gap batch d009, #5613):
//
//	"Target creature gets -1/-1 until end of turn.
//	 Draw a card."
//
// The shrink is a layer 7c modifier; the draw follows it in the printed order,
// so a creature the shrink kills is already in the graveyard. The spell draws
// whenever it resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "471f6ad3-cf01-42dd-a519-ea8e13039fea",
		Name:         "Afflict",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose: effects.WithAnswers(game.Purpose{Draws: 1, Targets: game.ForTargets(game.TargetPurpose{
			Slot: 0, UntilEndOfTurn: game.TargetHarm, Pump: &game.Pump{Power: -1, Toughness: -1},
		})}, game.AnswerRemove),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := effects.BoostTargetUntilEOT("Afflict — -1/-1 until end of turn", -1, -1)(ctx.Game, item); err != nil {
				return err
			}
			return effects.DrawCards{N: 1}.Apply(ctx)
		},
	})
}
