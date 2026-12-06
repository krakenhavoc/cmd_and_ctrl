package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Evil Comes to Fruition — Scheme (Archenemy: Nicol Bolas, GAP7 batch f219,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, create seven 0/1 green Plant creature
//	 tokens. If you control ten or more lands, create seven 3/3 green Elemental
//	 creature tokens instead."
//
// The land count is read as the ability resolves (CR 608.2c): with ten or more
// the archenemy makes the Elementals and no Plants. Seven tokens are one
// creation, so they enter together. The Plant is the printed token (Evil Comes
// to Fruition's); no token card was printed for the 3/3 green Elemental (see
// knownUnmatchedTokens), so its template follows the oracle text.
//
// No simplification.
func init() {
	const name = "Evil Comes to Fruition"
	effects.Register(effects.Spec{
		OracleID:     "de21fc15-5b11-4a4c-86f7-0c07d8b15381",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 7, CreatureTokens: 7},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — create seven 0/1 green Plants (seven 3/3 green Elementals instead with ten or more lands)",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					token := effects.TokenCard("0/1 green Plant")
					if effects.CountControlled(g, item.Controller, func(c game.Card) bool { return c.IsLand() }) >= 10 {
						token = effects.TokenCard("3/3 green Elemental")
					}
					return effects.CreateToken{Controller: item.Controller, Template: token, N: 7}.Apply(ctx)
				}),
		},
	})
}
