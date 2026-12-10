package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tax Sweeper — Sorcery {2}{B} (Unknown Event, #6479):
//
//	"Creatures get -X/-X until end of turn, where X is your highest commander
//	 tax among your commanders. (For example, if you've cast your one
//	 commander from your command zone twice, creatures get -4/-4 until end of
//	 turn.)"
//
// X is read as the spell resolves and fixed for the effect; it affects the
// creatures on the battlefield then (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "44e2c651-4881-40a7-9ffe-fb4af7a7643c",
		Name:         "Tax Sweeper",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepMinus, AmountIsX: true}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			x := effects.HighestCommanderTax(ctx.Game, ctx.Controller())
			if x <= 0 {
				return nil
			}
			return effects.BoostUntilEOT{Match: effects.Creature(), Power: -x, Toughness: -x, Label: "Tax Sweeper — -X/-X"}.Apply(ctx)
		},
	})
}
