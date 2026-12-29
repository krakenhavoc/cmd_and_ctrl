package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gallantry — Instant {1}{W} (Tempest, S82 OLD gap c025, #5628):
//
//	"Target blocking creature gets +4/+4 until end of turn.
//	 Draw a card."
//
// Aang's Defense with any blocking creature as the target and +4/+4. If the
// target is illegal on resolution the spell does nothing, so no card is
// drawn (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e8cd7d7c-71b7-4924-bf9c-5e6fd91447f0",
		Name:         "Gallantry",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target blocking creature", effects.BlockingCreature()),
		Purpose:      effects.WithAnswers(game.Purpose{Draws: 1, Targets: game.ForTargets(effects.BenefitUntilEOT(0, 4, 4))}, game.AnswerPump),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
				return nil
			}
			if err := (effects.BoostUntilEOT{
				Target: item.Targets[0].ID, Power: 4, Toughness: 4,
				Label: "Gallantry — +4/+4",
			}).Apply(ctx); err != nil {
				return err
			}
			return effects.DrawCards{N: 1}.Apply(ctx)
		},
	})
}
