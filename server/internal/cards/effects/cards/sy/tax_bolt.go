package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tax Bolt — Instant {R} (Unknown Event, #6479):
//
//	"Tax Bolt deals damage to any target equal to your highest commander tax
//	 among your commanders. (For example, if you've cast your one commander
//	 from your command zone twice, it deals 4 damage.)"
//
// The tax is read as the spell resolves (CR 608.2b), so a commander cast in
// response counts. No commander, or none cast from the command zone, is 0
// damage (CR 120.8: no damage is dealt).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "885afcc2-9b4f-4dae-8690-8b5a04d1aa01",
		Name:         "Tax Bolt",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := effects.FirstLegalTarget(ctx)
			if !ok {
				return nil
			}
			return effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: effects.HighestCommanderTax(ctx.Game, ctx.Controller())}.Apply(ctx)
		},
	})
}
