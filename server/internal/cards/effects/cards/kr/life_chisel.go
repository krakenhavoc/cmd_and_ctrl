package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Life Chisel — Artifact {4} (Legends, S82 OLD batch 880, #5639):
//
//	"Sacrifice a creature: You gain life equal to the sacrificed creature's
//	 toughness. Activate only during your upkeep."
//
// The sacrifice is a cost paid as the ability is activated; the toughness is the
// creature's as it last existed on the battlefield (CR 608.2h), read off the
// payment record (Momentous Fall's). A toughness of 0 or less gains nothing.
// The timing is an activation condition: only during the controller's own
// upkeep.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2493fe65-2ecb-418f-8e4e-797f83475c73",
		Name:         "Life Chisel",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:     "Sacrifice a creature: You gain life equal to the sacrificed creature's toughness. Activate only during your upkeep.",
			Purpose:   game.Purpose{Answers: game.AnswerSacOutlet},
			Cost:      effects.SacrificeACreature(),
			Condition: effects.DuringYourUpkeep(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				info, ok := ctx.SacrificedPermanent()
				if !ok || info.Toughness <= 0 {
					return nil
				}
				return effects.GainLife{Amount: info.Toughness}.Apply(ctx)
			},
		}},
	})
}
