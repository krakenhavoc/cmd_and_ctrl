package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tax Hounds — Sorcery {2}{W} (Unknown Event, #6479):
//
//	"Create X 1/1 white Dog creature tokens, where X is your highest
//	 commander tax among your commanders. (For example, if you've cast your
//	 one commander from your command zone twice, create four tokens.)"
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "11bf3559-cf49-4855-b6f5-31a2bfb03620",
		Name:         "Tax Hounds",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.CreateTokensForEach{
				Template: effects.TokenCard("1/1 white Dog"),
				Name:     "your highest commander tax",
				Count:    func(ctx *effects.Context) int { return effects.HighestCommanderTax(ctx.Game, ctx.Controller()) },
			}.Apply(ctx)
		},
	})
}
